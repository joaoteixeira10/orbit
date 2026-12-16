package api

import (
	"encoding/json"
	"net/http"
	"testing"
)

// TestArchivedColumns: an archived column keeps its tasks, a task completed
// afterwards goes to the done column in use, and the last one can't be
// archived.
func TestArchivedColumns(t *testing.T) {
	r, _, alice, _ := plannerSetup(t)
	ws := createWS(t, r, alice, `{"name":"Casa","kind":"custom","modules":["home","tasks"]}`)
	type column struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Done     bool   `json:"done"`
		Limit    int    `json:"limit,omitempty"`
		Archived bool   `json:"archived,omitempty"`
	}
	var list struct {
		ID      string   `json:"id"`
		Columns []column `json:"columns"`
	}
	decode(t, authdo(r, "POST", "/api/v1/workspaces/"+ws.ID+"/lists", `{"name":"Work","columns":[{"name":"To do"},{"name":"Done 2025","done":true},{"name":"Done","done":true}]}`, alice), &list)
	task := func(title string) (id string) {
		var tk taskOut
		decode(t, authdo(r, "POST", "/api/v1/workspaces/"+ws.ID+"/tasks", `{"title":"`+title+`","list_id":"`+list.ID+`"}`, alice), &tk)
		return tk.ID
	}
	save := func() int {
		b, _ := json.Marshal(map[string]any{"columns": list.Columns})
		return authdo(r, "PUT", "/api/v1/lists/"+list.ID, string(b), alice).Code
	}
	columnOf := func(id string) string {
		var all []taskOut
		decode(t, authdo(r, "GET", "/api/v1/workspaces/"+ws.ID+"/tasks", "", alice), &all)
		for _, x := range all {
			if x.ID == id {
				return x.ColumnID
			}
		}
		return ""
	}
	old, fresh := task("Old"), task("New")
	expect(t, authdo(r, "PUT", "/api/v1/tasks/"+old, `{"completed":true}`, alice), http.StatusOK, "done in the first done column")
	if columnOf(old) != list.Columns[1].ID {
		t.Fatal("the old task isn't in Done 2025")
	}

	list.Columns[1].Archived = true
	if code := save(); code != http.StatusOK {
		t.Fatalf("archive: %d", code)
	}
	expect(t, authdo(r, "PUT", "/api/v1/tasks/"+fresh, `{"completed":true}`, alice), http.StatusOK, "done after")
	if columnOf(old) != list.Columns[1].ID || columnOf(fresh) != list.Columns[2].ID {
		t.Errorf("old in %s, new in %s", columnOf(old), columnOf(fresh))
	}

	list.Columns[2].Archived = true
	if code := save(); code != http.StatusBadRequest {
		t.Errorf("the last done column archived: %d", code)
	}
}
