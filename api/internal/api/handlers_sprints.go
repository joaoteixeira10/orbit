package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/joaoteixeira10/orbit/api/internal/auth"
	"github.com/joaoteixeira10/orbit/api/internal/models"
	"github.com/joaoteixeira10/orbit/api/internal/planner"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Sprints: time boxes of a task list. A sprint has a name, a goal, its first
// and last day, and the tasks put in it (the others are the list's backlog).
// Closing one moves its unfinished tasks to another open sprint or the
// backlog. A sprint can stand for a git milestone on a linked list.

type sprintResponse struct {
	models.Sprint
	Tasks int64 `json:"tasks"` // top-level tasks in it
	Done  int64 `json:"done"`  // of which done
}

type sprintRequest struct {
	Name  *string `json:"name" binding:"omitempty,max=100"`
	Goal  *string `json:"goal" binding:"omitempty,max=500"`
	Start *string `json:"start"` // YYYY-MM-DD
	End   *string `json:"end"`   // YYYY-MM-DD, on or after start
	// A linked list: the milestone it stands for (a ref from
	// GET /lists/{id}/git/milestones; 0 = none) and its title.
	GitMilestoneID *int64  `json:"git_milestone_id"`
	GitMilestone   *string `json:"git_milestone" binding:"omitempty,max=255"`
}

func (req sprintRequest) apply(sp *models.Sprint) string {
	if req.Name != nil {
		sp.Name = strings.TrimSpace(*req.Name)
	}
	if sp.Name == "" {
		return "give the sprint a name"
	}
	if req.Goal != nil {
		sp.Goal = strings.TrimSpace(*req.Goal)
	}
	if req.Start != nil {
		sp.Start = *req.Start
	}
	if req.End != nil {
		sp.End = *req.End
	}
	if !planner.ValidDate(sp.Start) || !planner.ValidDate(sp.End) {
		return "give its first and last day (YYYY-MM-DD)"
	}
	if sp.End < sp.Start {
		return "a sprint ends on or after its first day"
	}
	if req.GitMilestoneID != nil {
		sp.GitMilestoneID, sp.GitMilestone = *req.GitMilestoneID, ""
		if sp.GitMilestoneID != 0 && req.GitMilestone != nil {
			sp.GitMilestone = strings.TrimSpace(*req.GitMilestone)
		}
	}
	return ""
}

// sprintAccess loads :id and checks the caller may (need) its workspace.
func (h *Handlers) sprintAccess(c *gin.Context, need string) (models.Sprint, bool) {
	var sp models.Sprint
	if err := h.db.First(&sp, "id = ?", c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "sprint not found"})
		return sp, false
	}
	_, _, ok := h.wsAccess(c, sp.WorkspaceID, need)
	return sp, ok
}

func (h *Handlers) sprintResponses(list []models.Sprint) []sprintResponse {
	out := make([]sprintResponse, len(list))
	for i, sp := range list {
		out[i] = sprintResponse{Sprint: sp}
		base := h.db.Model(&models.Task{}).Where("sprint_id = ? AND parent_id IS NULL", sp.ID)
		base.Session(&gorm.Session{}).Count(&out[i].Tasks)
		base.Session(&gorm.Session{}).Where("completed_at IS NOT NULL").Count(&out[i].Done)
	}
	return out
}

// listSprints lists a list's sprints, by their first day.
//
//	@Summary	Sprints of a task list
//	@Tags		tasks
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id	path		string	true	"List id"
//	@Success	200	{array}		sprintResponse
//	@Router		/lists/{id}/sprints [get]
func (h *Handlers) listSprints(c *gin.Context) {
	l, ok := h.listAccess(c, models.WSViewer)
	if !ok {
		return
	}
	var list []models.Sprint
	h.db.Where("list_id = ?", l.ID).Order("start, created_at").Find(&list)
	c.JSON(http.StatusOK, h.sprintResponses(list))
}

// createSprint adds a sprint to a list.
//
//	@Summary	Create a sprint
//	@Tags		tasks
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id		path		string			true	"List id"
//	@Param		body	body		sprintRequest	true	"Sprint"
//	@Success	201		{object}	sprintResponse
//	@Router		/lists/{id}/sprints [post]
func (h *Handlers) createSprint(c *gin.Context) {
	l, ok := h.listAccess(c, models.WSEditor)
	if !ok {
		return
	}
	var req sprintRequest
	if !bindJSON(c, &req) {
		return
	}
	sp := models.Sprint{WorkspaceID: l.WorkspaceID, ListID: l.ID}
	if msg := req.apply(&sp); msg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}
	if err := h.db.Create(&sp).Error; err != nil {
		h.internalError(c, err, "could not create the sprint")
		return
	}
	h.claimMilestoneTasks(sp)
	h.publishWS(c, l.WorkspaceID, "tasks")
	c.JSON(http.StatusCreated, h.sprintResponses([]models.Sprint{sp})[0])
}

// claimMilestoneTasks puts a milestone sprint's open issues in it (those of
// its list with that milestone, not in another sprint).
func (h *Handlers) claimMilestoneTasks(sp models.Sprint) {
	if sp.GitMilestoneID == 0 || sp.ClosedAt != nil {
		return
	}
	h.db.Model(&models.Task{}).Where("list_id = ? AND git_milestone_id = ? AND (sprint_id = '' OR sprint_id IS NULL)", sp.ListID, sp.GitMilestoneID).
		Update("sprint_id", sp.ID)
}

// updateSprint changes a sprint's name, goal, days or milestone.
//
//	@Summary	Update a sprint
//	@Tags		tasks
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id		path		string			true	"Sprint id"
//	@Param		body	body		sprintRequest	true	"Fields to change"
//	@Success	200		{object}	sprintResponse
//	@Router		/sprints/{id} [put]
func (h *Handlers) updateSprint(c *gin.Context) {
	sp, ok := h.sprintAccess(c, models.WSEditor)
	if !ok {
		return
	}
	var req sprintRequest
	if !bindJSON(c, &req) {
		return
	}
	if msg := req.apply(&sp); msg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}
	if err := h.db.Save(&sp).Error; err != nil {
		h.internalError(c, err, "could not save the sprint")
		return
	}
	h.claimMilestoneTasks(sp)
	h.publishWS(c, sp.WorkspaceID, "tasks")
	c.JSON(http.StatusOK, h.sprintResponses([]models.Sprint{sp})[0])
}

// deleteSprint removes a sprint; its tasks go back to the backlog.
//
//	@Summary	Delete a sprint
//	@Tags		tasks
//	@Security	BearerAuth
//	@Param		id	path	string	true	"Sprint id"
//	@Success	204
//	@Router		/sprints/{id} [delete]
func (h *Handlers) deleteSprint(c *gin.Context) {
	sp, ok := h.sprintAccess(c, models.WSEditor)
	if !ok {
		return
	}
	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.Task{}).Where("sprint_id = ?", sp.ID).Update("sprint_id", "").Error; err != nil {
			return err
		}
		return tx.Delete(&sp).Error
	})
	if err != nil {
		h.internalError(c, err, "could not delete the sprint")
		return
	}
	h.publishWS(c, sp.WorkspaceID, "tasks")
	c.Status(http.StatusNoContent)
}

type sprintCloseRequest struct {
	// MoveTo: an open sprint of the same list for the unfinished tasks; ""
	// the backlog.
	MoveTo string `json:"move_to"`
}

// closeSprint closes a sprint: its unfinished tasks move to another open
// sprint of the list, or the backlog. A move into a milestone sprint gives
// those issues its milestone (sent to git with the next sync).
//
//	@Summary	Close a sprint
//	@Tags		tasks
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id		path		string				true	"Sprint id"
//	@Param		body	body		sprintCloseRequest	false	"Where the unfinished tasks go"
//	@Success	200		{object}	map[string]any
//	@Router		/sprints/{id}/close [post]
func (h *Handlers) closeSprint(c *gin.Context) {
	sp, ok := h.sprintAccess(c, models.WSEditor)
	if !ok {
		return
	}
	var req sprintCloseRequest
	_ = c.ShouldBindJSON(&req) // the body is optional
	if sp.ClosedAt != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "the sprint is already closed"})
		return
	}
	var to models.Sprint
	if req.MoveTo != "" {
		if h.db.Where("id = ? AND list_id = ? AND closed_at IS NULL", req.MoveTo, sp.ListID).Limit(1).Find(&to).Error != nil || to.ID == "" || to.ID == sp.ID {
			c.JSON(http.StatusBadRequest, gin.H{"error": "move them to an open sprint of this list"})
			return
		}
	}
	now := time.Now()
	var moved int64
	err := h.db.Transaction(func(tx *gorm.DB) error {
		open := tx.Model(&models.Task{}).Where("sprint_id = ? AND completed_at IS NULL", sp.ID)
		res := open.Session(&gorm.Session{}).Update("sprint_id", to.ID)
		if res.Error != nil {
			return res.Error
		}
		moved = res.RowsAffected
		if to.ID != "" && to.GitMilestoneID != 0 {
			if err := tx.Model(&models.Task{}).Where("sprint_id = ? AND completed_at IS NULL AND git_issue_id <> 0 AND git_milestone_id <> ?", to.ID, to.GitMilestoneID).
				Updates(map[string]any{"git_milestone_id": to.GitMilestoneID, "git_milestone": to.GitMilestone, "git_dirty": true, "git_dirty_by": auth.UserID(c)}).Error; err != nil {
				return err
			}
		}
		return tx.Model(&sp).Update("closed_at", &now).Error
	})
	if err != nil {
		h.internalError(c, err, "could not close the sprint")
		return
	}
	sp.ClosedAt = &now
	h.publishWS(c, sp.WorkspaceID, "tasks")
	c.JSON(http.StatusOK, gin.H{"sprint": h.sprintResponses([]models.Sprint{sp})[0], "moved": moved})
}

type burndownDay struct {
	Date      string `json:"date"`
	Remaining int    `json:"remaining"` // tasks of the sprint not done at the day's end
}

// sprintBurndown is how many of the sprint's tasks were still open at the
// end of each of its days (up to today; the server's days, UTC). A task
// counts from when it was made, so one added late raises the line.
//
//	@Summary	A sprint's burndown
//	@Tags		tasks
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id		path		string	true	"Sprint id"
//	@Param		today	query		string	false	"Local date (YYYY-MM-DD): the last day shown"
//	@Success	200		{object}	map[string]any
//	@Router		/sprints/{id}/burndown [get]
func (h *Handlers) sprintBurndown(c *gin.Context) {
	sp, ok := h.sprintAccess(c, models.WSViewer)
	if !ok {
		return
	}
	var tasks []models.Task
	h.db.Select("id", "created_at", "completed_at").Where("sprint_id = ? AND parent_id IS NULL", sp.ID).Find(&tasks)
	last := sp.End
	if today := c.Query("today"); planner.ValidDate(today) && today < last {
		last = today
	}
	start, _ := time.Parse(planner.DateLayout, sp.Start)
	end, _ := time.Parse(planner.DateLayout, last)
	days := []burndownDay{}
	for d := start; !d.After(end) && len(days) < 366; d = d.AddDate(0, 0, 1) {
		cut := d.AddDate(0, 0, 1) // the day's end
		n := 0
		for _, t := range tasks {
			if t.CreatedAt.Before(cut) && (t.CompletedAt == nil || !t.CompletedAt.Before(cut)) {
				n++
			}
		}
		days = append(days, burndownDay{Date: d.Format(planner.DateLayout), Remaining: n})
	}
	c.JSON(http.StatusOK, gin.H{"start": sp.Start, "end": sp.End, "total": len(tasks), "days": days})
}
