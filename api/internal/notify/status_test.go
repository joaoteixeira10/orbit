package notify

import (
	"testing"

	"github.com/joaoteixeira10/orbit/api/internal/models"

	"github.com/glebarez/sqlite"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// TestStatuses: a channel's last result is kept — a failed test with its
// reason, a later success — and forgotten when its settings change.
func TestStatuses(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxOpenConns(1)
	}
	_ = db.AutoMigrate(models.AllModels()...)
	s := New(db, zap.NewNop())

	// Not set up: the test fails, and says why.
	if err := s.Test(ChNtfy, ""); err == nil {
		t.Fatal("a test of a channel that's off passed")
	}
	st := s.Statuses()[ChNtfy]
	if st.OK || st.Error == "" || st.At.IsZero() {
		t.Fatalf("after a failed test: %+v", st)
	}
	s.record(ChNtfy, nil)
	if st := s.Statuses()[ChNtfy]; !st.OK || st.Error != "" {
		t.Fatalf("after a success: %+v", st)
	}
	s.record(ChSlack, nil)
	s.ForgetStatus(ChNtfy)
	got := s.Statuses()
	if _, ok := got[ChNtfy]; ok || !got[ChSlack].OK {
		t.Fatalf("forgotten: %+v", got)
	}
	// The integration webhook can be tested too (off: it says so).
	if err := s.Test(ChWebhook, ""); err == nil || s.Statuses()[ChWebhook].OK {
		t.Fatal("a test of the webhook that's off passed")
	}
}
