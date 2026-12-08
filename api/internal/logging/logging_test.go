package logging

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
	"gorm.io/gorm"
)

func TestNewLevelsAndFormats(t *testing.T) {
	for _, tc := range []struct {
		mode, level, format string
		want                zapcore.Level
	}{
		{"release", "", "", zap.InfoLevel},
		{"debug", "", "", zap.DebugLevel},
		{"release", "warn", "", zap.WarnLevel},
		{"debug", "error", "json", zap.ErrorLevel},
		{"release", "debug", "text", zap.DebugLevel},
	} {
		l, err := New(tc.mode, tc.level, tc.format)
		if err != nil {
			t.Fatalf("%+v: %v", tc, err)
		}
		if got := l.Level(); got != tc.want {
			t.Errorf("%+v: level %v, want %v", tc, got, tc.want)
		}
	}
	if _, err := New("release", "loud", ""); err == nil {
		t.Error("an unknown level is refused")
	}
	if _, err := New("release", "", "xml"); err == nil {
		t.Error("an unknown format is refused")
	}
}

func TestGormThroughZap(t *testing.T) {
	core, seen := observer.New(zap.InfoLevel)
	undo := zap.ReplaceGlobals(zap.New(core))
	defer undo()
	g := Gorm(100 * time.Millisecond)
	sql := func() (string, int64) { return "SELECT 1", 1 }

	g.Trace(context.Background(), time.Now(), sql, nil)                          // fast: debug, not shown at info
	g.Trace(context.Background(), time.Now(), sql, gorm.ErrRecordNotFound)       // expected: never
	g.Trace(context.Background(), time.Now().Add(-time.Second), sql, nil)        // slow
	g.Trace(context.Background(), time.Now(), sql, errors.New("disk I/O error")) // failed

	got := seen.All()
	if len(got) != 2 {
		t.Fatalf("want the slow and the failed statement, got %d: %+v", len(got), got)
	}
	if got[0].Level != zap.WarnLevel || got[0].Message != "slow sql" {
		t.Errorf("slow: %+v", got[0])
	}
	if got[1].Level != zap.ErrorLevel || got[1].ContextMap()["sql"] != "SELECT 1" {
		t.Errorf("failed: %+v", got[1])
	}
}
