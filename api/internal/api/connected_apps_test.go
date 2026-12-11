package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/joaoteixeira10/orbit/api/internal/auth"
	"github.com/joaoteixeira10/orbit/api/internal/config"
	"github.com/joaoteixeira10/orbit/api/internal/feature"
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
	_ = feature.Set(db, feature.ConnectedApps, true) // off by default since 0.16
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

	// The token stays with its server: another path is fine, another server
	// needs it again (or cleared), and emptying the address drops it.
	put := func(body string) *httptest.ResponseRecorder {
		return authdo(r, "PUT", "/api/v1/me/apps/"+a.ID, body, owner)
	}
	expect(t, put(`{"card_url":"`+app.URL+`/other"}`), http.StatusOK, "another path")
	expect(t, put(`{"card_url":"https://1.1.1.1/card"}`), http.StatusBadRequest, "another server, the token kept")
	expect(t, put(`{"card_url":"https://1.1.1.1/card","token":" "}`), http.StatusBadRequest, "another server, a blank token")
	decode(t, put(`{"card_url":""}`), &a)
	if a.HasToken {
		t.Error("the token outlived its address")
	}
	incoming := a.IncomingURL
	decode(t, put(`{"card_url":"`+app.URL+`/card","token":"app-token"}`), &a)
	if !a.HasToken {
		t.Error("the token given again wasn't kept")
	}
	a.IncomingURL = incoming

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

	// "my card changed": the person's open pages are told which app, and
	// nothing goes in the bell (PORTING 47)
	var me models.User
	db.First(&me, "username = ?", "admin")
	live, stop := testHub.Subscribe(me.ID)
	defer stop()
	post := func(body string) int {
		req := httptest.NewRequest("POST", "/api/v1/apps/incoming/"+a.ID, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+secret)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec.Code
	}
	var before int64
	db.Model(&models.Notification{}).Count(&before)
	if code := post(`{"refresh":true}`); code != http.StatusAccepted {
		t.Fatalf("refresh: %d", code)
	}
	select {
	case msg := <-live:
		if msg != `{"app":"`+a.ID+`","type":"app-card"}` {
			t.Errorf("told: %s", msg)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("open pages weren't told the card changed")
	}
	var after int64
	db.Model(&models.Notification{}).Count(&after)
	if after != before {
		t.Errorf("a refresh went in the bell: %d → %d", before, after)
	}
	if code := post(`{"body":"no title"}`); code != http.StatusBadRequest {
		t.Errorf("neither a title nor a refresh: %d", code)
	}

	// someone else's app is out of reach
	createUserVia(t, r, owner, `{"username":"bob","password":"bobpassword1","role_ids":[]}`)
	bob := loginTok(t, r, "bob", "bobpassword1")
	if w := authdo(r, "GET", "/api/v1/me/apps/"+a.ID+"/card", "", bob); w.Code != http.StatusNotFound {
		t.Errorf("another person's app: %d", w.Code)
	}
}

// TestCleanCardLimits: a card keeps 20 sections of 50 items, each section's id.
func TestCleanCardLimits(t *testing.T) {
	var in appCard
	for i := 0; i < 25; i++ {
		s := appSection{ID: "list-" + string(rune('a'+i)), Title: "List"}
		for j := 0; j < 60; j++ {
			s.Items = append(s.Items, appCardItem{ID: "x", Text: "x"})
		}
		in.Sections = append(in.Sections, s)
	}
	out := cleanCard(in)
	if len(out.Sections) != 20 || len(out.Sections[0].Items) != 50 || out.Sections[3].ID != "list-d" {
		t.Fatalf("kept %d sections, %d items, id %q", len(out.Sections), len(out.Sections[0].Items), out.Sections[3].ID)
	}
}
