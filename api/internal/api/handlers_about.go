package api

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/joaoteixeira10/orbit/api/internal/auth"
	"github.com/joaoteixeira10/orbit/api/internal/rbac"

	"github.com/joaoteixeira10/orbit/api/internal/models"
	"github.com/joaoteixeira10/orbit/api/internal/version"

	"github.com/gin-gonic/gin"
)

// settingVersionHistory is the Setting key storing the install history.
const settingVersionHistory = "version_history"

// VersionHistoryEntry records when a version started running.
type VersionHistoryEntry struct {
	Version     string `json:"version"`
	InstalledAt string `json:"installed_at"` // RFC3339
}

// about returns build info, update status, and version history.
//
//	@Summary	About / version info
//	@Tags		system
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{object}	map[string]any
//	@Router		/about [get]
func (h *Handlers) about(c *gin.Context) {
	c.JSON(http.StatusOK, h.aboutInfo(c))
}

// canSeeUpdates: the owner, and whoever holds system.updates (the built-in
// Admin does). Others see the version, not whether a newer one is out —
// nothing for them to do about it.
func canSeeUpdates(c *gin.Context) bool {
	return auth.IsOwner(c) || auth.Effective(c).HasGlobal(rbac.PSystemUpdates)
}

func (h *Handlers) aboutInfo(c *gin.Context) gin.H {
	b := version.Current()
	repoURL := version.RepositoryURL
	if h.updates != nil {
		repoURL = h.updates.RepoURL()
	}
	out := gin.H{
		"version":              b.Version,
		"go_version":           b.GoVersion,
		"commit":               b.Commit,
		"build_time":           b.BuildTime,
		"repository_url":       repoURL,
		"db_driver":            h.cfg.DBDriver,
		"latest_version":       "",
		"update_available":     false,
		"update_check_enabled": h.updates != nil && h.updates.Enabled(),
		"can_check_updates":    false,
		"version_history":      loadVersionHistory(h),
	}
	if h.updates != nil && canSeeUpdates(c) {
		out["latest_version"] = h.updates.Latest()
		out["update_available"] = h.updates.UpdateAvailable()
		out["can_check_updates"] = true
		out["update_check_hours"] = h.updateCheckHours()
		out["can_set_update_check"] = auth.IsOwner(c)
		out["update_check_error"] = h.updates.LastError()
		if t := h.updates.CheckedAt(); !t.IsZero() {
			out["update_checked_at"] = t.UTC().Format(time.RFC3339)
		}
	}
	return out
}

func (h *Handlers) updateCheckHours() int {
	var row models.Setting
	h.db.Where(&models.Setting{Key: version.SettingUpdateCheckHours}).First(&row)
	return version.UpdateCheckHours(row.Value)
}

// checkUpdatesNow asks the releases page now, instead of waiting for the next
// scheduled check (at most once every 30 seconds: a second ask within that
// answers what the first found).
//
//	@Summary	Check for an update now
//	@Tags		system
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{object}	map[string]any
//	@Failure	403	{object}	map[string]string
//	@Failure	404	{object}	map[string]string	"the update check is off (UPDATE_CHECK=false)"
//	@Router		/about/check-updates [post]
func (h *Handlers) checkUpdatesNow(c *gin.Context) {
	if h.updates == nil || !h.updates.Enabled() {
		c.JSON(http.StatusNotFound, gin.H{"error": "the update check is off"})
		return
	}
	if last := h.updates.CheckedAt(); last.IsZero() || time.Since(last) > 30*time.Second {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
		defer cancel()
		_ = h.updates.Check(ctx) // its error is in the answer (update_check_error)
	}
	c.JSON(http.StatusOK, h.aboutInfo(c))
}

// setUpdateCheck chooses how often the update check runs (the owner only).
//
//	@Summary	Choose how often to check for updates
//	@Tags		system
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		body	body		object{hours=int}	true	"1, 6, 12, 24 or 168"
//	@Success	200		{object}	map[string]any
//	@Failure	400		{object}	map[string]string
//	@Failure	403		{object}	map[string]string	"not the owner"
//	@Router		/about/update-check [put]
func (h *Handlers) setUpdateCheck(c *gin.Context) {
	var req struct {
		Hours int `json:"hours"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || !slices.Contains(version.UpdateCheckChoices, req.Hours) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "hours must be 1, 6, 12, 24 or 168"})
		return
	}
	before := h.updateCheckHours()
	if err := h.saveSetting(version.SettingUpdateCheckHours, strconv.Itoa(req.Hours)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save"})
		return
	}
	h.recordCtx(c, "system.update_check", "settings", "updates", gin.H{"hours": gin.H{"from": before, "to": req.Hours}})
	c.JSON(http.StatusOK, h.aboutInfo(c))
}

func loadVersionHistory(h *Handlers) []VersionHistoryEntry {
	var row models.Setting
	if err := h.db.Where(&models.Setting{Key: settingVersionHistory}).First(&row).Error; err != nil {
		return []VersionHistoryEntry{}
	}
	var hist []VersionHistoryEntry
	if err := json.Unmarshal([]byte(row.Value), &hist); err != nil {
		return []VersionHistoryEntry{}
	}
	return hist
}
