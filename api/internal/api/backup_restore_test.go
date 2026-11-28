package api

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/joaoteixeira10/orbit/api/internal/models"

	"github.com/gin-gonic/gin"
)

// restoreVia posts an archive (and its passphrase) to /backup/restore.
func restoreVia(r *gin.Engine, archive []byte, pass, tok string) *httptest.ResponseRecorder {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("file", "orbit-backup.json")
	_, _ = fw.Write(archive)
	if pass != "" {
		_ = mw.WriteField("passphrase", pass)
	}
	_ = mw.Close()
	req := httptest.NewRequest("POST", "/api/v1/backup/restore", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+tok)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// TestBackupRestoreLive: an archive of this install, restored from the page
// (NTE's): what was made after it is gone, the audit log keeps it all with the
// restore in it, everyone signs in again; another install's archive is refused.
func TestBackupRestoreLive(t *testing.T) {
	r, db := newTestRouterDB(t, false)
	if db.Name() == "postgres" {
		t.Skip("backups here are of SQLite")
	}
	owner := loginTok(t, r, "admin", "adminpass")
	const pass = "correct horse battery"
	w := authdo(r, "POST", "/api/v1/backup/export", `{"passphrase":"`+pass+`"}`, owner)
	if w.Code != http.StatusOK {
		t.Fatalf("export: %d %s", w.Code, w.Body.String())
	}
	archive := w.Body.Bytes()

	// after the backup: a workspace and an account
	if w := authdo(r, "POST", "/api/v1/workspaces", `{"name":"After the backup","kind":"personal","starter":false,"modules":["home","pages"]}`, owner); w.Code != http.StatusCreated {
		t.Fatalf("workspace: %d %s", w.Code, w.Body.String())
	}
	createUserVia(t, r, owner, `{"username":"later","password":"laterpassword1","role_ids":[]}`)
	var auditBefore int64
	db.Model(&models.AuditLog{}).Count(&auditBefore)

	// not the owner; no passphrase; a wrong one
	bob := loginTok(t, r, "later", "laterpassword1")
	if w := restoreVia(r, archive, pass, bob); w.Code != http.StatusForbidden {
		t.Errorf("not the owner: %d", w.Code)
	}
	if w := restoreVia(r, archive, "", owner); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "passphrase") {
		t.Errorf("no passphrase: %d %s", w.Code, w.Body.String())
	}
	if w := restoreVia(r, archive, "not the passphrase", owner); w.Code != http.StatusBadRequest {
		t.Errorf("wrong passphrase: %d %s", w.Code, w.Body.String())
	}

	w = restoreVia(r, archive, pass, owner)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"mode":"passphrase"`) {
		t.Fatalf("restore: %d %s", w.Code, w.Body.String())
	}
	var n int64
	db.Model(&models.Workspace{}).Where("name = ?", "After the backup").Count(&n)
	if n != 0 {
		t.Error("the workspace made after the backup is still there")
	}
	db.Model(&models.User{}).Where("username = ?", "later").Count(&n)
	if n != 0 {
		t.Error("the account made after the backup is still there")
	}
	var auditAfter int64
	db.Model(&models.AuditLog{}).Count(&auditAfter)
	if auditAfter <= auditBefore {
		t.Errorf("audit log: %d entries after, %d before — it should keep them and add the restore", auditAfter, auditBefore)
	}
	db.Model(&models.AuditLog{}).Where("action = ?", "backup.restore").Count(&n)
	if n != 1 {
		t.Errorf("backup.restore entries: %d", n)
	}
	// everyone signs in again: the old token no longer works
	if w := authdo(r, "GET", "/api/v1/auth/me", "", owner); w.Code != http.StatusUnauthorized {
		t.Errorf("the token from before the restore: %d", w.Code)
	}
	owner = loginTok(t, r, "admin", "adminpass")

	// another install's archive (another master key's salt): refused, nothing changed
	db.Model(&models.Setting{}).Where("key = ?", "kek_salt").Update("value", "c29tZS1vdGhlci1zYWx0")
	w = restoreVia(r, archive, pass, owner)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "another Orbit install") {
		t.Errorf("another install: %d %s", w.Code, w.Body.String())
	}
}
