package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/joaoteixeira10/orbit/api/internal/auth"
	"github.com/joaoteixeira10/orbit/api/internal/config"
	"github.com/joaoteixeira10/orbit/api/internal/models"
	"github.com/joaoteixeira10/orbit/api/internal/rbac"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// TestConnectedApps: an app connected by its card address and token — its
// card fetched by the server and cleaned, an item ticked through it — and
// its incoming address taking notifications into the bell only with the
// secret; a private address not in APP_SERVERS refused; someone else's app
// out of reach.
func TestConnectedApps(t *testing.T) {
	var mu sync.Mutex
	done := false
	app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer app-token" {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if r.Method == http.MethodPost {
			var in struct {
				Item string `json:"item"`
				Done bool   `json:"done"`
			}
			_ = json.NewDecoder(r.Body).Decode(&in)
			if in.Item == "boss" {
				done = in.Done
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"title": "Checklists", "subtitle": "Resets in 4 h", "link": "javascript:alert(1)",
			"sections": []any{map[string]any{"title": "Daily", "progress": map[string]any{"done": 3, "total": 8},
				"items": []any{map[string]any{"id": "boss", "text": "Weekly boss", "done": done, "toggle": true, "link": "https://app.example.org/boss"}}}},
		})
	}))
	defer app.Close()

	gin.SetMode(gin.TestMode)
	db := openTestDB(t)
	if err := db.AutoMigrate(models.AllModels()...); err != nil {
		t.Fatal(err)
	}
	_ = rbac.SeedBuiltins(db)
	_ = auth.Bootstrap(db, zap.NewNop(), "admin", "adminpass")
	db.Model(&models.User{}).Where("username = ?", "admin").Update("must_change_password", false)
	cfg := &config.Config{GinMode: "test", AuthRateBurst: 100, AuthRatePerMinute: 6000, AppServers: []string{app.URL}}
	r := routerOn(t, db, cfg, nil)
	owner := loginTok(t, r, "admin", "adminpass")

	if w := authdo(r, "POST", "/api/v1/me/apps", `{"name":"Elsewhere","card_url":"http://127.0.0.1:9/card"}`, owner); w.Code != http.StatusBadRequest {
		t.Errorf("a private address not in APP_SERVERS: %d %s", w.Code, w.Body.String())
	}
	var a struct {
		ID          string `json:"id"`
		HasToken    bool   `json:"has_token"`
		IncomingURL string `json:"incoming_url"`
	}
	w := authdo(r, "POST", "/api/v1/me/apps", `{"name":"Game","card_url":"`+app.URL+`/card","token":"app-token","incoming":true}`, owner)
	if w.Code != http.StatusCreated {
		t.Fatalf("connect: %d %s", w.Code, w.Body.String())
	}
	decode(t, w, &a)
	if !a.HasToken || !strings.Contains(a.IncomingURL, "/api/v1/apps/incoming/"+a.ID+"#") {
		t.Fatalf("connected: %+v", a)
	}
	if strings.Contains(w.Body.String(), "app-token") {
		t.Error("the token came back")
	}

	var card struct {
		Title    string `json:"title"`
		Link     string `json:"link"`
		Sections []struct {
			Items []struct {
				ID   string `json:"id"`
				Done bool   `json:"done"`
			} `json:"items"`
		} `json:"sections"`
	}
	w = authdo(r, "GET", "/api/v1/me/apps/"+a.ID+"/card", "", owner)
	if w.Code != 200 {
		t.Fatalf("card: %d %s", w.Code, w.Body.String())
	}
	decode(t, w, &card)
	if card.Title != "Checklists" || card.Link != "" || card.Sections[0].Items[0].Done {
		t.Fatalf("card: %+v (a javascript: link must go)", card)
	}
	decode(t, authdo(r, "POST", "/api/v1/me/apps/"+a.ID+"/card", `{"item":"boss","done":true}`, owner), &card)
	if !card.Sections[0].Items[0].Done {
		t.Fatalf("ticked: %+v", card)
	}

	// incoming: only with the secret
	secret := a.IncomingURL[strings.Index(a.IncomingURL, "#")+1:]
	send := func(sec string) int {
		req := httptest.NewRequest("POST", "/api/v1/apps/incoming/"+a.ID, strings.NewReader(`{"title":"Daily reset in 1 hour","body":"3 left","link":"https://app.example.org"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+sec)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec.Code
	}
	if code := send("not-it"); code != http.StatusUnauthorized {
		t.Errorf("a wrong secret: %d", code)
	}
	if code := send(secret); code != http.StatusAccepted {
		t.Fatalf("incoming: %d", code)
	}
	var n models.Notification
	if db.Where("verb = ? AND kind = ?", "app_notice", "app").First(&n).Error != nil || !strings.Contains(n.Params, "Daily reset") {
		t.Errorf("the notification: %+v", n)
	}

	// someone else's app is out of reach
	createUserVia(t, r, owner, `{"username":"bob","password":"bobpassword1","role_ids":[]}`)
	bob := loginTok(t, r, "bob", "bobpassword1")
	if w := authdo(r, "GET", "/api/v1/me/apps/"+a.ID+"/card", "", bob); w.Code != http.StatusNotFound {
		t.Errorf("another person's app: %d", w.Code)
	}
}
