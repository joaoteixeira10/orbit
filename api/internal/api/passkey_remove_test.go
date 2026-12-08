package api

import (
	"net/http"
	"testing"

	"github.com/joaoteixeira10/orbit/api/internal/models"
)

// Removing a passkey needs the password or an authenticator code (as NTE);
// a wrong password is refused and counts toward the lockout.
func TestPasskeyRemoveNeedsProof(t *testing.T) {
	r, db := newTestRouterDB(t, false)
	tok := loginTok(t, r, "admin", "adminpass")
	var admin models.User
	if err := db.First(&admin, "username = ?", "admin").Error; err != nil {
		t.Fatal(err)
	}
	cred := models.WebAuthnCredential{UserID: admin.ID, Name: "Laptop", CredentialID: []byte("cred-1"), PublicKey: []byte("k")}
	if err := db.Create(&cred).Error; err != nil {
		t.Fatal(err)
	}
	path := "/api/v1/me/webauthn/" + cred.ID

	expect(t, authdo(r, "DELETE", path, `{}`, tok), http.StatusBadRequest, "no proof")
	expect(t, authdo(r, "DELETE", path, `{"password":"wrong"}`, tok), http.StatusBadRequest, "wrong password")
	expect(t, authdo(r, "DELETE", path, `{"code":"123456"}`, tok), http.StatusBadRequest, "a code without two-factor")
	var u models.User
	db.First(&u, "id = ?", admin.ID)
	if u.FailedLoginCount != 2 {
		t.Fatalf("the wrong password and code should count toward the lockout, got %d", u.FailedLoginCount)
	}
	expect(t, authdo(r, "DELETE", path, `{"password":"adminpass"}`, tok), http.StatusNoContent, "the password")
	expect(t, authdo(r, "DELETE", path, `{"password":"adminpass"}`, tok), http.StatusNotFound, "gone")
}
