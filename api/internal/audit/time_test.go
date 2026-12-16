package audit

import (
	"testing"
	"time"

	"github.com/joaoteixeira10/orbit/api/internal/models"
)

// Entries written before the time was cut to timeKept (hashed to the
// nanosecond), read back from a database that kept microseconds: they verify,
// cut or rounded, and an altered one is still found.
func TestVerifyTimesCut(t *testing.T) {
	for name, kept := range map[string]func(time.Time) time.Time{
		"cut":     func(at time.Time) time.Time { return at.Truncate(time.Microsecond) },
		"rounded": func(at time.Time) time.Time { return at.Round(time.Microsecond) },
	} {
		t.Run(name, func(t *testing.T) {
			r, db := newRec(t)
			prev := ""
			var ids []string
			for _, nano := range []int{123456789, 0, 999999999, 500, 120000001, 7000} {
				e := models.AuditLog{UserID: "1", Action: "old", IP: "127.0.0.1", Detail: `{"a":"ção"}`, PrevHash: prev}
				e.CreatedAt = time.Date(2026, 12, 1, 23, 59, 59, nano, time.UTC)
				e.Hash = chainHash(prev, &e)
				prev = e.Hash
				e.CreatedAt = kept(e.CreatedAt)
				if err := db.Create(&e).Error; err != nil {
					t.Fatal(err)
				}
				ids = append(ids, e.ID)
			}
			r.Record("1", "new", "x", "1", "127.0.0.1", nil)
			if res := r.Verify(); !res.OK || res.Checked != 7 {
				t.Fatalf("%+v, want ok/7", res)
			}
			// The time moved by a second, then the content changed.
			at := time.Date(2026, 12, 1, 23, 59, 58, 999999000, time.UTC)
			db.Model(&models.AuditLog{}).Where("id = ?", ids[4]).UpdateColumn("created_at", at)
			if res := r.Verify(); res.OK || res.BrokenAt != ids[4] {
				t.Errorf("time moved: %+v, want broken_at=%s", res, ids[4])
			}
			db.Model(&models.AuditLog{}).Where("id = ?", ids[2]).UpdateColumn("detail", "{}")
			if res := r.Verify(); res.OK || res.BrokenAt != ids[2] {
				t.Errorf("altered: %+v, want broken_at=%s", res, ids[2])
			}
		})
	}
}

// What's hashed is what every database keeps.
func TestRecordTimeKept(t *testing.T) {
	r, db := newRec(t)
	r.Record("1", "a", "x", "1", "", nil)
	var e models.AuditLog
	db.First(&e)
	if !e.CreatedAt.Equal(e.CreatedAt.Truncate(time.Millisecond)) {
		t.Errorf("recorded at %s: finer than MySQL keeps", e.CreatedAt)
	}
}
