package api

import (
	"net/http"
	"testing"
)

// TestTaskActivity: creating, renaming, dating, assigning, moving and
// completing a task are each a line of its activity; notes edits in a row
// count once.
func TestTaskActivity(t *testing.T) {
	r, _, alice, bob := plannerSetup(t)
	ws := createWS(t, r, alice, `{"name":"Casa","kind":"shared"}`)
	expect(t, authdo(r, "POST", "/api/v1/workspaces/"+ws.ID+"/members", `{"user":"bob","role":"editor"}`, alice), http.StatusCreated, "bob in")
	var list struct {
		ID      string `json:"id"`
		Columns []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"columns"`
	}
	decode(t, authdo(r, "POST", "/api/v1/workspaces/"+ws.ID+"/lists", `{"name":"Chores"}`, alice), &list)
	var task struct {
		ID string `json:"id"`
	}
	decode(t, authdo(r, "POST", "/api/v1/workspaces/"+ws.ID+"/tasks", `{"title":"Fix tap","list_id":"`+list.ID+`"}`, alice), &task)
	bobID := meID(t, r, bob)
	put := func(body string) {
		expect(t, authdo(r, "PUT", "/api/v1/tasks/"+task.ID, body, alice), http.StatusOK, body)
	}
	put(`{"title":"Fix the tap"}`)
	put(`{"due":"2026-11-02","priority":2}`)
	put(`{"assignee_ids":["` + bobID + `"]}`)
	put(`{"notes":"a"}`)
	put(`{"notes":"ab"}`)
	put(`{"completed":true}`)

	var acts []struct {
		Kind      string         `json:"kind"`
		ActorName string         `json:"actor_name"`
		Params    map[string]any `json:"params"`
	}
	decode(t, authdo(r, "GET", "/api/v1/tasks/"+task.ID+"/activity", "", bob), &acts)
	var kinds []string
	for _, a := range acts {
		kinds = append(kinds, a.Kind)
	}
	want := []string{"created", "renamed", "due", "priority", "assigned", "notes", "completed"}
	if len(kinds) != len(want) {
		t.Fatalf("kinds %v, want %v", kinds, want)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("kinds %v, want %v", kinds, want)
		}
	}
	if acts[0].ActorName != "alice" || acts[4].Params["names"].([]any)[0] != "bob" || acts[1].Params["to"] != "Fix the tap" {
		t.Fatalf("activity: %+v", acts)
	}
	// Each keeps what it was: the old title, the priority before, the notes
	// from before the first edit of the run to after the last.
	if acts[1].Params["from"] != "Fix tap" || acts[3].Params["from"] != float64(0) || acts[3].Params["to"] != float64(2) {
		t.Fatalf("from / to: %+v", acts)
	}
	if acts[5].Params["from"] != "" || acts[5].Params["to"] != "ab" {
		t.Fatalf("notes: %+v", acts[5].Params)
	}
}

// TestTaskActivityMore: tags, the estimate, the status column (with the one
// before) and a sub-task's lines on its parent.
func TestTaskActivityMore(t *testing.T) {
	r, _, alice, _ := plannerSetup(t)
	ws := createWS(t, r, alice, `{"name":"Studio","kind":"custom","modules":["home","tasks"]}`)
	var list struct {
		ID      string `json:"id"`
		Columns []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"columns"`
	}
	decode(t, authdo(r, "POST", "/api/v1/workspaces/"+ws.ID+"/lists", `{"name":"Work"}`, alice), &list)
	var task, sub struct {
		ID string `json:"id"`
	}
	decode(t, authdo(r, "POST", "/api/v1/workspaces/"+ws.ID+"/tasks", `{"title":"Ship","list_id":"`+list.ID+`"}`, alice), &task)
	put := func(id, body string) {
		expect(t, authdo(r, "PUT", "/api/v1/tasks/"+id, body, alice), http.StatusOK, body)
	}
	put(task.ID, `{"tags":["web","urgent"]}`)
	put(task.ID, `{"tags":["web"],"estimate":90}`)
	if len(list.Columns) > 1 {
		put(task.ID, `{"column_id":"`+list.Columns[1].ID+`"}`)
	}
	decode(t, authdo(r, "POST", "/api/v1/workspaces/"+ws.ID+"/tasks", `{"title":"Write notes","list_id":"`+list.ID+`","parent_id":"`+task.ID+`"}`, alice), &sub)
	put(sub.ID, `{"completed":true}`)

	var acts []struct {
		Kind   string         `json:"kind"`
		Params map[string]any `json:"params"`
	}
	decode(t, authdo(r, "GET", "/api/v1/tasks/"+task.ID+"/activity", "", alice), &acts)
	byKind := map[string][]map[string]any{}
	for _, a := range acts {
		byKind[a.Kind] = append(byKind[a.Kind], a.Params)
	}
	tags := byKind["tags"]
	if len(tags) != 2 || tags[1]["removed"].([]any)[0] != "urgent" {
		t.Fatalf("tags: %+v", tags)
	}
	if e := byKind["estimate"]; len(e) != 1 || e[0]["from"] != float64(0) || e[0]["to"] != float64(90) {
		t.Fatalf("estimate: %+v", e)
	}
	if len(list.Columns) > 1 {
		if st := byKind["status"]; len(st) != 1 || st[0]["from"] != list.Columns[0].Name || st[0]["to"] != list.Columns[1].Name {
			t.Fatalf("status: %+v", st)
		}
	}
	if a, d := byKind["subtask_added"], byKind["subtask_done"]; len(a) != 1 || len(d) != 1 || d[0]["title"] != "Write notes" {
		t.Fatalf("sub-task lines: %+v", acts)
	}
}
