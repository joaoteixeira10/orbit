package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/joaoteixeira10/orbit/api/internal/auth"
	"github.com/joaoteixeira10/orbit/api/internal/models"
	"github.com/joaoteixeira10/orbit/api/internal/themepack"
)

// Event themes (PROJECT-BLUEPRINT §9.6): packs from the theme shelf, kept
// by themepack.Client (only with THEME_SHELF_URL), shown as the Event
// theme. Orbit takes every part of a pack unless the pack says otherwise.

const eventThemeApp = "orbit"

// eventFilesBase is where a pack's files are served (public, as the
// branding logo is: the tab icon of a page that isn't signed in yet).
const eventFilesBase = "/api/v1/event-themes/files/"

// NewEventThemes makes the client for the shelf in cfg, or nil when there's
// none (then nothing is asked and nothing shows). Start it with Start(ctx).
func NewEventThemes(url, token, dir string, log *zap.Logger, changed func()) *themepack.Client {
	if url == "" {
		return nil
	}
	c := themepack.NewClient(url, dir)
	c.App = eventThemeApp // other apps' packs aren't downloaded
	c.Token = token
	sugar := log.Sugar()
	c.Logf = func(f string, a ...any) {
		if strings.Contains(f, "isn't answering") || strings.Contains(f, "can't keep") {
			sugar.Warnf(f, a...)
			return
		}
		sugar.Infof(f, a...)
	}
	c.OnChange = func(string) { changed() }
	return c
}

// Settings: the owner's pick (a pack on for everyone, until a day or until
// they stop it) and whether secret words work in Orbit (on unless "off").
const (
	keyEventEveryone = "event_theme_everyone" // JSON eventEveryone
	keyEventSecrets  = "event_theme_secrets"  // "" (on) | off
)

// eventEveryone is the owner's pick: a pack's id, and the last day it's on
// ("" = until the owner stops it).
type eventEveryone struct {
	ID    string `json:"id"`
	Until string `json:"until,omitempty"`
}

// everyoneNow is the owner's pick, or nil (none, or its last day is over
// everywhere on Earth).
func (h *Handlers) everyoneNow(settings map[string]string) *eventEveryone {
	var e eventEveryone
	if json.Unmarshal([]byte(settings[keyEventEveryone]), &e) != nil || e.ID == "" {
		return nil
	}
	if e.Until != "" && e.Until < time.Now().UTC().Add(-14*time.Hour).Format("2006-01-02") {
		return nil
	}
	return &e
}

// eventPacks is the packs a person's page gets: those with days, plus the
// owner's pick and their own secret pack; the owner gets every pack (to
// preview). A pack with a secret word and no days stays hidden from the
// rest, so the list doesn't give it away.
func (h *Handlers) eventPacks(c *gin.Context, settings map[string]string) []themepack.PagePack {
	out := []themepack.PagePack{}
	if h.eventThemes == nil {
		return out
	}
	owner := auth.IsOwner(c)
	keep := map[string]bool{}
	if e := h.everyoneNow(settings); e != nil {
		keep[e.ID] = true
	}
	if settings[keyEventSecrets] != "off" {
		var prefs models.UserPrefs
		if h.db.Select("event_theme_secret").Where("user_id = ?", auth.UserID(c)).Limit(1).Find(&prefs).Error == nil && prefs.EventThemeSecret != "" {
			keep[prefs.EventThemeSecret] = true
		}
	}
	for _, p := range h.eventThemes.Packs() {
		if !p.IsFor(eventThemeApp) {
			continue // another app's pack (its "for")
		}
		if len(p.Days) == 0 && !owner && !keep[p.ID] {
			continue // a secret pack nobody here turned on
		}
		out = append(out, themepack.ForPage(p, eventThemeApp, themepack.AllParts, eventFilesBase))
	}
	return out
}

// listEventThemes godoc
//
//	@Summary	The event themes (from the theme shelf), for the page to show the one that's on
//	@Description	everyone: the owner's pick, on for everyone (or null); secrets: whether secret words work.
//	@Tags		branding
//	@Produce	json
//	@Success	200	{object}	map[string]any	"{enabled, packs, everyone, secrets}"
//	@Router		/event-themes [get]
func (h *Handlers) listEventThemes(c *gin.Context) {
	settings := h.loadSettings()
	c.JSON(http.StatusOK, gin.H{
		"enabled":  h.eventThemes != nil,
		"packs":    h.eventPacks(c, settings),
		"everyone": h.everyoneNow(settings),
		"secrets":  settings[keyEventSecrets] != "off",
	})
}

// secretTries limits each person's secret words: a few a minute, so words
// can't be guessed by trying them all.
var secretTries = &tryLimiter{max: 6, per: time.Minute, seen: map[string][]time.Time{}}

type tryLimiter struct {
	mu   sync.Mutex
	max  int
	per  time.Duration
	seen map[string][]time.Time
}

// allow records a try by key and says whether it's within the limit.
func (l *tryLimiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	recent := l.seen[key][:0]
	for _, t := range l.seen[key] {
		if now.Sub(t) < l.per {
			recent = append(recent, t)
		}
	}
	if len(recent) >= l.max {
		l.seen[key] = recent
		return false
	}
	l.seen[key] = append(recent, now)
	return true
}

type eventSecretRequest struct {
	Word string `json:"word" binding:"required,max=40"`
}

// useEventSecret godoc
//
//	@Summary	Turn a pack on for oneself with its secret word (typed after the secret code)
//	@Description	The pack stays on for this person, whatever its days, until they clear event_theme_secret in their prefs. A few tries a minute.
//	@Tags		branding
//	@Accept		json
//	@Produce	json
//	@Param		body	body		eventSecretRequest	true	"The word"
//	@Success	200		{object}	map[string]any	"{pack}"
//	@Failure	403		{object}	map[string]string	"secret words are off"
//	@Failure	404		{object}	map[string]string	"no pack has that word"
//	@Failure	429		{object}	map[string]string	"too many tries"
//	@Router		/event-themes/secret [post]
func (h *Handlers) useEventSecret(c *gin.Context) {
	var req eventSecretRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "a word is required"})
		return
	}
	if h.eventThemes == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no theme answers to that word"})
		return
	}
	if h.loadSettings()[keyEventSecrets] == "off" {
		c.JSON(http.StatusForbidden, gin.H{"error": "the owner has turned secret themes off"})
		return
	}
	uid := auth.UserID(c)
	if !secretTries.allow(uid, time.Now()) {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many tries; wait a minute"})
		return
	}
	p := themepack.BySecret(h.eventThemes.Packs(), eventThemeApp, req.Word)
	if p == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no theme answers to that word"})
		return
	}
	prefs := h.loadOrInitPrefs(uid)
	if err := h.db.Model(&prefs).Update("event_theme_secret", p.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not turn it on"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"pack": themepack.ForPage(p, eventThemeApp, themepack.AllParts, eventFilesBase)})
}

// eventThemeFile serves one file of a kept pack: only files the pack
// names, typed, sandboxed, cached for good (the address has its hash).
func (h *Handlers) eventThemeFile(c *gin.Context) {
	if h.eventThemes == nil {
		c.Status(http.StatusNotFound)
		return
	}
	h.eventThemes.ServeFile(c.Writer, c.Request, c.Param("id"), c.Param("hash"), strings.TrimPrefix(c.Param("name"), "/"))
}

type ownerEventTheme struct {
	ID     string             `json:"id"`
	Name   string             `json:"name"`
	Hash   string             `json:"hash"`
	Days   []themepack.Window `json:"days"`
	Banner map[string]string  `json:"banner,omitempty"`
	Crest  string             `json:"crest,omitempty"`
	Secret bool               `json:"secret,omitempty"` // it has a secret word (never shown)
}

func (h *Handlers) ownerEventThemes() gin.H {
	if h.eventThemes == nil {
		return gin.H{"enabled": false, "packs": []ownerEventTheme{}}
	}
	settings := h.loadSettings()
	packs := []ownerEventTheme{}
	all := h.eventThemes.Packs()
	for _, p := range all {
		if !p.IsFor(eventThemeApp) {
			continue // another app's pack (its "for")
		}
		pp := themepack.ForPage(p, eventThemeApp, themepack.AllParts, eventFilesBase)
		packs = append(packs, ownerEventTheme{ID: p.ID, Name: p.Name, Hash: p.Hash, Days: p.Days, Banner: p.Banner, Crest: pp.Crest, Secret: p.Secret != ""})
	}
	// Days on which several packs are on: which one shows and why; the card
	// warns of the clashes (only the start or the name decided).
	overlaps := []themepack.Run{}
	for _, r := range themepack.Schedule(all, eventThemeApp) {
		if len(r.Hidden) > 0 {
			overlaps = append(overlaps, r)
		}
	}
	return gin.H{"enabled": true, "status": h.eventThemes.Status(), "packs": packs, "overlaps": overlaps,
		"everyone": h.everyoneNow(settings), "secrets": settings[keyEventSecrets] != "off"}
}

// getOwnerEventThemes godoc
//
//	@Summary	The theme shelf's state and every pack with its days (owner)
//	@Tags		branding
//	@Produce	json
//	@Success	200	{object}	map[string]any	"{enabled, status, packs, overlaps, everyone, secrets}"
//	@Router		/owner/event-themes [get]
func (h *Handlers) getOwnerEventThemes(c *gin.Context) {
	c.JSON(http.StatusOK, h.ownerEventThemes())
}

// checkEventThemes godoc
//
//	@Summary	Ask the theme shelf now (owner), then answer as GET /owner/event-themes
//	@Tags		branding
//	@Produce	json
//	@Success	200	{object}	map[string]any	"{enabled, status, packs, overlaps, everyone, secrets}"
//	@Router		/owner/event-themes/check [post]
func (h *Handlers) checkEventThemes(c *gin.Context) {
	if h.eventThemes != nil {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 45*time.Second)
		defer cancel()
		_ = h.eventThemes.Sync(ctx) // its outcome is in the status
	}
	c.JSON(http.StatusOK, h.ownerEventThemes())
}

type eventEveryoneRequest struct {
	ID    string `json:"id" binding:"max=40"`    // "" = stop
	Until string `json:"until" binding:"max=10"` // the last day, 2026-12-18; "" = until stopped
}

// setEventEveryone godoc
//
//	@Summary	Turn a pack on for everyone now, whatever its days, or stop (owner)
//	@Description	It wins over the calendar until its last day (until) or until stopped (id ""); each person's off switch still applies.
//	@Tags		branding
//	@Accept		json
//	@Produce	json
//	@Param		body	body		eventEveryoneRequest	true	"The pack and its last day"
//	@Success	200		{object}	map[string]any	"as GET /owner/event-themes"
//	@Router		/owner/event-themes/everyone [put]
func (h *Handlers) setEventEveryone(c *gin.Context) {
	var req eventEveryoneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id and until (2026-12-18), both optional"})
		return
	}
	value := ""
	if req.ID != "" {
		if h.eventThemes == nil || !h.servesEventPack(req.ID) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "no such pack on the theme shelf"})
			return
		}
		if req.Until != "" {
			if _, err := time.Parse("2006-01-02", req.Until); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "until is a day, as 2026-12-18"})
				return
			}
		}
		b, _ := json.Marshal(eventEveryone(req))
		value = string(b)
	}
	h.setSetting(keyEventEveryone, value)
	h.recordCtx(c, "event_themes.everyone", "settings", "event_themes", gin.H{"pack": req.ID, "until": req.Until})
	h.events.Broadcast(liveEvent("event-themes"))
	c.JSON(http.StatusOK, h.ownerEventThemes())
}

// servesEventPack: id is a pack Orbit has.
func (h *Handlers) servesEventPack(id string) bool {
	for _, p := range h.eventThemes.Packs() {
		if p.ID == id && p.IsFor(eventThemeApp) {
			return true
		}
	}
	return false
}

type eventSecretsRequest struct {
	Allow bool `json:"allow"`
}

// setEventSecrets godoc
//
//	@Summary	Let secret words turn packs on, or not (owner)
//	@Description	Off: words do nothing and packs people turned on with one stop showing (they come back if it's turned on again).
//	@Tags		branding
//	@Accept		json
//	@Produce	json
//	@Param		body	body		eventSecretsRequest	true	"Allow"
//	@Success	200		{object}	map[string]any	"as GET /owner/event-themes"
//	@Router		/owner/event-themes/secrets [put]
func (h *Handlers) setEventSecrets(c *gin.Context) {
	var req eventSecretsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "allow: true or false"})
		return
	}
	v := "off"
	if req.Allow {
		v = ""
	}
	h.setSetting(keyEventSecrets, v)
	h.recordCtx(c, "event_themes.secrets", "settings", "event_themes", gin.H{"allow": req.Allow})
	h.events.Broadcast(liveEvent("event-themes"))
	c.JSON(http.StatusOK, h.ownerEventThemes())
}

// validEventPreview: an owner's preview names a pack (or none).
func validEventPreview(id string) bool { return id == "" || themepack.ValidID(id) }
