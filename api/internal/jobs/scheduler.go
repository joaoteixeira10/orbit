// Package jobs runs the in-process background scheduler: update checks, the
// sweeps of expired API tokens and single-use pre-auth tokens, scheduled
// backups, and the planner's work (calendar subscriptions, reminders, trash).
package jobs

import (
	"context"
	"time"

	"github.com/joaoteixeira10/orbit/api/internal/auth"
	"github.com/joaoteixeira10/orbit/api/internal/backup"
	"github.com/joaoteixeira10/orbit/api/internal/caldav"
	"github.com/joaoteixeira10/orbit/api/internal/calsync"
	"github.com/joaoteixeira10/orbit/api/internal/ephemeral"
	"github.com/joaoteixeira10/orbit/api/internal/events"
	"github.com/joaoteixeira10/orbit/api/internal/gitsync"
	"github.com/joaoteixeira10/orbit/api/internal/inbox"
	"github.com/joaoteixeira10/orbit/api/internal/keystore"
	"github.com/joaoteixeira10/orbit/api/internal/models"
	"github.com/joaoteixeira10/orbit/api/internal/notify"
	"github.com/joaoteixeira10/orbit/api/internal/version"

	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Scheduler owns the cron runner.
type Scheduler struct {
	sealer   *keystore.Sealer // scheduled backups (nil: none)
	db       *gorm.DB
	notifier *notify.Service
	updates  *version.Checker
	log      *zap.Logger
	cron     *cron.Cron
	calsync  *calsync.Syncer // planner jobs (nil: off)
	hub      *events.Hub     // reminders to open sessions
	inbox    *inbox.Service  // notifications (nil-safe)
	git      *gitsync.Engine // git-linked lists (nil: off)
	dav      *caldav.Syncer  // CalDAV-linked calendars (nil: off)
}

// NewScheduler builds a Scheduler.
func NewScheduler(db *gorm.DB, notifier *notify.Service, updates *version.Checker, log *zap.Logger) *Scheduler {
	return &Scheduler{db: db, notifier: notifier, updates: updates, log: log, cron: cron.New()}
}

// UseBackups turns on the hourly check of the owner's backup schedule.
func (s *Scheduler) UseBackups(sealer *keystore.Sealer) *Scheduler {
	s.sealer = sealer
	return s
}

// Start registers jobs and launches the cron runner. The update check also
// runs once right away, so a fresh instance knows its update status.
func (s *Scheduler) Start() {
	if s.updates != nil && s.updates.Enabled() {
		// Every 10 minutes it looks whether the chosen interval has passed.
		if _, err := s.cron.AddFunc("@every 10m", s.maybeCheckUpdates); err != nil {
			s.log.Error("schedule update check failed", zap.Error(err))
		}
	}
	if _, err := s.cron.AddFunc("@daily", s.sweepAPITokens); err != nil {
		s.log.Error("schedule API-token sweep failed", zap.Error(err))
	}
	if _, err := s.cron.AddFunc("@every 15m", s.sweepEphemeral); err != nil {
		s.log.Error("schedule ephemeral-token sweep failed", zap.Error(err))
	}
	if s.sealer != nil {
		if _, err := s.cron.AddFunc("@every 1h", s.scheduledBackup); err != nil {
			s.log.Error("schedule backup job failed", zap.Error(err))
		}
	}
	s.startPlanner()
	s.cron.Start()
	go s.checkUpdates() // prime update status at startup
	s.log.Info("scheduler started", zap.Bool("notifications", s.notifier.AnyEnabled()))
}

// UpdateCheckHours is how often the update check runs, as chosen (a Setting),
// or the default.
func UpdateCheckHours(db *gorm.DB) int {
	var row models.Setting
	db.Where(&models.Setting{Key: version.SettingUpdateCheckHours}).First(&row)
	return version.UpdateCheckHours(row.Value)
}

// maybeCheckUpdates checks when the chosen interval has passed since the last
// check (a "Check now" counts).
func (s *Scheduler) maybeCheckUpdates() {
	if s.updates == nil || !s.updates.Enabled() {
		return
	}
	last := s.updates.CheckedAt()
	if !last.IsZero() && time.Since(last) < time.Duration(UpdateCheckHours(s.db))*time.Hour {
		return
	}
	s.checkUpdates()
}

// checkUpdates polls the configured releases API for a newer version.
func (s *Scheduler) checkUpdates() {
	if s.updates == nil || !s.updates.Enabled() {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := s.updates.Check(ctx); err != nil {
		s.log.Warn("update check failed", zap.Error(err))
		return
	}
	s.log.Info("update check completed",
		zap.String("latest", s.updates.Latest()),
		zap.Bool("update_available", s.updates.UpdateAvailable()))
}

// sweepAPITokens deletes expired API tokens.
func (s *Scheduler) sweepAPITokens() {
	if n, err := auth.SweepExpiredAPITokens(s.db); err != nil {
		s.log.Warn("API-token sweep failed", zap.Error(err))
	} else if n > 0 {
		s.log.Info("swept expired API tokens", zap.Int64("count", n))
	}
}

// sweepEphemeral deletes expired single-use pre-auth tokens (OIDC state,
// WebAuthn challenges, SSO codes, SSE tickets) that were never redeemed.
func (s *Scheduler) sweepEphemeral() {
	if n, err := ephemeral.New(s.db).Sweep(); err != nil {
		s.log.Warn("ephemeral-token sweep failed", zap.Error(err))
	} else if n > 0 {
		s.log.Debug("swept expired ephemeral tokens", zap.Int64("count", n))
	}
}

// scheduledBackup writes the owner's automatic backup when it is due.
func (s *Scheduler) scheduledBackup() {
	r := backup.RunDueScheduled(s.db, s.sealer, version.Current().Version, time.Now())
	switch {
	case r == nil:
	case r.OK:
		s.log.Info("scheduled backup written", zap.String("where", r.Where))
	default:
		s.log.Warn("scheduled backup failed (retried in an hour)", zap.String("error", r.Error))
	}
}

// Stop halts the scheduler, waiting for running jobs.
func (s *Scheduler) Stop() {
	ctx := s.cron.Stop()
	<-ctx.Done()
}
