package db

import (
	"errors"
	"testing"
	"time"

	"github.com/joaoteixeira10/orbit/api/internal/feature"
	"github.com/joaoteixeira10/orbit/api/internal/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func emptyDB(t *testing.T) *gorm.DB {
	t.Helper()
	g, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if sqlDB, err := g.DB(); err == nil {
		sqlDB.SetMaxOpenConns(1)
	}
	return g
}

// The list only grows: numbers go up, none used twice.
func TestMigrationsInOrder(t *testing.T) {
	for i, m := range migrations {
		if m.id != i+1 || m.name == "" || m.up == nil {
			t.Fatalf("migration %d: id %d %q", i, m.id, m.name)
		}
	}
}

// Each migration runs once and is recorded; one that fails leaves no row
// and no change; a database with a number this version doesn't know is
// refused.
func TestRunMigrations(t *testing.T) {
	g := emptyDB(t)
	if err := g.AutoMigrate(&models.SchemaMigration{}, &models.Setting{}); err != nil {
		t.Fatal(err)
	}
	runs := 0
	list := []migration{{1, "count", func(tx *gorm.DB) error { runs++; return nil }}}
	for range 2 {
		if err := runMigrations(g, list); err != nil {
			t.Fatal(err)
		}
	}
	if runs != 1 {
		t.Fatalf("ran %d times, want once", runs)
	}

	boom := errors.New("boom")
	list = append(list, migration{2, "fails", func(tx *gorm.DB) error {
		if err := tx.Create(&models.Setting{Key: "half", Value: "done"}).Error; err != nil {
			return err
		}
		return boom
	}})
	if err := runMigrations(g, list); !errors.Is(err, boom) {
		t.Fatalf("want the failure, got %v", err)
	}
	var n int64
	g.Model(&models.SchemaMigration{}).Count(&n)
	if n != 1 {
		t.Fatalf("%d recorded, want 1", n)
	}
	g.Model(&models.Setting{}).Where("key = ?", "half").Count(&n)
	if n != 0 {
		t.Fatal("a failed migration's change was kept")
	}

	if err := runMigrations(g, nil); !errors.Is(err, ErrNewerDatabase) {
		t.Fatalf("a database ahead of this version: got %v", err)
	}
}

// A whole Migrate records every migration; running it again changes nothing.
func TestMigrateRecordsAll(t *testing.T) {
	g := emptyDB(t)
	for range 2 {
		if err := Migrate(g); err != nil {
			t.Fatal(err)
		}
	}
	var n int64
	g.Model(&models.SchemaMigration{}).Count(&n)
	if int(n) != len(migrations) {
		t.Fatalf("%d recorded, want %d", n, len(migrations))
	}
}

// Migration 7: an instance with users and no saved flags keeps the old
// defaults (the integrations on); an empty one (a new install) gets none
// stored, so the lean defaults apply.
func TestKeepFeatureDefaults(t *testing.T) {
	g := emptyDB(t)
	if err := g.AutoMigrate(&models.User{}, &models.Setting{}); err != nil {
		t.Fatal(err)
	}
	if err := keepFeatureDefaults(g); err != nil {
		t.Fatal(err)
	}
	if feature.Enabled(g, feature.GitIntegration) {
		t.Fatal("a new install got the old defaults")
	}
	if err := g.Create(&models.User{ID: "u1", Username: "old"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := keepFeatureDefaults(g); err != nil {
		t.Fatal(err)
	}
	if !feature.Enabled(g, feature.GitIntegration) || !feature.Enabled(g, feature.ConnectedApps) {
		t.Fatalf("an older instance lost its integrations: %v", feature.All(g))
	}
}

// TestNumberTasks: older workspaces get a key (their creator's two don't
// share one) and their tasks numbers, oldest first; run again, nothing
// changes; a new task then takes the next number.
func TestNumberTasks(t *testing.T) {
	g := emptyDB(t)
	if err := g.AutoMigrate(&models.Workspace{}, &models.Task{}); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	g.Exec("INSERT INTO workspaces (id, name, created_by, created_at, task_key, task_seq) VALUES ('w1','Home','u1',?,'',0), ('w2','Hobbies','u1',?,'',0)", now, now.Add(time.Second))
	for i, id := range []string{"t3", "t1", "t2"} {
		g.Exec("INSERT INTO tasks (id, workspace_id, list_id, column_id, title, created_at, number) VALUES (?, 'w1', 'l', 'c', ?, ?, 0)", id, id, now.Add(time.Duration(i)*time.Minute))
	}
	for range 2 {
		if err := numberTasks(g); err != nil {
			t.Fatal(err)
		}
	}
	var ws []models.Workspace
	g.Order("created_at").Find(&ws)
	if ws[0].TaskKey != "HOM" || ws[1].TaskKey != "HOB" || ws[0].TaskSeq != 3 {
		t.Fatalf("workspaces: %+v", ws)
	}
	var ts []models.Task
	g.Order("number").Find(&ts)
	if len(ts) != 3 || ts[0].ID != "t3" || ts[2].ID != "t2" || ts[2].Number != 3 {
		t.Fatalf("tasks: %+v", ts)
	}
	nt := models.Task{WorkspaceID: "w1", ListID: "l", ColumnID: "c", Title: "new"}
	if err := g.Create(&nt).Error; err != nil || nt.Number != 4 {
		t.Fatalf("a new task: %d %v", nt.Number, err)
	}
}
