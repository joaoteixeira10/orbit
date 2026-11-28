package backup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	dbpkg "github.com/joaoteixeira10/orbit/api/internal/db"
	"github.com/joaoteixeira10/orbit/api/internal/models"
	"github.com/joaoteixeira10/orbit/api/internal/search"

	"gorm.io/gorm"
)

// MaxArchive is the largest archive a restore from the page reads.
const MaxArchive = 1 << 30

// ErrOtherInstall: the archive's secrets were sealed by another Orbit (its
// master key's salt differs), which a running server can't take on — its key
// is already in use. restore-backup, with Orbit stopped, can.
var ErrOtherInstall = errors.New("this archive comes from another Orbit install: restore it with restore-backup, with Orbit stopped")

// mu: one backup or restore at a time — a restore swaps every table, and a
// backup taken in the middle of one would be half old, half new.
var mu sync.Mutex

// Restored says what a restore from the page did.
type Restored struct {
	CreatedAt  string `json:"created_at"`  // when the archive was made
	AppVersion string `json:"app_version"` // by which version
	Mode       string `json:"mode"`        // master_key or passphrase
}

// RestoreLive replaces the running server's data with an archive's (as
// NTE's Owner → Backups): the archive's database is opened on the side and
// migrated to this version, then its tables are copied over the live ones in
// one transaction, and the search index is built again. The audit log stays
// as it is: it is this install's history, and the restore one more entry in
// it. Only an archive of this install (the same master key's salt): its
// sealed secrets then open with the key the server holds.
func RestoreLive(gdb *gorm.DB, archive []byte, passphrase, masterKey string) (Restored, error) {
	if !Supported(gdb) {
		return Restored{}, ErrNotSQLite
	}
	mu.Lock()
	defer mu.Unlock()
	raw, env, err := Decrypt(archive, passphrase, masterKey)
	r := Restored{CreatedAt: env.CreatedAt, AppVersion: env.AppVersion, Mode: env.Mode}
	if err != nil {
		return r, err
	}
	dir, err := os.MkdirTemp("", "orbit-restore-")
	if err != nil {
		return r, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	path := filepath.Join(dir, "restore.db")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return r, err
	}
	side, err := dbpkg.OpenAt("sqlite", path)
	if err != nil {
		return r, fmt.Errorf("the archive's database: %w", err)
	}
	err = sameInstall(side, gdb)
	if err == nil {
		err = dbpkg.Migrate(side)
	}
	if s, e := side.DB(); e == nil {
		_ = s.Close()
	}
	if err != nil {
		return r, err
	}
	if err := swap(gdb, path); err != nil {
		return r, err
	}
	// Migrating the side database set the search up on it: set it up on the
	// live one again (the triggers, the "ready" flag), then fill it again.
	if search.Setup(gdb) {
		if err := search.Rebuild(gdb); err != nil {
			return r, fmt.Errorf("the search index: %w", err)
		}
	}
	return r, nil
}

// sameInstall refuses an archive whose secrets were sealed under another
// salt than the live one's.
func sameInstall(side, live *gorm.DB) error {
	salt := func(g *gorm.DB) string {
		var s models.Setting
		if g.Where("key = ?", settingKEKSalt).Limit(1).Find(&s).Error != nil {
			return ""
		}
		return s.Value
	}
	if theirs := salt(side); theirs != "" && theirs != salt(live) {
		return ErrOtherInstall
	}
	return nil
}

func quoteIdent(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }

// kept are the live tables a restore leaves alone: the audit log (this
// install's history; a restore is one more entry in it, never a way to
// rewrite what happened since the backup) and the search index, built again
// from the restored tables after (its FTS5 tables can't be copied row by row).
func kept(table string) bool {
	return table == "audit_logs" || strings.HasPrefix(table, "search_")
}

// swap copies every table of the database at path over the live one's, in
// one transaction on one connection (ATTACH is per connection). Columns are
// matched by name; a table the archive lacks ends up empty.
func swap(gdb *gorm.DB, path string) (err error) {
	sqlDB, err := gdb.DB()
	if err != nil {
		return err
	}
	ctx := context.Background()
	conn, err := sqlDB.Conn(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.ExecContext(ctx, "PRAGMA foreign_keys=OFF"); err != nil {
		return err
	}
	defer func() { _, _ = conn.ExecContext(ctx, "PRAGMA foreign_keys=ON") }()
	if _, err := conn.ExecContext(ctx, "ATTACH DATABASE ? AS restored", path); err != nil {
		return fmt.Errorf("open the archive's database: %w", err)
	}
	defer func() { _, _ = conn.ExecContext(ctx, "DETACH DATABASE restored") }()

	list := func(q string, args ...any) ([]string, error) {
		rows, err := conn.QueryContext(ctx, q, args...)
		if err != nil {
			return nil, err
		}
		defer func() { _ = rows.Close() }()
		var out []string
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				return nil, err
			}
			out = append(out, s)
		}
		return out, rows.Err()
	}
	const tablesQ = "SELECT name FROM %s.sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%%'"
	mainTables, err := list(fmt.Sprintf(tablesQ, "main"))
	if err != nil {
		return err
	}
	theirs, err := list(fmt.Sprintf(tablesQ, "restored"))
	if err != nil {
		return err
	}
	has := map[string]bool{}
	for _, t := range theirs {
		has[t] = true
	}
	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_, _ = conn.ExecContext(ctx, "ROLLBACK")
		}
	}()
	for _, t := range mainTables {
		if kept(t) {
			continue
		}
		q := quoteIdent(t)
		if _, err := conn.ExecContext(ctx, "DELETE FROM main."+q); err != nil { //nolint:gosec // a table name from sqlite_master, quoted
			return fmt.Errorf("%s: %w", t, err)
		}
		if !has[t] {
			continue
		}
		ours, err := list("SELECT name FROM pragma_table_info(?, 'main')", t)
		if err != nil {
			return err
		}
		their, err := list("SELECT name FROM pragma_table_info(?, 'restored')", t)
		if err != nil {
			return err
		}
		inTheirs := map[string]bool{}
		for _, c := range their {
			inTheirs[c] = true
		}
		var cols []string
		for _, c := range ours {
			if inTheirs[c] {
				cols = append(cols, quoteIdent(c))
			}
		}
		if len(cols) == 0 {
			continue
		}
		cl := strings.Join(cols, ", ")
		if _, err := conn.ExecContext(ctx, "INSERT INTO main."+q+" ("+cl+") SELECT "+cl+" FROM restored."+q); err != nil { //nolint:gosec // names from sqlite_master and pragma_table_info, quoted
			return fmt.Errorf("%s: %w", t, err)
		}
	}
	_, err = conn.ExecContext(ctx, "COMMIT")
	return err
}
