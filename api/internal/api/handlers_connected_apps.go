package api

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/joaoteixeira10/orbit/api/internal/auth"
	"github.com/joaoteixeira10/orbit/api/internal/feature"
	"github.com/joaoteixeira10/orbit/api/internal/inbox"
	"github.com/joaoteixeira10/orbit/api/internal/models"
	"github.com/joaoteixeira10/orbit/api/internal/safedial"

	"github.com/gin-gonic/gin"
)

// Connected apps (Settings → Connected apps): other apps a person links to
// Orbit through two small formats (docs/INTEGRATIONS.md) — nothing about any
// one app here:
//   - a card: the server GETs the app's card address with the app's token and
//     shows what comes back on the person's Home (cleaned: text only, links
//     http(s), sizes bounded); ticking an item POSTs {"item", "done"} there
//     and shows the card the app answers;
//   - incoming notifications: the app POSTs {"title", "body", "link"} to an
//     address of its own (a secret in the Authorization header) and it lands
//     in the person's bell, devices and channels as "From your apps".
// An app's server must be public and use https, unless the operator names it
// in APP_SERVERS (your own app on the LAN).

const (
	appCardMax     = 512 << 10 // the largest card answer read
	appSections    = 20        // sections kept from a card
	appItems       = 50        // items kept in each
	appFetchTime   = 8 * time.Second
	appIncomingCap = 60  // notifications an app may send an hour
	appRefreshCap  = 360 // "my card changed" an app may send an hour
)

func (h *Handlers) appsOn(c *gin.Context) bool {
	if !feature.Enabled(h.db, feature.ConnectedApps) {
		c.JSON(http.StatusNotFound, gin.H{"error": "connected apps are turned off on this instance"})
		return false
	}
	return true
}

type connAppResponse struct {
	models.ConnectedApp
	HasToken bool `json:"has_token"`
	Incoming bool `json:"incoming"` // an incoming address is set
	// IncomingURL is shown once: when the address is made (or made again).
	IncomingURL string `json:"incoming_url,omitempty"`
}

func toConnAppResponse(a models.ConnectedApp) connAppResponse {
	return connAppResponse{ConnectedApp: a, HasToken: len(a.TokenSealed) > 0, Incoming: a.IncomingHash != ""}
}

// appServer tells whether an address is on a server named in APP_SERVERS.
func (h *Handlers) appServer(raw string) bool {
	o := origin(raw)
	for _, s := range h.cfg.AppServers {
		if o != "" && origin(s) == o {
			return true
		}
	}
	return false
}

// checkAppURL tells why a card address can't be used ("" when it can).
func (h *Handlers) checkAppURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return "give the app's card address (https://…)"
	}
	if h.appServer(raw) {
		return ""
	}
	if msg := publicAddress(raw); msg != "" {
		return strings.Replace(msg, "AI_SERVERS", "APP_SERVERS", 1)
	}
	return ""
}

// appClient is the HTTP client for an app's server: any for one named in
// APP_SERVERS, else one that refuses private and local addresses.
func (h *Handlers) appClient(raw string) *http.Client {
	if h.appServer(raw) {
		return &http.Client{Timeout: appFetchTime, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	return safedial.PublicClient(appFetchTime)
}

func (h *Handlers) myConnectedApp(c *gin.Context) (models.ConnectedApp, bool) {
	var a models.ConnectedApp
	if err := h.db.First(&a, "id = ? AND user_id = ?", c.Param("id"), auth.UserID(c)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "app not found"})
		return a, false
	}
	return a, true
}

// listConnectedApps lists the caller's connected apps.
//
//	@Summary	My connected apps
//	@Tags		apps
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{array}	connAppResponse
//	@Router		/me/apps [get]
func (h *Handlers) listConnectedApps(c *gin.Context) {
	if !h.appsOn(c) {
		return
	}
	var list []models.ConnectedApp
	h.db.Where("user_id = ?", auth.UserID(c)).Order("created_at").Find(&list)
	out := make([]connAppResponse, len(list))
	for i, a := range list {
		out[i] = toConnAppResponse(a)
	}
	c.JSON(http.StatusOK, out)
}

type connAppRequest struct {
	Name       *string `json:"name" binding:"omitempty,max=60"`
	CardURL    *string `json:"card_url" binding:"omitempty,max=500"`
	Token      *string `json:"token" binding:"omitempty,max=2000"` // "" keeps the one there (for the same server); send clear_token to remove it
	ClearToken bool    `json:"clear_token"`
	ShowOnHome *bool   `json:"show_on_home"`
	Incoming   *bool   `json:"incoming"` // create: make an incoming address too
}

func (h *Handlers) applyConnectedApp(req connAppRequest, a *models.ConnectedApp) string {
	if req.Name != nil {
		a.Name = strings.TrimSpace(*req.Name)
	}
	if a.Name == "" {
		return "give the app a name"
	}
	server := origin(a.CardURL)
	if req.CardURL != nil {
		a.CardURL = strings.TrimSpace(*req.CardURL)
		if a.CardURL != "" {
			if msg := h.checkAppURL(a.CardURL); msg != "" {
				return msg
			}
		}
	}
	if req.ClearToken {
		a.TokenSealed = nil
	} else if req.Token != nil && strings.TrimSpace(*req.Token) != "" {
		sealed, err := h.sealer.Seal([]byte(strings.TrimSpace(*req.Token)))
		if err != nil {
			return "could not keep the token"
		}
		a.TokenSealed = sealed
	} else if len(a.TokenSealed) > 0 && origin(a.CardURL) != server {
		// The token belongs to the server it was given for.
		if a.CardURL != "" {
			return "the card address is on another server, so enter the app's token again (the saved one was for the other server)"
		}
		a.TokenSealed = nil
	}
	if req.ShowOnHome != nil {
		a.ShowOnHome = *req.ShowOnHome
	}
	return ""
}

// newIncoming makes a fresh incoming secret for an app: stores its hash and
// returns the address to give the app (shown once).
func (h *Handlers) newIncoming(c *gin.Context, a *models.ConnectedApp) string {
	raw := make([]byte, 24)
	_, _ = rand.Read(raw)
	secret := base64.RawURLEncoding.EncodeToString(raw)
	sum := sha256.Sum256([]byte(secret))
	a.IncomingHash = hex.EncodeToString(sum[:])
	return h.publicBase(c) + "/api/v1/apps/incoming/" + a.ID + "#" + secret
}

// publicBase is the address people reach Orbit at (PUBLIC_URL, else the
// request's).
func (h *Handlers) publicBase(c *gin.Context) string {
	if h.cfg.PublicURL != "" {
		return strings.TrimRight(h.cfg.PublicURL, "/")
	}
	scheme := "http"
	if c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return scheme + "://" + c.Request.Host
}

// connectApp connects an app.
//
//	@Summary	Connect an app
//	@Tags		apps
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		body	body		connAppRequest	true	"The app"
//	@Success	201		{object}	connAppResponse
//	@Router		/me/apps [post]
func (h *Handlers) connectApp(c *gin.Context) {
	if !h.appsOn(c) {
		return
	}
	var req connAppRequest
	if !bindJSON(c, &req) {
		return
	}
	var n int64
	h.db.Model(&models.ConnectedApp{}).Where("user_id = ?", auth.UserID(c)).Count(&n)
	if n >= 20 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "20 connected apps at most"})
		return
	}
	a := models.ConnectedApp{UserID: auth.UserID(c), ShowOnHome: true}
	if msg := h.applyConnectedApp(req, &a); msg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}
	if err := h.db.Create(&a).Error; err != nil {
		h.internalError(c, err, "could not connect the app")
		return
	}
	resp := toConnAppResponse(a)
	if req.Incoming != nil && *req.Incoming {
		resp.IncomingURL = h.newIncoming(c, &a)
		h.db.Model(&a).Update("incoming_hash", a.IncomingHash)
		resp.Incoming = true
	}
	h.recordCtx(c, "app.connect", "app", a.ID, gin.H{"name": a.Name})
	c.JSON(http.StatusCreated, resp)
}

// updateConnectedApp changes a connected app (its name, card address, token, whether
// its card shows on Home).
//
//	@Summary	Update a connected app
//	@Tags		apps
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id		path		string		true	"App id"
//	@Param		body	body		connAppRequest	true	"Fields to change"
//	@Success	200		{object}	connAppResponse
//	@Router		/me/apps/{id} [put]
func (h *Handlers) updateConnectedApp(c *gin.Context) {
	if !h.appsOn(c) {
		return
	}
	a, ok := h.myConnectedApp(c)
	if !ok {
		return
	}
	var req connAppRequest
	if !bindJSON(c, &req) {
		return
	}
	if msg := h.applyConnectedApp(req, &a); msg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}
	if err := h.db.Save(&a).Error; err != nil {
		h.internalError(c, err, "could not save the app")
		return
	}
	c.JSON(http.StatusOK, toConnAppResponse(a))
}

// disconnectApp disconnects an app (its token and incoming address go with it).
//
//	@Summary	Disconnect an app
//	@Tags		apps
//	@Security	BearerAuth
//	@Param		id	path	string	true	"App id"
//	@Success	204
//	@Router		/me/apps/{id} [delete]
func (h *Handlers) disconnectApp(c *gin.Context) {
	if !h.appsOn(c) {
		return
	}
	a, ok := h.myConnectedApp(c)
	if !ok {
		return
	}
	h.db.Delete(&a)
	h.recordCtx(c, "app.disconnect", "app", a.ID, gin.H{"name": a.Name})
	c.Status(http.StatusNoContent)
}

// appIncoming makes the app's incoming address (again: the old one stops
// working), or — DELETE — turns it off.
//
//	@Summary	Make (or remove) a connected app's incoming address
//	@Tags		apps
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id	path		string	true	"App id"
//	@Success	200	{object}	connAppResponse
//	@Router		/me/apps/{id}/incoming [post]
func (h *Handlers) appIncoming(c *gin.Context) {
	if !h.appsOn(c) {
		return
	}
	a, ok := h.myConnectedApp(c)
	if !ok {
		return
	}
	resp := connAppResponse{}
	if c.Request.Method == http.MethodDelete {
		a.IncomingHash = ""
	} else {
		resp.IncomingURL = h.newIncoming(c, &a)
	}
	h.db.Model(&a).Update("incoming_hash", a.IncomingHash)
	out := toConnAppResponse(a)
	out.IncomingURL = resp.IncomingURL
	c.JSON(http.StatusOK, out)
}

// ---- Cards -------------------------------------------------------------------

// appCard is a card as Orbit shows it, cleaned (docs/INTEGRATIONS.md).
type appCard struct {
	Title    string        `json:"title"`
	Subtitle string        `json:"subtitle,omitempty"`
	Link     string        `json:"link,omitempty"`
	Sections []appSection  `json:"sections"`
	Lines    []appCardLine `json:"lines,omitempty"`
}
type appSection struct {
	// ID names the section for the person's folding (kept while its title
	// changes, e.g. "resets in 6 h").
	ID       string        `json:"id,omitempty"`
	Title    string        `json:"title,omitempty"`
	Progress *appProgress  `json:"progress,omitempty"`
	Items    []appCardItem `json:"items,omitempty"`
}
type appProgress struct {
	Done  int `json:"done"`
	Total int `json:"total"`
}
type appCardItem struct {
	ID     string `json:"id"`
	Text   string `json:"text"`
	Done   bool   `json:"done"`
	Note   string `json:"note,omitempty"`
	Link   string `json:"link,omitempty"`
	Toggle bool   `json:"toggle,omitempty"` // Orbit may tick it
}
type appCardLine struct {
	Text string `json:"text"`
	Link string `json:"link,omitempty"`
}

func clipText(s string, n int) string {
	s = strings.TrimSpace(strings.Join(strings.Fields(s), " "))
	if utf8.RuneCountInString(s) > n {
		return string([]rune(s)[:n-1]) + "…"
	}
	return s
}

// webLink keeps an http(s) address, drops anything else.
func webLink(s string) string {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || len(s) > 500 {
		return ""
	}
	return u.String()
}

// cleanCard bounds and cleans what an app answered.
func cleanCard(in appCard) appCard {
	out := appCard{Title: clipText(in.Title, 80), Subtitle: clipText(in.Subtitle, 160), Link: webLink(in.Link), Sections: []appSection{}}
	for i, s := range in.Sections {
		if i == appSections {
			break
		}
		cs := appSection{ID: clipText(s.ID, 100), Title: clipText(s.Title, 80)}
		if s.Progress != nil && s.Progress.Total > 0 && s.Progress.Done >= 0 {
			p := *s.Progress
			if p.Done > p.Total {
				p.Done = p.Total
			}
			cs.Progress = &p
		}
		for j, it := range s.Items {
			if j == appItems {
				break
			}
			cs.Items = append(cs.Items, appCardItem{ID: clipText(it.ID, 100), Text: clipText(it.Text, 160), Done: it.Done,
				Note: clipText(it.Note, 80), Link: webLink(it.Link), Toggle: it.Toggle && it.ID != ""})
		}
		out.Sections = append(out.Sections, cs)
	}
	for i, l := range in.Lines {
		if i == 8 {
			break
		}
		out.Lines = append(out.Lines, appCardLine{Text: clipText(l.Text, 160), Link: webLink(l.Link)})
	}
	return out
}

// callCard asks the app for its card (GET), or ticks an item (POST body).
func (h *Handlers) callCard(a *models.ConnectedApp, body any) (appCard, string) {
	if a.CardURL == "" {
		return appCard{}, "this app has no card address"
	}
	if msg := h.checkAppURL(a.CardURL); msg != "" {
		return appCard{}, msg
	}
	method := http.MethodGet
	var rd io.Reader
	if body != nil {
		method = http.MethodPost
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	ctx, cancel := context.WithTimeout(context.Background(), appFetchTime)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, a.CardURL, rd)
	if err != nil {
		return appCard{}, "that card address can't be reached"
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Orbit-Card", "1")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if len(a.TokenSealed) > 0 {
		if tok, err := h.sealer.Unseal(a.TokenSealed); err == nil {
			req.Header.Set("Authorization", "Bearer "+string(tok))
		}
	}
	resp, err := h.appClient(a.CardURL).Do(req)
	if err != nil {
		return appCard{}, "the app didn't answer"
	}
	defer func() { _ = resp.Body.Close() }()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, appCardMax+1))
	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return appCard{}, "the app refused the token"
	case resp.StatusCode >= 300:
		return appCard{}, "the app answered " + resp.Status
	case len(data) > appCardMax:
		return appCard{}, "the app's card is too large"
	}
	var card appCard
	if json.Unmarshal(data, &card) != nil || strings.TrimSpace(card.Title) == "" {
		return appCard{}, "the app's answer isn't an Orbit card"
	}
	return cleanCard(card), ""
}

func (h *Handlers) noteCardCheck(a *models.ConnectedApp, msg string) {
	now := time.Now()
	h.db.Model(a).Updates(map[string]any{"last_error": clipText(msg, 300), "checked_at": &now})
}

// appCardGet is a connected app's card, as the server fetched it.
//
//	@Summary	A connected app's card
//	@Tags		apps
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id	path		string	true	"App id"
//	@Success	200	{object}	appCard
//	@Router		/me/apps/{id}/card [get]
func (h *Handlers) appCardGet(c *gin.Context) {
	if !h.appsOn(c) {
		return
	}
	a, ok := h.myConnectedApp(c)
	if !ok {
		return
	}
	card, msg := h.callCard(&a, nil)
	h.noteCardCheck(&a, msg)
	if msg != "" {
		c.JSON(http.StatusBadGateway, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, card)
}

type appTickRequest struct {
	Item string `json:"item" binding:"required,max=100"`
	Done bool   `json:"done"`
}

// appCardTick ticks (or unticks) an item of a connected app's card: the
// app is told, and its answer is the card shown.
//
//	@Summary	Tick an item of a connected app's card
//	@Tags		apps
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id		path		string			true	"App id"
//	@Param		body	body		appTickRequest	true	"The item"
//	@Success	200		{object}	appCard
//	@Router		/me/apps/{id}/card [post]
func (h *Handlers) appCardTick(c *gin.Context) {
	if !h.appsOn(c) {
		return
	}
	a, ok := h.myConnectedApp(c)
	if !ok {
		return
	}
	var req appTickRequest
	if !bindJSON(c, &req) {
		return
	}
	card, msg := h.callCard(&a, req)
	h.noteCardCheck(&a, msg)
	if msg != "" {
		c.JSON(http.StatusBadGateway, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, card)
}

// ---- Incoming notifications --------------------------------------------------

type hourCount struct {
	sync.Mutex
	hour map[string]int
	at   time.Time
}

var (
	appRate    = hourCount{hour: map[string]int{}} // notifications
	appRefresh = hourCount{hour: map[string]int{}} // card refreshes
)

// allow counts one for an app this hour, if it's under max.
func (r *hourCount) allow(id string, max int, now time.Time) bool {
	r.Lock()
	defer r.Unlock()
	if now.Sub(r.at) > time.Hour {
		r.hour, r.at = map[string]int{}, now
	}
	if r.hour[id] >= max {
		return false
	}
	r.hour[id]++
	return true
}

// appAllowed counts one notification for an app this hour.
func appAllowed(id string, now time.Time) bool {
	return appRate.allow(id, appIncomingCap, now)
}

type appNoticeRequest struct {
	// Refresh says the app's card changed: the person's open pages fetch it
	// again. Alone (no title) nothing goes in the bell.
	Refresh bool   `json:"refresh"`
	Title   string `json:"title" binding:"max=200"`
	Body    string `json:"body" binding:"max=1000"`
	Link    string `json:"link" binding:"max=500"`
	// Group folds a repeat within a few minutes into the unread entry
	// (e.g. one per reminder kind).
	Group string `json:"group" binding:"max=60"`
}

// appNotify is a connected app sending its person a notification, or
// saying its card changed ({"refresh": true}): the secret in
// "Authorization: Bearer …" (the part after # in the address).
//
//	@Summary	A connected app sends a notification, or says its card changed
//	@Tags		apps
//	@Accept		json
//	@Param		id		path	string				true	"App id"
//	@Param		body	body	appNoticeRequest	true	"The notification"
//	@Success	202
//	@Router		/apps/incoming/{id} [post]
func (h *Handlers) appNotify(c *gin.Context) {
	if !feature.Enabled(h.db, feature.ConnectedApps) {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	secret := strings.TrimSpace(strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer "))
	var a models.ConnectedApp
	if secret == "" || h.db.First(&a, "id = ?", c.Param("id")).Error != nil || a.IncomingHash == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unknown address or secret"})
		return
	}
	sum := sha256.Sum256([]byte(secret))
	if subtle.ConstantTimeCompare([]byte(hex.EncodeToString(sum[:])), []byte(a.IncomingHash)) != 1 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unknown address or secret"})
		return
	}
	var req appNoticeRequest
	if !bindJSON(c, &req) {
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if !req.Refresh && req.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "a title, or refresh: true"})
		return
	}
	if req.Refresh {
		if !appRefresh.allow(a.ID, appRefreshCap, time.Now()) {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "360 refreshes an hour at most"})
			return
		}
		// Only which app: the page fetches the card through Orbit as ever.
		b, _ := json.Marshal(map[string]string{"type": "app-card", "app": a.ID})
		h.events.Publish(a.UserID, string(b))
		if req.Title == "" {
			c.Status(http.StatusAccepted)
			return
		}
	}
	if !appAllowed(a.ID, time.Now()) {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "60 notifications an hour at most"})
		return
	}
	group := ""
	if req.Group != "" {
		group = "app:" + a.ID + ":" + clipText(req.Group, 60)
	}
	h.inbox.Notify(inbox.Message{
		UserID: a.UserID, Kind: inbox.App, Verb: "app_notice",
		Params: map[string]any{"title": clipText(req.Title, 200), "body": clipText(req.Body, 1000), "app": a.Name},
		Link:   webLink(req.Link), Group: group,
	})
	c.Status(http.StatusAccepted)
}
