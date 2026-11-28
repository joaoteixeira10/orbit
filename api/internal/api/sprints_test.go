package api

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/joaoteixeira10/orbit/api/internal/models"
)

// TestSprints: a list's sprints — made, tasks put in one (not another
// list's, not a closed one), counts, a burndown, closing moves the
// unfinished tasks on, deleting sends them to the backlog; a task moved to
// another list leaves its sprint.
func TestSprints(t *testing.T) {
	r, db, _, alice, bob := plannerSetupDB(t)
	sprintOf := func(id string) string {
		var tk models.Task
		db.First(&tk, "id = ?", id)
		return tk.SprintID
	}
	ws := createWS(t, r, alice, `{"name":"Team","kind":"work","starter":false,"modules":["home","tasks"]}`)
	var lists []struct{ ID string }
	decode(t, authdo(r, "GET", "/api/v1/workspaces/"+ws.ID+"/lists", "", alice), &lists)
	if len(lists) == 0 {
		var l struct{ ID string }
		decode(t, authdo(r, "POST", "/api/v1/workspaces/"+ws.ID+"/lists", `{"name":"Board"}`, alice), &l)
		lists = append(lists, l)
	}
	list := lists[0].ID
	var other struct{ ID string }
	decode(t, authdo(r, "POST", "/api/v1/workspaces/"+ws.ID+"/lists", `{"name":"Other"}`, alice), &other)

	today := time.Now().UTC().Format("2006-01-02")
	in2w := time.Now().UTC().AddDate(0, 0, 13).Format("2006-01-02")
	expect(t, authdo(r, "POST", "/api/v1/lists/"+list+"/sprints", `{"name":"S1","start":"2026-01-10","end":"2026-01-01"}`, alice), http.StatusBadRequest, "ends before it starts")
	expect(t, authdo(r, "POST", "/api/v1/lists/"+list+"/sprints", `{"name":"S1","start":"`+today+`","end":"`+in2w+`"}`, bob), http.StatusNotFound, "not a member")
	var s1, s2 struct {
		ID    string `json:"id"`
		Tasks int    `json:"tasks"`
		Done  int    `json:"done"`
	}
	decode(t, authdo(r, "POST", "/api/v1/lists/"+list+"/sprints", `{"name":"S1","goal":"Ship","start":"`+today+`","end":"`+in2w+`"}`, alice), &s1)
	decode(t, authdo(r, "POST", "/api/v1/lists/"+list+"/sprints", `{"name":"S2","start":"`+in2w+`","end":"`+in2w+`"}`, alice), &s2)
	if s1.ID == "" || s2.ID == "" {
		t.Fatal("sprints not made")
	}
	mk := func(title, sprint string) string {
		var tk struct{ ID string }
		decode(t, authdo(r, "POST", "/api/v1/workspaces/"+ws.ID+"/tasks", `{"title":"`+title+`","list_id":"`+list+`","sprint_id":"`+sprint+`"}`, alice), &tk)
		return tk.ID
	}
	a, b, c := mk("a", s1.ID), mk("b", s1.ID), mk("c", "")
	if a == "" || b == "" || c == "" {
		t.Fatal("tasks not made")
	}
	expect(t, authdo(r, "POST", "/api/v1/workspaces/"+ws.ID+"/tasks", `{"title":"x","list_id":"`+other.ID+`","sprint_id":"`+s1.ID+`"}`, alice), http.StatusBadRequest, "another list's sprint")
	expect(t, authdo(r, "PUT", "/api/v1/tasks/"+a, `{"completed":true}`, alice), 200, "done")

	var got []struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Tasks int    `json:"tasks"`
		Done  int    `json:"done"`
	}
	decode(t, authdo(r, "GET", "/api/v1/lists/"+list+"/sprints", "", alice), &got)
	if len(got) != 2 || got[0].Name != "S1" || got[0].Tasks != 2 || got[0].Done != 1 {
		t.Fatalf("sprints: %+v", got)
	}
	var bd struct {
		Total int `json:"total"`
		Days  []struct {
			Date      string `json:"date"`
			Remaining int    `json:"remaining"`
		} `json:"days"`
	}
	decode(t, authdo(r, "GET", "/api/v1/sprints/"+s1.ID+"/burndown?today="+today, "", alice), &bd)
	if bd.Total != 2 || len(bd.Days) != 1 || bd.Days[0].Remaining != 1 {
		t.Fatalf("burndown: %+v", bd)
	}

	// close S1: b (unfinished) moves to S2; a (done) stays in S1
	w := authdo(r, "POST", "/api/v1/sprints/"+s1.ID+"/close", `{"move_to":"`+s2.ID+`"}`, alice)
	expect(t, w, 200, "close")
	if !strings.Contains(w.Body.String(), `"moved":1`) {
		t.Errorf("close: %s", w.Body.String())
	}
	if got := sprintOf(b); got != s2.ID {
		t.Errorf("b after the close: %q", got)
	}
	expect(t, authdo(r, "PUT", "/api/v1/tasks/"+c, `{"sprint_id":"`+s1.ID+`"}`, alice), http.StatusBadRequest, "a closed sprint")
	expect(t, authdo(r, "POST", "/api/v1/sprints/"+s1.ID+"/close", ``, alice), http.StatusBadRequest, "closed twice")

	// b moved to another list: out of S2
	expect(t, authdo(r, "PUT", "/api/v1/tasks/"+b, `{"list_id":"`+other.ID+`"}`, alice), 200, "move list")
	if got := sprintOf(b); got != "" {
		t.Errorf("b in another list keeps a sprint: %q", got)
	}
	// deleting S2 sends its tasks to the backlog
	expect(t, authdo(r, "PUT", "/api/v1/tasks/"+c, `{"sprint_id":"`+s2.ID+`"}`, alice), 200, "into S2")
	expect(t, authdo(r, "DELETE", "/api/v1/sprints/"+s2.ID, "", alice), http.StatusNoContent, "delete")
	if got := sprintOf(c); got != "" {
		t.Errorf("c after its sprint went: %q", got)
	}
}
