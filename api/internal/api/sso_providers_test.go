package api

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/joaoteixeira10/orbit/api/internal/auth"
	"github.com/joaoteixeira10/orbit/api/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

// fakeIdP is an OpenID Connect provider for tests: discovery, keys, an
// authorize step that answers with the code, and a token endpoint that signs
// an ID token with the claims set for the next sign-in.
type fakeIdP struct {
	srv    *httptest.Server
	key    *rsa.PrivateKey
	mu     sync.Mutex
	nonces map[string]string // code → nonce
	claims map[string]any    // the next sign-in's
	// otherBrowser: the callback comes to a browser without the cookie the
	// sign-in started with (login CSRF).
	otherBrowser bool
}

func newFakeIdP(t *testing.T) *fakeIdP {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeIdP{key: key, nonces: map[string]string{}}
	mux := http.NewServeMux()
	f.srv = httptest.NewServer(mux)
	iss := f.srv.URL
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer": iss, "authorization_endpoint": iss + "/authorize", "token_endpoint": iss + "/token",
			"jwks_uri": iss + "/jwks", "id_token_signing_alg_values_supported": []string{"RS256"},
			"response_types_supported": []string{"code"}, "subject_types_supported": []string{"public"},
		})
	})
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, _ *http.Request) {
		b64 := base64.RawURLEncoding.EncodeToString
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []any{map[string]any{
			"kty": "RSA", "kid": "k1", "alg": "RS256", "use": "sig",
			"n": b64(key.N.Bytes()), "e": b64(big.NewInt(int64(key.E)).Bytes()),
		}}})
	})
	mux.HandleFunc("/authorize", func(w http.ResponseWriter, r *http.Request) {
		code := "code-" + r.URL.Query().Get("state")[:8]
		f.mu.Lock()
		f.nonces[code] = r.URL.Query().Get("nonce")
		f.mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]string{"code": code, "state": r.URL.Query().Get("state")})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		f.mu.Lock()
		nonce := f.nonces[r.Form.Get("code")]
		claims := jwt.MapClaims{"iss": iss, "aud": r.Form.Get("client_id"), "iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(), "nonce": nonce}
		for k, v := range f.claims {
			claims[k] = v
		}
		f.mu.Unlock()
		if claims["aud"] == "" {
			user, _, _ := r.BasicAuth()
			claims["aud"] = user
		}
		tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
		tok.Header["kid"] = "k1"
		signed, err := tok.SignedString(key)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "at", "token_type": "Bearer", "id_token": signed, "expires_in": 3600})
	})
	t.Cleanup(f.srv.Close)
	return f
}

// signIn goes through the whole SSO flow with a provider: Orbit's login
// redirect, the IdP, the callback, the code exchange. It returns the access
// token, or the sso_error the login page would get.
func (f *fakeIdP) signIn(t *testing.T, r *gin.Engine, provider string, claims map[string]any) (string, string) {
	t.Helper()
	f.mu.Lock()
	f.claims = claims
	f.mu.Unlock()
	w := do(r, "GET", "/api/v1/auth/oidc/login?provider="+provider, "")
	if w.Code != http.StatusFound {
		t.Fatalf("login: %d %s", w.Code, w.Body.String())
	}
	var bind *http.Cookie
	for _, ck := range w.Result().Cookies() {
		if ck.Name == ssoBindCookie {
			bind = ck
		}
	}
	if bind == nil || !bind.HttpOnly || bind.SameSite != http.SameSiteLaxMode || bind.Path != ssoBindPath {
		t.Fatalf("the browser's binding cookie: %+v", bind)
	}
	resp, err := http.Get(w.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	var got struct{ Code, State string }
	_ = json.NewDecoder(resp.Body).Decode(&got)
	_ = resp.Body.Close()
	cb := "/api/v1/auth/oidc/callback?state=" + url.QueryEscape(got.State) + "&code=" + url.QueryEscape(got.Code)
	if f.otherBrowser {
		w = do(r, "GET", cb, "")
	} else {
		w = doCookie(r, "GET", cb, &http.Cookie{Name: bind.Name, Value: bind.Value})
	}
	loc, _ := url.Parse(w.Header().Get("Location"))
	if e := loc.Query().Get("sso_error"); e != "" {
		return "", e
	}
	w = do(r, "POST", "/api/v1/auth/oidc/exchange", `{"code":"`+loc.Query().Get("sso")+`"}`)
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &tok)
	if tok.AccessToken == "" {
		t.Fatalf("exchange: %d %s", w.Code, w.Body.String())
	}
	return tok.AccessToken, ""
}

// doCookie serves one GET with a cookie.
func doCookie(r *gin.Engine, method, path string, ck *http.Cookie) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(method, path, nil)
	req.AddCookie(ck)
	r.ServeHTTP(w, req)
	return w
}

func setProviders(t *testing.T, db *gorm.DB, list []auth.OIDCSettings) {
	t.Helper()
	b, _ := json.Marshal(list)
	if err := db.Save(&models.Setting{Key: "oidc_providers", Value: string(b)}).Error; err != nil {
		t.Fatal(err)
	}
}

// TestSSOProviders: two providers side by side, each with its button; a
// domain limit; the provider's groups kept as Orbit groups — joined, left,
// and with them their workspaces.
func TestSSOProviders(t *testing.T) {
	old := auth.OIDCClient
	auth.OIDCClient = func() *http.Client { return &http.Client{Timeout: 10 * time.Second} }
	defer func() { auth.OIDCClient = old }()

	r, db, owner, alice, _ := plannerSetupDB(t)
	corp, school := newFakeIdP(t), newFakeIdP(t)
	setProviders(t, db, []auth.OIDCSettings{
		{ID: "corp", Name: "Corp", Kind: "oidc", Enabled: true, Issuer: corp.srv.URL, ClientID: "orbit", RedirectURL: "http://orbit.test/api/v1/auth/oidc/callback", GroupClaim: "groups"},
		{ID: "school", Name: "School", Kind: "oidc", Enabled: true, Issuer: school.srv.URL, ClientID: "orbit", RedirectURL: "http://orbit.test/api/v1/auth/oidc/callback", Domains: []string{"school.edu"}},
		{ID: "off", Name: "Off", Kind: "oidc", Enabled: false, Issuer: "https://nowhere.test", ClientID: "x"},
	})

	// The login page shows a button per usable provider.
	var b struct {
		Providers []struct{ ID, Name string } `json:"sso_providers"`
	}
	decode(t, do(r, "GET", "/api/v1/branding", ""), &b)
	if len(b.Providers) != 2 || b.Providers[0].ID != "corp" || b.Providers[1].Name != "School" {
		t.Fatalf("buttons: %+v", b.Providers)
	}

	// Corp: signs in, put in its groups (made here, marked as the provider's).
	tok, fail := corp.signIn(t, r, "corp", map[string]any{"sub": "u-1", "email": "dana@corp.test", "email_verified": true, "name": "Dana", "preferred_username": "dana", "groups": []string{"Engineering", "Design"}})
	if fail != "" {
		t.Fatalf("corp sign-in: %s", fail)
	}
	var groups []struct {
		ID, Name, Source string
		Members          int
	}
	decode(t, authdo(r, "GET", "/api/v1/groups", "", owner), &groups)
	var eng string
	for _, g := range groups {
		if g.Name == "Engineering" && g.Source == "oidc" && g.Members == 1 {
			eng = g.ID
		}
	}
	if eng == "" || len(groups) != 2 {
		t.Fatalf("groups: %+v", groups)
	}
	expect(t, authdo(r, "POST", "/api/v1/groups/"+eng+"/members", `{"user":"alice"}`, owner), http.StatusConflict, "kept by the IdP")

	// Engineering in a workspace: Dana is in it — until the IdP says she isn't.
	ws := createWS(t, r, alice, `{"name":"Builds","kind":"work","starter":false,"modules":["home","pages"]}`)
	expect(t, authdo(r, "POST", "/api/v1/workspaces/"+ws.ID+"/groups", `{"group_id":"`+eng+`","role":"editor"}`, alice), http.StatusOK, "engineering in")
	expect(t, authdo(r, "GET", "/api/v1/workspaces/"+ws.ID, "", tok), http.StatusOK, "dana in")
	tok, _ = corp.signIn(t, r, "corp", map[string]any{"sub": "u-1", "email": "dana@corp.test", "email_verified": true, "name": "Dana", "groups": []string{"Design"}})
	expect(t, authdo(r, "GET", "/api/v1/workspaces/"+ws.ID, "", tok), http.StatusNotFound, "dana out with the group")

	// School: only verified school.edu accounts; a different account from
	// Corp's same subject (subjects are per provider).
	if _, fail := school.signIn(t, r, "school", map[string]any{"sub": "u-1", "email": "dana@gmail.test", "email_verified": true}); fail != "domain" {
		t.Fatalf("other domain: %q", fail)
	}
	if _, fail := school.signIn(t, r, "school", map[string]any{"sub": "u-1", "email": "dana@school.edu", "email_verified": false}); fail != "domain" {
		t.Fatalf("unverified: %q", fail)
	}
	st, fail := school.signIn(t, r, "school", map[string]any{"sub": "u-1", "email": "dana@school.edu", "email_verified": true, "preferred_username": "dana"})
	if fail != "" {
		t.Fatalf("school sign-in: %s", fail)
	}
	if meID(t, r, st) == meID(t, r, tok) {
		t.Fatal("the same account through two providers' same subject")
	}

	// A provider that's off can't be used.
	if w := do(r, "GET", "/api/v1/auth/oidc/login?provider=off", ""); !strings.Contains(w.Header().Get("Location"), "sso_error=disabled") {
		t.Fatalf("off provider: %s", w.Header().Get("Location"))
	}

	// The owner's list says how each did last: Corp signed people in; School
	// too, after refusing an address outside its domains; Off never tried.
	var list []struct {
		ID   string `json:"id"`
		Last *struct {
			OKAt   *time.Time `json:"ok_at"`
			FailAt *time.Time `json:"fail_at"`
			Error  string     `json:"error"`
		} `json:"last"`
	}
	decode(t, authdo(r, "GET", "/api/v1/auth/oidc/providers", "", owner), &list)
	last := map[string]int{}
	for i, p := range list {
		last[p.ID] = i
	}
	if c := list[last["corp"]].Last; c == nil || c.OKAt == nil || c.FailAt != nil {
		t.Fatalf("corp: %+v", c)
	}
	if s := list[last["school"]].Last; s == nil || s.OKAt == nil || s.FailAt == nil || !strings.Contains(s.Error, "domains") {
		t.Fatalf("school: %+v", s)
	}
	if list[last["off"]].Last != nil {
		t.Fatal("off: a result without a sign-in")
	}
	// Removed: its results go with it.
	expect(t, authdo(r, "DELETE", "/api/v1/auth/oidc/providers/school", "", owner), http.StatusNoContent, "remove school")
	if _, ok := (func() map[string]ssoLast {
		m := map[string]ssoLast{}
		var row models.Setting
		db.First(&row, "key = ?", settingSSOStatus)
		_ = json.Unmarshal([]byte(row.Value), &m)
		return m
	})()["school"]; ok {
		t.Fatal("school's results kept after it went")
	}
}

// TestSSOSecretStaysWithItsIssuer: a saved client secret isn't kept for
// another issuer; a trailing slash is the same one.
// TestSSOStateBoundToBrowser: a sign-in that comes back to a browser that
// didn't start it (login CSRF) is refused.
func TestSSOStateBoundToBrowser(t *testing.T) {
	old := auth.OIDCClient
	auth.OIDCClient = func() *http.Client { return &http.Client{Timeout: 10 * time.Second} }
	defer func() { auth.OIDCClient = old }()
	r, db, _, _, _ := plannerSetupDB(t)
	idp := newFakeIdP(t)
	setProviders(t, db, []auth.OIDCSettings{{ID: "default", Name: "Corp", Kind: "oidc", Enabled: true, Issuer: idp.srv.URL, ClientID: "orbit", RedirectURL: "http://orbit.test/api/v1/auth/oidc/callback"}})
	claims := map[string]any{"sub": "u-9", "email": "zoe@corp.test", "email_verified": true, "preferred_username": "zoe"}
	idp.otherBrowser = true
	if _, fail := idp.signIn(t, r, "default", claims); fail != "browser" {
		t.Fatalf("another browser's callback: %q", fail)
	}
	idp.otherBrowser = false
	if _, fail := idp.signIn(t, r, "default", claims); fail != "" {
		t.Fatalf("the same browser: %q", fail)
	}
}

func TestSSOSecretStaysWithItsIssuer(t *testing.T) {
	r, db, owner, _, _ := plannerSetupDB(t)
	_ = db
	put := func(issuer, secret string) *httptest.ResponseRecorder {
		return authdo(r, "PUT", "/api/v1/auth/oidc/providers/corp", `{"name":"Corp","kind":"oidc","enabled":false,"issuer":"`+issuer+`","client_id":"orbit","client_secret":"`+secret+`"}`, owner)
	}
	var p struct {
		HasSecret bool `json:"has_secret"`
	}
	has := func(w *httptest.ResponseRecorder, want bool, what string) {
		t.Helper()
		expect(t, w, http.StatusOK, what)
		p.HasSecret = false
		decode(t, w, &p)
		if p.HasSecret != want {
			t.Errorf("%s: has_secret %v", what, p.HasSecret)
		}
	}
	has(put("https://idp.test/realms/a", "s3cret"), true, "new")
	has(put("https://idp.test/realms/a/", oidcSecretPlaceholder), true, "the same issuer, with a slash")
	expect(t, put("https://evil.test", oidcSecretPlaceholder), http.StatusBadRequest, "another issuer, the secret kept")
	has(put("https://idp.test/realms/a", ""), true, "left empty: kept")
	has(put("https://idp.test/realms/b", ""), false, "another issuer, left empty: none")
	has(put("https://idp.test/realms/c", "other"), true, "another issuer, its own")
}
