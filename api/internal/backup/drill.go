package backup

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	dbpkg "github.com/joaoteixeira10/orbit/api/internal/db"
	"github.com/joaoteixeira10/orbit/api/internal/keystore"

	"github.com/minio/minio-go/v7"
)

// Drill is the restore drill after every scheduled backup: the archive is
// read back from where it went (the directory or the bucket), opened with
// this install's key, and its database checked (SQLite's integrity check)
// and migrated to this version on the side, as a restore would. Nothing
// live is touched. A backup whose drill fails counts as failed.
func Drill(s Schedule, name string, sealer *keystore.Sealer) error {
	archive, err := readBack(s, name)
	if err != nil {
		return fmt.Errorf("reading it back: %w", err)
	}
	env, err := Open(archive)
	if err != nil {
		return err
	}
	if env.Mode != modeMaster {
		return fmt.Errorf("a scheduled archive in %q mode", env.Mode)
	}
	ct, err := base64.StdEncoding.DecodeString(env.Ciphertext)
	if err != nil {
		return errors.New("corrupt archive (ciphertext)")
	}
	raw, err := unseal(sealer, ct)
	if err != nil {
		return err
	}
	return checkDatabase(raw)
}

// checkDatabase opens an archive's database in a temporary file, checks
// it and migrates it.
func checkDatabase(raw []byte) error {
	dir, err := os.MkdirTemp("", "orbit-drill-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	path := filepath.Join(dir, "drill.db")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return err
	}
	side, err := dbpkg.OpenAt("sqlite", path)
	if err != nil {
		return err
	}
	defer func() {
		if s, e := side.DB(); e == nil {
			_ = s.Close()
		}
	}()
	var result string
	if err := side.Raw("PRAGMA integrity_check").Scan(&result).Error; err != nil {
		return fmt.Errorf("integrity check: %w", err)
	}
	if result != "ok" {
		return fmt.Errorf("integrity check: %s", result)
	}
	if err := dbpkg.Migrate(side); err != nil {
		return fmt.Errorf("migrating it to this version: %w", err)
	}
	return nil
}

// readBack fetches a scheduled archive from its destination.
func readBack(s Schedule, name string) ([]byte, error) {
	if s.Dest != "s3" {
		return os.ReadFile(filepath.Join(s.Dir, filepath.Base(name)))
	}
	cli, err := s3Client(s)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	obj, err := cli.GetObject(ctx, s.S3Bucket, s3Key(s, name), minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer func() { _ = obj.Close() }()
	return io.ReadAll(io.LimitReader(obj, 4<<30))
}
