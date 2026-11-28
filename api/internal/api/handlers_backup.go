package api

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/joaoteixeira10/orbit/api/internal/backup"
	"github.com/joaoteixeira10/orbit/api/internal/models"
	"github.com/joaoteixeira10/orbit/api/internal/uploads"
	"github.com/joaoteixeira10/orbit/api/internal/version"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type backupExportRequest struct {
	// Passphrase (12+ characters): a portable archive, opened with it instead
	// of ORBIT_MASTER_KEY. Empty = sealed with the master key.
	Passphrase string `json:"passphrase"`
}

// exportBackup downloads an encrypted archive of the whole database (owner).
//
//	@Summary	Export an encrypted backup
//	@Tags		backup
//	@Accept		json
//	@Produce	application/json
//	@Security	BearerAuth
//	@Param		body	body	backupExportRequest	false	"Optional passphrase"
//	@Success	200		{file}	binary
//	@Router		/backup/export [post]
func (h *Handlers) exportBackup(c *gin.Context) {
	var req backupExportRequest
	_ = c.ShouldBindJSON(&req) // the body is optional
	if !backup.Supported(h.db) {
		c.JSON(http.StatusConflict, gin.H{"error": backup.ErrNotSQLite.Error()})
		return
	}
	archive, err := backup.Export(h.db, h.sealer, req.Passphrase, version.Current().Version, time.Now())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	mode := "masterkey"
	if req.Passphrase != "" {
		mode = "passphrase"
	}
	h.recordCtx(c, "backup.export", "backup", mode, gin.H{"mode": mode, "bytes": len(archive)})
	h.securityAlert(c, "backup_export", "An encrypted backup was exported ("+mode+")")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="orbit-backup-%s-%s.json"`, mode, time.Now().UTC().Format("20060102-150405")))
	c.Data(http.StatusOK, "application/json", archive)
}

type backupScheduleView struct {
	backup.Schedule
	Last backup.LastRun `json:"last"`
	// Supported: backups can be made here (SQLite); on PostgreSQL they're
	// made with its own tools.
	Supported bool `json:"supported"`
	// FilesStore is where files' bytes are kept (db, dir or s3): only in
	// the database are they in the archive.
	FilesStore string `json:"files_store"`
}

// getBackupSchedule returns the automatic backup and how its last run went (owner).
//
//	@Summary	Scheduled backups
//	@Tags		backup
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{object}	backupScheduleView
//	@Router		/backup/schedule [get]
func (h *Handlers) getBackupSchedule(c *gin.Context) {
	c.JSON(http.StatusOK, backupScheduleView{backup.LoadSchedule(h.db), backup.LoadLastRun(h.db), backup.Supported(h.db), uploads.Current().Kind()})
}

// updateBackupSchedule sets the automatic backup (owner).
//
//	@Summary	Set scheduled backups
//	@Tags		backup
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		body	body		backup.Schedule	true	"Schedule"
//	@Success	200		{object}	backupScheduleView
//	@Router		/backup/schedule [put]
func (h *Handlers) updateBackupSchedule(c *gin.Context) {
	var s backup.Schedule
	if !bindJSON(c, &s) {
		return
	}
	if s.Dest == "" {
		s.Dest = "dir"
	}
	if err := s.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := backup.SaveSchedule(h.db, s); err != nil {
		h.internalError(c, err, "could not save the schedule")
		return
	}
	h.recordCtx(c, "backup.schedule_update", "backup", "", gin.H{"enabled": s.Enabled, "interval_hours": s.IntervalHours, "dest": s.Dest, "keep": s.Keep})
	h.getBackupSchedule(c)
}

// runBackupNow writes one scheduled-style backup now, to test the destination (owner).
//
//	@Summary	Run the scheduled backup now
//	@Tags		backup
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{object}	backup.LastRun
//	@Router		/backup/run [post]
func (h *Handlers) runBackupNow(c *gin.Context) {
	s := backup.LoadSchedule(h.db)
	if s.Dest == "" {
		s.Dest = "dir"
	}
	s.Enabled = true
	if s.IntervalHours == 0 {
		s.IntervalHours = 24
	}
	if err := s.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "set the destination first: " + err.Error()})
		return
	}
	r := backup.RunNow(h.db, h.sealer, s, version.Current().Version, time.Now())
	h.recordCtx(c, "backup.run", "backup", "", gin.H{"ok": r.OK, "where": r.Where, "error": r.Error})
	status := http.StatusOK
	if !r.OK {
		status = http.StatusBadGateway
	}
	c.JSON(status, r)
}

// restoreBackup replaces the running server's data — accounts, workspaces,
// settings, files kept in the database — with an uploaded archive of this
// install (multipart: "file", and "passphrase" for a passphrase archive),
// as NTE's Owner → Backups. The audit log stays, with the restore in it.
// Everyone signs in again after: the sessions are the archive's, and the
// access tokens from before stop working.
//
//	@Summary	Restore an encrypted backup into the running server
//	@Tags		backup
//	@Accept		multipart/form-data
//	@Produce	json
//	@Security	BearerAuth
//	@Param		file		formData	file	true	"The archive"
//	@Param		passphrase	formData	string	false	"Its passphrase (passphrase archives)"
//	@Success	200			{object}	backup.Restored
//	@Router		/backup/restore [post]
func (h *Handlers) restoreBackup(c *gin.Context) {
	if !backup.Supported(h.db) {
		c.JSON(http.StatusConflict, gin.H{"error": backup.ErrNotSQLite.Error()})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, backup.MaxArchive+(1<<20))
	mr, err := c.Request.MultipartReader()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "send the archive as a form upload"})
		return
	}
	var archive []byte
	pass := ""
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "the upload was cut short"})
			return
		}
		switch part.FormName() {
		case "file":
			if archive, err = io.ReadAll(io.LimitReader(part, backup.MaxArchive+1)); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "the upload was cut short"})
				return
			}
		case "passphrase":
			b, _ := io.ReadAll(io.LimitReader(part, 1024))
			pass = string(b)
		}
	}
	if len(archive) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no archive was sent"})
		return
	}
	if len(archive) > backup.MaxArchive {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "the archive is larger than 1 GB"})
		return
	}
	env, err := backup.Open(archive)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if env.NeedsPassphrase() && pass == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "this archive was made with a passphrase: enter it"})
		return
	}
	r, err := backup.RestoreLive(h.db, archive, pass, h.cfg.MasterKey)
	if err != nil {
		h.recordCtx(c, "backup.restore_failed", "backup", env.Mode, gin.H{"ok": false, "error": err.Error(), "created": env.CreatedAt})
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// Everyone signs in again: the archive's sessions are revoked, and the
	// access tokens issued before stop working (a newer token version).
	if err := h.db.Model(&models.RefreshToken{}).Where("revoked = ?", false).Update("revoked", true).Error; err != nil {
		h.internalError(c, err, "restored, but couldn't sign everyone out")
		return
	}
	if err := h.db.Model(&models.User{}).Where("1 = 1").Update("token_version", gorm.Expr("token_version + 1")).Error; err != nil {
		h.internalError(c, err, "restored, but couldn't sign everyone out")
		return
	}
	h.recordCtx(c, "backup.restore", "backup", env.Mode, gin.H{"created": env.CreatedAt, "version": env.AppVersion, "mode": env.Mode})
	if h.log != nil {
		h.log.Info("backup: restored from the page", zap.String("mode", env.Mode), zap.String("created", env.CreatedAt), zap.String("version", env.AppVersion))
	}
	// Every open page: the data changed under it — sign in again.
	if h.events != nil {
		h.events.Broadcast(`{"type":"restored"}`)
	}
	c.JSON(http.StatusOK, r)
}
