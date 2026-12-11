package api

import (
	"net/http"
	"strings"
	"testing"
)

// TestTaskRefs: a workspace gets a key from its name (not one its creator
// already has); its tasks are numbered in order and keep the number when
// they move list, and a deleted one's number never comes back; the owner
// changes the key; search, the lookup and MCP find a task by its short id.
func TestTaskRefs(t *testing.T) {
	r, _, alice, bob := plannerSetup(t)
	type wsKey struct {
		ID      string `json:"id"`
		TaskKey string `json:"task_key"`
	}
	var a, b wsKey
	decode(t, authdo(r, "POST", "/api/v1/workspaces", `{"name":"Web Launch","kind":"work","starter":false,"modules":["home","tasks"]}`, alice), &a)
	decode(t, authdo(r, "POST", "/api/v1/workspaces", `{"name":"Weekly Lists","kind":"work","starter":false,"modules":["home","tasks"]}`, alice), &b)
	if a.TaskKey != "WL" || b.TaskKey != "WL2" {
		t.Fatalf("keys %q %q, want WL and WL2", a.TaskKey, b.TaskKey)
	}
	type list struct {
		ID      string `json:"id"`
		Columns []struct {
			ID string `json:"id"`
		} `json:"columns"`
	}
	var l1, l2 list
	decode(t, authdo(r, "POST", "/api/v1/workspaces/"+a.ID+"/lists", `{"name":"Site"}`, alice), &l1)
	decode(t, authdo(r, "POST", "/api/v1/workspaces/"+a.ID+"/lists", `{"name":"Ads"}`, alice), &l2)
	type task struct {
		ID     string `json:"id"`
		Number int    `json:"number"`
		Ref    string `json:"ref"`
	}
	mk := func(title string) task {
		var tk task
		decode(t, authdo(r, "POST", "/api/v1/workspaces/"+a.ID+"/tasks", `{"title":"`+title+`","list_id":"`+l1.ID+`"}`, alice), &tk)
		return tk
	}
	t1, t2, t3 := mk("Hero copy"), mk("Pricing page"), mk("Old idea")
	if t1.Number != 1 || t2.Number != 2 || t3.Number != 3 || t2.Ref != "WL-2" {
		t.Fatalf("numbers %+v %+v %+v", t1, t2, t3)
	}
	expect(t, authdo(r, "DELETE", "/api/v1/tasks/"+t3.ID, "", alice), http.StatusNoContent, "delete")
	if t4 := mk("Launch email"); t4.Number != 4 {
		t.Fatalf("a deleted number came back: %+v", t4)
	}
	// Another list, the same number.
	var moved task
	decode(t, authdo(r, "POST", "/api/v1/tasks/"+t2.ID+"/move", `{"list_id":"`+l2.ID+`","column_id":"`+l2.Columns[0].ID+`"}`, alice), &moved)
	if moved.Number != 2 || moved.Ref != "WL-2" {
		t.Fatalf("moved: %+v", moved)
	}

	// The owner changes the key; a bad one is refused.
	expect(t, authdo(r, "PUT", "/api/v1/workspaces/"+a.ID, `{"task_key":"web"}`, alice), http.StatusOK, "key")
	expect(t, authdo(r, "PUT", "/api/v1/workspaces/"+a.ID, `{"task_key":"1AB"}`, alice), http.StatusBadRequest, "bad key")
	expect(t, authdo(r, "PUT", "/api/v1/workspaces/"+a.ID, `{"task_key":"TOOLONG"}`, alice), http.StatusBadRequest, "long key")

	// Search puts the task first; the lookup finds it; nobody else's.
	var hits []struct {
		Kind   string `json:"kind"`
		ID     string `json:"id"`
		Number int    `json:"number"`
	}
	decode(t, authdo(r, "GET", "/api/v1/search?q=web-2", "", alice), &hits)
	if len(hits) == 0 || hits[0].ID != t2.ID || hits[0].Number != 2 {
		t.Fatalf("search: %+v", hits)
	}
	var found []struct {
		ID  string `json:"id"`
		Ref string `json:"ref"`
	}
	decode(t, authdo(r, "GET", "/api/v1/tasks/ref/WEB-2", "", alice), &found)
	if len(found) != 1 || found[0].ID != t2.ID || found[0].Ref != "WEB-2" {
		t.Fatalf("lookup: %+v", found)
	}
	decode(t, authdo(r, "GET", "/api/v1/tasks/ref/WEB-2", "", bob), &found)
	if len(found) != 0 {
		t.Fatalf("bob found alice's task: %+v", found)
	}

	// MCP takes the short id for a task.
	if text, bad := mcpToolCall(t, r, alice, "update_task", map[string]any{"task_id": "WEB-1", "title": "Hero copy, v2"}); bad || !strings.Contains(text, "Hero copy, v2") {
		t.Fatalf("mcp update by short id: %s", text)
	}
}
