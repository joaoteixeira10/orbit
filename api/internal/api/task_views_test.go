package api

import (
	"net/http"
	"testing"
)

// TestTaskViews: how each task list is shown is kept on the account — set,
// changed, forgotten ("" or list) — and anything else is refused.
func TestTaskViews(t *testing.T) {
	r := newTestRouter(t)
	tok := loginTok(t, r, "admin", "adminpass")
	var p struct {
		TaskViews map[string]string `json:"task_views"`
	}
	put := func(body string) int { return authdo(r, "PUT", "/api/v1/me/prefs", body, tok).Code }
	if c := put(`{"task_views":{"l1":"board","today":"timeline"}}`); c != http.StatusOK {
		t.Fatalf("set: %d", c)
	}
	if c := put(`{"task_views":{"l2":"board"}}`); c != http.StatusOK {
		t.Fatalf("another: %d", c)
	}
	if c := put(`{"task_views":{"l1":"list","today":""}}`); c != http.StatusOK {
		t.Fatalf("forget: %d", c)
	}
	if c := put(`{"task_views":{"l1":"gantt"}}`); c != http.StatusBadRequest {
		t.Errorf("an unknown view: %d", c)
	}
	decode(t, authdo(r, "GET", "/api/v1/me/prefs", "", tok), &p)
	if len(p.TaskViews) != 1 || p.TaskViews["l2"] != "board" {
		t.Fatalf("kept: %+v", p.TaskViews)
	}
}
