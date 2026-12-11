package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/joaoteixeira10/orbit/api/internal/auth"
	"github.com/joaoteixeira10/orbit/api/internal/models"
	"github.com/joaoteixeira10/orbit/api/internal/planner"

	"github.com/gin-gonic/gin"
)

// A task's activity, as in Plane: who created it, renamed it, gave it a
// date or a priority, assigned whom, moved it, completed or reopened it. The
// details show it among the comments. Each change keeps what it was and what
// it became ("from" and "to"), so the panel can say "Priority: Low → High".
// Changes made by the git sync aren't recorded here (git has their history).

// notesKept is how much of the notes an edit keeps, each side (a diff of a
// longer text shows its start).
const notesKept = 4000

// recordTask writes the lines for what changed from before to after (before
// nil: it was just created). Several notes edits by one person within ten
// minutes are one line: from the text before the first, to the text after
// the last.
func (h *Handlers) recordTask(c *gin.Context, before *models.Task, after models.Task) {
	uid := auth.UserID(c)
	add := func(kind string, params map[string]any) {
		b, _ := json.Marshal(params)
		h.db.Create(&models.TaskEvent{TaskID: after.ID, WorkspaceID: after.WorkspaceID, ActorID: uid, Kind: kind, Params: string(b)})
	}
	// A line on the parent, for its sub-tasks (its checklist).
	onParent := func(kind string) {
		if after.ParentID == nil {
			return
		}
		b, _ := json.Marshal(map[string]any{"title": after.Title})
		h.db.Create(&models.TaskEvent{TaskID: *after.ParentID, WorkspaceID: after.WorkspaceID, ActorID: uid, Kind: kind, Params: string(b)})
	}
	if before == nil {
		add("created", nil)
		if ids := after.AssigneeList(); len(ids) > 0 {
			add("assigned", map[string]any{"names": h.namesOf(ids)})
		}
		onParent("subtask_added")
		return
	}
	b := *before
	if b.Title != after.Title {
		add("renamed", map[string]any{"from": b.Title, "to": after.Title})
	}
	if str(b.Start) != str(after.Start) {
		add("start", map[string]any{"from": str(b.Start), "to": str(after.Start)})
	}
	if str(b.Due) != str(after.Due) || str(b.DueTime) != str(after.DueTime) {
		add("due", map[string]any{"date": str(after.Due), "time": str(after.DueTime), "from_date": str(b.Due), "from_time": str(b.DueTime)})
	}
	if b.Priority != after.Priority {
		add("priority", map[string]any{"from": b.Priority, "to": after.Priority})
	}
	if b.Estimate != after.Estimate {
		add("estimate", map[string]any{"from": b.Estimate, "to": after.Estimate})
	}
	if tagsAdded, tagsRemoved := diffSets(decodeTags(b.Tags), decodeTags(after.Tags)); len(tagsAdded)+len(tagsRemoved) > 0 {
		add("tags", map[string]any{"added": tagsAdded, "removed": tagsRemoved})
	}
	if b.SprintID != after.SprintID {
		add("sprint", map[string]any{"from": h.sprintName(b.SprintID), "to": h.sprintName(after.SprintID)})
	}
	if str(b.ParentID) != str(after.ParentID) {
		add("parent", map[string]any{"from": h.taskTitle(str(b.ParentID)), "to": h.taskTitle(str(after.ParentID))})
	}
	added, removed := diffSets(b.AssigneeList(), after.AssigneeList())
	if len(added) > 0 {
		add("assigned", map[string]any{"names": h.namesOf(added)})
	}
	if len(removed) > 0 {
		add("unassigned", map[string]any{"names": h.namesOf(removed)})
	}
	switch {
	case b.CompletedAt == nil && after.CompletedAt != nil:
		add("completed", nil)
		onParent("subtask_done")
	case b.CompletedAt != nil && after.CompletedAt == nil:
		add("reopened", nil)
		onParent("subtask_reopened")
	case b.ListID != after.ListID:
		add("moved", map[string]any{"from": h.listName(b.ListID), "list": h.listName(after.ListID)})
	case b.ColumnID != after.ColumnID && after.ParentID == nil:
		var l models.TaskList
		h.db.First(&l, "id = ?", after.ListID)
		cols := planner.DecodeColumns(l.Columns)
		if col, ok := planner.FindColumn(cols, after.ColumnID); ok {
			from := ""
			if was, ok := planner.FindColumn(cols, b.ColumnID); ok {
				from = was.Name
			}
			add("status", map[string]any{"from": from, "to": col.Name})
		}
	}
	if b.Notes != after.Notes {
		var last models.TaskEvent
		recent := h.db.Where("task_id = ? AND actor_id = ? AND kind = ? AND created_at > ?", after.ID, uid, "notes", time.Now().Add(-10*time.Minute)).
			Order("created_at desc").Limit(1).Find(&last).RowsAffected == 1
		if recent {
			p := map[string]any{}
			_ = json.Unmarshal([]byte(last.Params), &p)
			if _, had := p["from"]; had { // a line from before 0.16 keeps no text
				p["to"] = clip(after.Notes, notesKept)
				nb, _ := json.Marshal(p)
				h.db.Model(&models.TaskEvent{}).Where("id = ?", last.ID).Update("params", string(nb))
			}
		} else {
			add("notes", map[string]any{"from": clip(b.Notes, notesKept), "to": clip(after.Notes, notesKept)})
		}
	}
}

// diffSets: what's in now and not in was, and what was and isn't now (in
// their order).
func diffSets(was, now []string) (added, removed []string) {
	in := func(list []string, x string) bool {
		for _, y := range list {
			if y == x {
				return true
			}
		}
		return false
	}
	for _, x := range now {
		if !in(was, x) {
			added = append(added, x)
		}
	}
	for _, x := range was {
		if !in(now, x) {
			removed = append(removed, x)
		}
	}
	return added, removed
}

func decodeTags(raw string) []string {
	var tags []string
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &tags)
	}
	return tags
}

func (h *Handlers) listName(id string) string {
	var l models.TaskList
	h.db.Select("id", "name").Limit(1).Find(&l, "id = ?", id)
	return l.Name
}

func (h *Handlers) sprintName(id string) string {
	if id == "" {
		return ""
	}
	var s models.Sprint
	h.db.Select("id", "name").Limit(1).Find(&s, "id = ?", id)
	return s.Name
}

func (h *Handlers) taskTitle(id string) string {
	if id == "" {
		return ""
	}
	var t models.Task
	h.db.Select("id", "title").Limit(1).Find(&t, "id = ?", id)
	return t.Title
}

func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// namesOf are people's display names (or user names), in order.
func (h *Handlers) namesOf(ids []string) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, h.actorName(id))
	}
	return out
}

type activityResponse struct {
	ID        string         `json:"id"`
	Kind      string         `json:"kind"`
	ActorID   string         `json:"actor_id"`
	ActorName string         `json:"actor_name"`
	Params    map[string]any `json:"params"`
	CreatedAt time.Time      `json:"created_at"`
}

// taskActivity lists a task's activity, oldest first.
//
//	@Summary	A task's activity
//	@Tags		tasks
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id	path	string	true	"Task id"
//	@Success	200	{array}	activityResponse
//	@Router		/tasks/{id}/activity [get]
func (h *Handlers) taskActivity(c *gin.Context) {
	t, _, ok := h.commentTask(c, false)
	if !ok {
		return
	}
	var evs []models.TaskEvent
	h.db.Where("task_id = ?", t.ID).Order("created_at").Limit(500).Find(&evs)
	names := map[string]string{}
	out := make([]activityResponse, 0, len(evs))
	for _, e := range evs {
		if _, ok := names[e.ActorID]; !ok {
			names[e.ActorID] = h.actorName(e.ActorID)
		}
		p := map[string]any{}
		if e.Params != "" && e.Params != "null" {
			_ = json.Unmarshal([]byte(e.Params), &p)
		}
		out = append(out, activityResponse{ID: e.ID, Kind: e.Kind, ActorID: e.ActorID, ActorName: names[e.ActorID], Params: p, CreatedAt: e.CreatedAt})
	}
	c.JSON(http.StatusOK, out)
}
