package db

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/joaoteixeira10/orbit/api/internal/feature"
	"github.com/joaoteixeira10/orbit/api/internal/models"

	"gorm.io/gorm"
)

// Versioned migrations. AutoMigrate still adds the tables, columns and
// indexes the models name; what it can't do (move data, rename, drop) is a
// numbered migration here, done once per database, in order, each in its
// own transaction together with its row in schema_migrations.
//
// The rules: only ever append; a released migration never changes and its
// number is never used again; each must also be safe on a database where
// its work is already done. Numbers 1 to 6 ran on every start before this
// list was kept, so a database from before runs them once more, to no
// effect. A restore migrates the archive's database on the side and copies
// its schema_migrations with the rest, so the two always agree.
type migration struct {
	id   int
	name string
	up   func(tx *gorm.DB) error
}

var migrations = []migration{
	{1, "calendar links: drop the one-per-workspace index", dropCalDAVWorkspaceIndex},
	{2, "tasks: the single assignee into the list", migrateAssignees},
	{3, "lists get their folders; Files on where things live in folders", migrateListFolders},
	{4, "Board, Timeline and Charts become views of Tasks", migrateTaskViews},
	{5, "members from before groups: their role is their own", directRoles},
	{6, "files from before versions: each its own first", fileLineage},
	{7, "feature flags: an instance from before keeps the integrations it had on", keepFeatureDefaults},
	{8, "tasks get short ids: each workspace a key, its tasks numbered", numberTasks},
}

// ErrNewerDatabase: the database has a migration this version doesn't know,
// so a newer version opened it. Starting would undo what that one changed;
// go back with the copy BACKUP_BEFORE_MIGRATE made, or run the newer version.
var ErrNewerDatabase = errors.New("the database was migrated by a newer version")

// runMigrations does list's migrations the database hasn't had yet.
func runMigrations(gdb *gorm.DB, list []migration) error {
	var done []models.SchemaMigration
	if err := gdb.Order("id").Find(&done).Error; err != nil {
		return fmt.Errorf("schema_migrations: %w", err)
	}
	known := make(map[int]bool, len(list))
	for _, m := range list {
		known[m.id] = true
	}
	have := make(map[int]bool, len(done))
	for _, d := range done {
		if !known[d.ID] {
			return fmt.Errorf("%w: migration %d (%s)", ErrNewerDatabase, d.ID, d.Name)
		}
		have[d.ID] = true
	}
	for _, m := range list {
		if have[m.id] {
			continue
		}
		err := gdb.Transaction(func(tx *gorm.DB) error {
			if err := m.up(tx); err != nil {
				return err
			}
			return tx.Create(&models.SchemaMigration{ID: m.id, Name: m.name, AppliedAt: time.Now().UTC()}).Error
		})
		if err != nil {
			return fmt.Errorf("migration %d (%s): %w", m.id, m.name, err)
		}
		log.Printf("migration %d done: %s", m.id, m.name)
	}
	return nil
}

// dropCalDAVWorkspaceIndex: a workspace syncs several calendars now, so its
// links' old one-per-workspace index goes (a plain one replaces it).
func dropCalDAVWorkspaceIndex(tx *gorm.DB) error {
	if m := tx.Migrator(); m.HasIndex(&models.CalDAVLink{}, "idx_cal_dav_links_workspace_id") {
		return m.DropIndex(&models.CalDAVLink{}, "idx_cal_dav_links_workspace_id")
	}
	return nil
}

// directRoles: members from before groups; their role is their own.
func directRoles(tx *gorm.DB) error {
	return tx.Exec("UPDATE workspace_members SET direct_role = role WHERE direct_role = '' AND NOT EXISTS (SELECT 1 FROM workspace_groups WHERE workspace_groups.workspace_id = workspace_members.workspace_id)").Error
}

// fileLineage: files from before versions; each is its own first.
func fileLineage(tx *gorm.DB) error {
	return tx.Exec("UPDATE uploads SET lineage = id WHERE lineage IS NULL OR lineage = ''").Error
}

// keepFeatureDefaults: since 0.16 the integrations that shipped on (Git,
// calendar feeds, CalDAV sync, personal channels, public forms and sites,
// connected apps) start off. An instance from before — it has users — whose
// owner never saved a flag keeps them on; a new one (no users yet: the admin
// is made after the migrations) starts from the new defaults.
func keepFeatureDefaults(tx *gorm.DB) error {
	var users int64
	if err := tx.Model(&models.User{}).Count(&users).Error; err != nil {
		return err
	}
	if users == 0 {
		return nil
	}
	return feature.KeepLegacy(tx)
}

// numberTasks gives each workspace without one a task key (its name's
// initials, not one its creator's other workspaces have) and numbers its
// tasks without a number, oldest first, after the highest it has.
func numberTasks(tx *gorm.DB) error {
	var wss []models.Workspace
	if err := tx.Order("created_at, id").Find(&wss).Error; err != nil {
		return err
	}
	taken := map[string]map[string]bool{} // creator → keys
	for _, w := range wss {
		if w.TaskKey != "" {
			if taken[w.CreatedBy] == nil {
				taken[w.CreatedBy] = map[string]bool{}
			}
			taken[w.CreatedBy][w.TaskKey] = true
		}
	}
	for _, w := range wss {
		if w.TaskKey == "" {
			if taken[w.CreatedBy] == nil {
				taken[w.CreatedBy] = map[string]bool{}
			}
			k := models.FreeTaskKey(models.TaskKeyFrom(w.Name), taken[w.CreatedBy])
			taken[w.CreatedBy][k] = true
			if err := tx.Model(&models.Workspace{}).Where("id = ?", w.ID).UpdateColumn("task_key", k).Error; err != nil {
				return err
			}
		}
		var top struct{ Max *int }
		tx.Model(&models.Task{}).Select("MAX(number) AS max").Where("workspace_id = ?", w.ID).Scan(&top)
		n := 0
		if top.Max != nil {
			n = *top.Max
		}
		var ids []string
		if err := tx.Model(&models.Task{}).Where("workspace_id = ? AND number = 0", w.ID).Order("created_at, id").Pluck("id", &ids).Error; err != nil {
			return err
		}
		for _, id := range ids {
			n++
			if err := tx.Model(&models.Task{}).Where("id = ?", id).UpdateColumn("number", n).Error; err != nil {
				return err
			}
		}
		if err := tx.Model(&models.Workspace{}).Where("id = ? AND task_seq < ?", w.ID, n).UpdateColumn("task_seq", n).Error; err != nil {
			return err
		}
	}
	return nil
}
