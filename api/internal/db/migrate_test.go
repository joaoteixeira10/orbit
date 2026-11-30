package db

import (
	"testing"

	"github.com/joaoteixeira10/orbit/api/internal/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// TestMigrateAssignees: a task's single assignee (the old column) becomes
// its assignees list, once.
func TestMigrateAssignees(t *testing.T) {
	g, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if sqlDB, err := g.DB(); err == nil {
		sqlDB.SetMaxOpenConns(1)
	}
	if err := g.Exec("CREATE TABLE tasks (id text PRIMARY KEY, workspace_id text, list_id text, column_id text, title text, assignee_id text)").Error; err != nil {
		t.Fatal(err)
	}
	g.Exec("INSERT INTO tasks (id, workspace_id, list_id, column_id, title, assignee_id) VALUES ('t1','w','l','c','Mine','u1'), ('t2','w','l','c','Nobody''s',NULL)")
	if err := Migrate(g); err != nil {
		t.Fatal(err)
	}
	var t1, t2 models.Task
	g.First(&t1, "id = ?", "t1")
	g.First(&t2, "id = ?", "t2")
	if !t1.AssignedTo("u1") || len(t2.AssigneeList()) != 0 {
		t.Fatalf("after: %q, %q", t1.Assignees, t2.Assignees)
	}
	// Unassigning afterwards sticks: a second migration doesn't bring u1 back.
	g.Model(&models.Task{}).Where("id = ?", "t1").Update("assignees", "[]")
	if err := Migrate(g); err != nil {
		t.Fatal(err)
	}
	g.First(&t1, "id = ?", "t1")
	if len(t1.AssigneeList()) != 0 {
		t.Fatalf("came back: %q", t1.Assignees)
	}
}

// TestMigrateListFolders: once, every list gets its folder and Files turns
// on where things live in folders (not in a habits-only workspace); an
// unjoined folder afterwards stays unjoined.
func TestMigrateListFolders(t *testing.T) {
	g, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if sqlDB, err := g.DB(); err == nil {
		sqlDB.SetMaxOpenConns(1)
	}
	if err := g.AutoMigrate(models.AllModels()...); err != nil {
		t.Fatal(err)
	}
	g.Create(&models.Workspace{Base: models.Base{ID: "w1"}, Name: "Work", Modules: `["home","tasks"]`})
	g.Create(&models.Workspace{Base: models.Base{ID: "w2"}, Name: "Habits", Modules: `["home","habits"]`})
	g.Create(&models.TaskList{Base: models.Base{ID: "l1"}, WorkspaceID: "w1", Name: "Launch", Color: "#ff9500"})
	if err := Migrate(g); err != nil {
		t.Fatal(err)
	}
	var f models.Folder
	if g.First(&f, "list_id = ?", "l1").Error != nil || f.Name != "Launch" || f.WorkspaceID != "w1" {
		t.Fatalf("the list's folder: %+v", f)
	}
	var w1, w2 models.Workspace
	g.First(&w1, "id = ?", "w1")
	g.First(&w2, "id = ?", "w2")
	if w1.Modules != `["home","tasks","files"]` || w2.Modules != `["home","habits"]` {
		t.Fatalf("modules: %s / %s", w1.Modules, w2.Modules)
	}
	g.Model(&models.Folder{}).Where("id = ?", f.ID).Update("list_id", "")
	if err := Migrate(g); err != nil {
		t.Fatal(err)
	}
	var n int64
	g.Model(&models.Folder{}).Where("list_id = ?", "l1").Count(&n)
	if n != 0 {
		t.Fatal("a second start joined the folder again")
	}
}

// TestMigrateCalendarLinks: the old one-calendar-per-workspace index goes,
// so a workspace can sync several.
func TestMigrateCalendarLinks(t *testing.T) {
	g, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := g.AutoMigrate(models.AllModels()...); err != nil {
		t.Fatal(err)
	}
	if err := g.Exec("CREATE UNIQUE INDEX idx_cal_dav_links_workspace_id ON cal_dav_links(workspace_id)").Error; err != nil {
		t.Fatal(err)
	}
	if err := Migrate(g); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := g.Create(&models.CalDAVLink{WorkspaceID: "w1", CalendarURL: "https://x/" + string(rune('a'+i))}).Error; err != nil {
			t.Fatalf("link %d: %v", i, err)
		}
	}
}

// TestMigrateTaskViews: Board, Timeline and Charts became views of Tasks —
// a workspace that had any of them has Tasks, where the first of them was,
// once.
func TestMigrateTaskViews(t *testing.T) {
	g, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if sqlDB, err := g.DB(); err == nil {
		sqlDB.SetMaxOpenConns(1)
	}
	if err := g.AutoMigrate(models.AllModels()...); err != nil {
		t.Fatal(err)
	}
	g.Create(&models.Workspace{Base: models.Base{ID: "w1"}, Name: "Board only", Modules: `["home","board","notes","files"]`})
	g.Create(&models.Workspace{Base: models.Base{ID: "w2"}, Name: "All", Modules: `["home","board","tasks","timeline","charts","files"]`})
	g.Create(&models.Workspace{Base: models.Base{ID: "w3"}, Name: "None", Modules: `["home","notes"]`})
	if err := Migrate(g); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"w1": `["home","tasks","notes","files"]`, "w2": `["home","tasks","files"]`, "w3": `["home","notes"]`}
	for id, mods := range want {
		var w models.Workspace
		g.First(&w, "id = ?", id)
		if w.Modules != mods {
			t.Errorf("%s: %s, want %s", id, w.Modules, mods)
		}
	}
}
