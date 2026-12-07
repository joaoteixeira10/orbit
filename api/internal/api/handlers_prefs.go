package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/joaoteixeira10/orbit/api/internal/auth"
	"github.com/joaoteixeira10/orbit/api/internal/inbox"
	"github.com/joaoteixeira10/orbit/api/internal/models"

	"github.com/gin-gonic/gin"
)

// prefsResponse exposes prefs including the parsed notify channel list.
type prefsResponse struct {
	Timezone       string       `json:"timezone"`
	Theme          models.Theme `json:"theme"`
	AccentColor    string       `json:"accent_color"`
	NotifyEvents   bool         `json:"notify_events"`
	NotifyChannels []string     `json:"notify_channels"`
	ChannelDetails bool         `json:"channel_details"` // titles in shared channels too
	WeekStart      int          `json:"week_start"`
	TimeFormat     string       `json:"time_format"`
	// NotifyPrefs is where each kind of notification goes besides the inbox.
	NotifyPrefs   map[string]inbox.Delivery `json:"notify_prefs"`
	DigestEnabled bool                      `json:"digest_enabled"`
	DigestTime    string                    `json:"digest_time"`
	Locale        string                    `json:"locale"`
	PageEditor    string                    `json:"page_editor"`   // visual | markdown
	DevTheme      string                    `json:"dev_theme"`     // "" (as the instance) | none | a theme id
	HolidayTheme  string                    `json:"holiday_theme"` // "" (as the instance) | off | auto | a holiday
	SeasonTheme   string                    `json:"season_theme"`  // "" (as the instance) | off | auto | a season
	EventThemes   string                    `json:"event_themes"`  // "" (on, the default) | off
	// EventThemePreview: the owner's preview of a pack, whatever its days.
	EventThemePreview string `json:"event_theme_preview"`
	// EventThemeSecret: the pack they turned on with its secret word ("" = none).
	EventThemeSecret string            `json:"event_theme_secret"`
	RemoteImages     string            `json:"remote_images"` // ask | always
	SketchColors     []string          `json:"sketch_colors"` // their own palette in Quick Draw
	EditorThemes     map[string]string `json:"editor_themes"` // sheets / diagrams / whiteboards: light | dark
	// CalendarColors: own colours for calendars (a workspace id, list:<id>, sub:<id>, holidays).
	CalendarColors map[string]string `json:"calendar_colors"`
	// TaskViews: how each task list is shown (list, board, timeline).
	TaskViews map[string]string `json:"task_views"`
	// CalendarHidden: the calendars kept out of view, per calendar ("all" or a workspace id).
	CalendarHidden map[string][]string `json:"calendar_hidden"`
	FocusLengths   []int               `json:"focus_lengths"` // own focus timer lengths, minutes
	// Quiet hours ("" = none): nothing to devices or channels between them.
	DayFrom        string `json:"day_from"`   // daynight theme: light from (HH:MM)
	NightFrom      string `json:"night_from"` // and dark from
	QuietFrom      string `json:"quiet_from"`
	QuietTo        string `json:"quiet_to"`
	QuietReminders bool   `json:"quiet_reminders"`
	Quiet          bool   `json:"quiet"` // it's quiet now
	// HolidayEffects: a holiday theme's falling snow, bats, confetti… (on
	// unless turned off; the theme itself is the owner's).
	HolidayEffects bool `json:"holiday_effects"`
	// Glass: how much the sidebar, bars, windows and menus are liquid glass (0–100; 0 = solid).
	Glass int `json:"glass"`
	// Background: what's behind the page — plain, glow, dots, grid or aurora.
	Background string `json:"background"`
	// Animations: the app's motion on, or off (still).
	Animations bool `json:"animations"`
}

// taskViewKinds are the ways a task list can be shown.
var taskViewKinds = map[string]bool{"list": true, "board": true, "timeline": true}

// editorKinds are the editors that may keep their own theme.
var editorKinds = map[string]bool{"sheets": true, "diagrams": true, "whiteboards": true}

func toPrefsResponse(p models.UserPrefs) prefsResponse {
	chans := []string{}
	if p.NotifyChannels != "" {
		_ = json.Unmarshal([]byte(p.NotifyChannels), &chans)
	}
	colors := []string{}
	if p.SketchColors != "" {
		_ = json.Unmarshal([]byte(p.SketchColors), &colors)
	}
	editors := map[string]string{}
	if p.EditorThemes != "" {
		_ = json.Unmarshal([]byte(p.EditorThemes), &editors)
	}
	calColors := map[string]string{}
	if p.CalendarColors != "" {
		_ = json.Unmarshal([]byte(p.CalendarColors), &calColors)
	}
	views := map[string]string{}
	if p.TaskViews != "" {
		_ = json.Unmarshal([]byte(p.TaskViews), &views)
	}
	calHidden := map[string][]string{}
	if p.CalendarHidden != "" {
		_ = json.Unmarshal([]byte(p.CalendarHidden), &calHidden)
	}
	lengths := []int{}
	if p.FocusLengths != "" {
		_ = json.Unmarshal([]byte(p.FocusLengths), &lengths)
	}
	return prefsResponse{
		CalendarColors:    calColors,
		TaskViews:         views,
		CalendarHidden:    calHidden,
		FocusLengths:      lengths,
		EditorThemes:      editors,
		Timezone:          p.Timezone,
		Theme:             p.Theme,
		AccentColor:       p.AccentColor,
		NotifyEvents:      p.NotifyEvents,
		NotifyChannels:    chans,
		ChannelDetails:    p.ChannelDetails,
		WeekStart:         p.WeekStart,
		TimeFormat:        orDefault(p.TimeFormat, "24h"),
		NotifyPrefs:       inbox.PrefsOf(p),
		DigestEnabled:     p.DigestEnabled,
		DigestTime:        orDefault(p.DigestTime, "08:00"),
		Locale:            p.Locale,
		PageEditor:        orDefault(p.PageEditor, "visual"),
		DevTheme:          p.DevTheme,
		HolidayTheme:      p.HolidayTheme,
		SeasonTheme:       p.SeasonTheme,
		EventThemes:       p.EventThemes,
		EventThemePreview: p.EventThemePreview,
		EventThemeSecret:  p.EventThemeSecret,
		RemoteImages:      orDefault(p.RemoteImages, "ask"),
		SketchColors:      colors,
		DayFrom:           orDefault(p.DayFrom, "07:00"),
		NightFrom:         orDefault(p.NightFrom, "20:00"),
		QuietFrom:         p.QuietFrom,
		QuietTo:           p.QuietTo,
		QuietReminders:    p.QuietReminders,
		Quiet:             inbox.Quiet(p, time.Now()),
		HolidayEffects:    p.HolidayEffects,
		Glass:             p.Glass,
		Animations:        p.Animations,
		Background:        orDefault(p.Background, "plain"),
	}
}

// getPrefs returns the authenticated user's UI preferences.
//
//	@Summary	Get my preferences
//	@Tags		prefs
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{object}	prefsResponse
//	@Router		/me/prefs [get]
func (h *Handlers) getPrefs(c *gin.Context) {
	c.JSON(http.StatusOK, toPrefsResponse(h.loadOrInitPrefs(auth.UserID(c))))
}

// updatePrefs patches the authenticated user's UI preferences.
//
//	@Summary	Update my preferences
//	@Tags		prefs
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		body	body		updatePrefsRequest	true	"Preferences to update"
//	@Success	200		{object}	prefsResponse
//	@Router		/me/prefs [put]
func (h *Handlers) updatePrefs(c *gin.Context) {
	var req updatePrefsRequest
	if !bindJSON(c, &req) {
		return
	}
	if req.AccentColor != nil && !validHexColor(*req.AccentColor) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "accent_color must be a #rrggbb hex colour (or empty)"})
		return
	}
	prefs := h.loadOrInitPrefs(auth.UserID(c))

	updates := map[string]any{}
	if req.Timezone != nil {
		if *req.Timezone != "local" {
			if _, err := time.LoadLocation(*req.Timezone); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "timezone must be \"local\" or an IANA zone, like Europe/Lisbon"})
				return
			}
		}
		updates["timezone"] = *req.Timezone
	}
	if req.AccentColor != nil {
		updates["accent_color"] = *req.AccentColor
	}
	if req.Theme != nil {
		updates["theme"] = *req.Theme
	}
	if req.DeviceTZ != nil {
		if _, err := time.LoadLocation(*req.DeviceTZ); err == nil {
			updates["device_tz"] = *req.DeviceTZ
		}
	}
	if req.WeekStart != nil {
		updates["week_start"] = *req.WeekStart
	}
	if req.TimeFormat != nil {
		updates["time_format"] = *req.TimeFormat
	}
	if req.NotifyEvents != nil {
		updates["notify_events"] = *req.NotifyEvents
	}
	if req.NotifyChannels != nil {
		b, _ := json.Marshal(*req.NotifyChannels)
		updates["notify_channels"] = string(b)
	}
	if req.ChannelDetails != nil {
		updates["channel_details"] = *req.ChannelDetails
	}
	if req.NotifyPrefs != nil {
		merged := inbox.PrefsOf(prefs)
		for k, d := range *req.NotifyPrefs {
			merged[k] = d
		}
		updates["notify_prefs"] = inbox.EncodePrefs(merged)
		// The older switch is "reminders also go to my channels".
		updates["notify_events"] = merged[inbox.Reminder].Channels
	}
	if req.DigestEnabled != nil {
		updates["digest_enabled"] = *req.DigestEnabled
	}
	if req.DigestTime != nil {
		if _, err := time.Parse("15:04", *req.DigestTime); err != nil || len(*req.DigestTime) != 5 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "digest_time must be HH:MM"})
			return
		}
		updates["digest_time"] = *req.DigestTime
		// A new time today may still send today's summary.
		updates["digest_sent"] = ""
	}
	if req.Locale != nil {
		updates["locale"] = *req.Locale
	}
	if req.PageEditor != nil {
		updates["page_editor"] = *req.PageEditor
	}
	if req.SketchColors != nil {
		for _, col := range *req.SketchColors {
			if col == "" || !validHexColor(col) {
				c.JSON(http.StatusBadRequest, gin.H{"error": "sketch_colors must be #rrggbb hex colours"})
				return
			}
		}
		b, _ := json.Marshal(*req.SketchColors)
		updates["sketch_colors"] = string(b)
	}
	if req.FocusLengths != nil {
		for _, m := range *req.FocusLengths {
			if m < 1 || m > 180 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "focus_lengths: minutes from 1 to 180"})
				return
			}
		}
		b, _ := json.Marshal(*req.FocusLengths)
		updates["focus_lengths"] = string(b)
	}
	if req.RemoteImages != nil {
		updates["remote_images"] = *req.RemoteImages
	}
	if req.EditorThemes != nil {
		editors := map[string]string{}
		if prefs.EditorThemes != "" {
			_ = json.Unmarshal([]byte(prefs.EditorThemes), &editors)
		}
		for k, v := range *req.EditorThemes {
			if !editorKinds[k] || (v != "light" && v != "dark" && v != "follow") {
				c.JSON(http.StatusBadRequest, gin.H{"error": "editor_themes: sheets, diagrams or whiteboards, each light, dark or follow"})
				return
			}
			if v == "follow" {
				delete(editors, k)
			} else {
				editors[k] = v
			}
		}
		b, _ := json.Marshal(editors)
		updates["editor_themes"] = string(b)
	}
	if req.CalendarColors != nil {
		colors := map[string]string{}
		if prefs.CalendarColors != "" {
			_ = json.Unmarshal([]byte(prefs.CalendarColors), &colors)
		}
		for k, v := range *req.CalendarColors {
			if k == "" || len(k) > 64 || (v != "" && !validHexColor(v)) {
				c.JSON(http.StatusBadRequest, gin.H{"error": "calendar_colors: a calendar's key, and a #rrggbb colour (or empty)"})
				return
			}
			if v == "" {
				delete(colors, k)
			} else {
				colors[k] = v
			}
		}
		if len(colors) > 500 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "too many calendar colours"})
			return
		}
		b, _ := json.Marshal(colors)
		updates["calendar_colors"] = string(b)
	}
	if req.TaskViews != nil {
		views := map[string]string{}
		if prefs.TaskViews != "" {
			_ = json.Unmarshal([]byte(prefs.TaskViews), &views)
		}
		for k, v := range *req.TaskViews {
			if k == "" || len(k) > 64 || (v != "" && !taskViewKinds[v]) {
				c.JSON(http.StatusBadRequest, gin.H{"error": "task_views: a list's key, and list, board or timeline (or empty)"})
				return
			}
			if v == "" || v == "list" {
				delete(views, k)
			} else {
				views[k] = v
			}
		}
		if len(views) > 500 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "too many task views"})
			return
		}
		b, _ := json.Marshal(views)
		updates["task_views"] = string(b)
	}
	if req.CalendarHidden != nil {
		hidden := map[string][]string{}
		if prefs.CalendarHidden != "" {
			_ = json.Unmarshal([]byte(prefs.CalendarHidden), &hidden)
		}
		for scope, keys := range *req.CalendarHidden {
			if scope == "" || len(scope) > 64 || len(keys) > 300 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "calendar_hidden: a calendar (all, or a workspace) and at most 300 keys"})
				return
			}
			clean := make([]string, 0, len(keys))
			for _, k := range keys {
				if k == "" || len(k) > 80 {
					c.JSON(http.StatusBadRequest, gin.H{"error": "calendar_hidden: a calendar's key"})
					return
				}
				clean = append(clean, k)
			}
			if len(clean) == 0 {
				delete(hidden, scope)
			} else {
				hidden[scope] = clean
			}
		}
		if len(hidden) > 200 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "too many hidden calendars"})
			return
		}
		b, _ := json.Marshal(hidden)
		updates["calendar_hidden"] = string(b)
	}
	for _, q := range []struct {
		v   *string
		col string
	}{{req.QuietFrom, "quiet_from"}, {req.QuietTo, "quiet_to"}} {
		if q.v == nil {
			continue
		}
		if *q.v != "" && !inbox.ValidClock(*q.v) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "quiet hours are HH:MM"})
			return
		}
		updates[q.col] = *q.v
	}
	for _, q := range []struct {
		v   *string
		col string
	}{{req.DayFrom, "day_from"}, {req.NightFrom, "night_from"}} {
		if q.v == nil {
			continue
		}
		if !inbox.ValidClock(*q.v) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "day_from and night_from are HH:MM"})
			return
		}
		updates[q.col] = *q.v
	}
	if req.QuietReminders != nil {
		updates["quiet_reminders"] = *req.QuietReminders
	}
	if req.HolidayEffects != nil {
		updates["holiday_effects"] = *req.HolidayEffects
	}
	if req.Glass != nil {
		updates["glass"] = *req.Glass
	}
	if req.Animations != nil {
		updates["animations"] = *req.Animations
	}
	if req.Background != nil {
		updates["background"] = *req.Background
	}
	if req.DevTheme != nil {
		if *req.DevTheme != "" && *req.DevTheme != "none" && validDevTheme(*req.DevTheme) != *req.DevTheme {
			c.JSON(http.StatusBadRequest, gin.H{"error": "dev_theme must be empty, none, blue, gold, red, ink, green, purple or orange"})
			return
		}
		updates["dev_theme"] = *req.DevTheme
	}
	if req.EventThemes != nil {
		if *req.EventThemes != "" && *req.EventThemes != "off" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "event_themes must be empty (on) or off"})
			return
		}
		updates["event_themes"] = *req.EventThemes
	}
	if req.EventThemePreview != nil {
		if !auth.IsOwner(c) {
			c.JSON(http.StatusForbidden, gin.H{"error": "only the owner previews event themes"})
			return
		}
		if !validEventPreview(*req.EventThemePreview) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "event_theme_preview must be a pack's id or empty"})
			return
		}
		updates["event_theme_preview"] = *req.EventThemePreview
	}
	if req.EventThemeSecret != nil {
		if *req.EventThemeSecret != "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "event_theme_secret can only be cleared; a pack's word turns one on (POST /event-themes/secret)"})
			return
		}
		updates["event_theme_secret"] = ""
	}
	if req.HolidayTheme != nil {
		if *req.HolidayTheme != "" && validHolidayTheme(*req.HolidayTheme) != *req.HolidayTheme {
			c.JSON(http.StatusBadRequest, gin.H{"error": "holiday_theme must be empty, off, auto, christmas, halloween, nye, easter, santos or lunar"})
			return
		}
		updates["holiday_theme"] = *req.HolidayTheme
	}
	if req.SeasonTheme != nil {
		if *req.SeasonTheme != "" && validSeasonTheme(*req.SeasonTheme) != *req.SeasonTheme {
			c.JSON(http.StatusBadRequest, gin.H{"error": "season_theme must be empty, off, auto, spring, summer, autumn or winter"})
			return
		}
		updates["season_theme"] = *req.SeasonTheme
	}
	if len(updates) > 0 {
		if err := h.db.Model(&prefs).Updates(updates).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update preferences"})
			return
		}
	}
	h.db.Where("user_id = ?", auth.UserID(c)).First(&prefs)
	c.JSON(http.StatusOK, toPrefsResponse(prefs))
}

// loadOrInitPrefs returns the user's prefs, creating defaults if absent.
func (h *Handlers) loadOrInitPrefs(userID string) models.UserPrefs {
	var prefs models.UserPrefs
	err := h.db.Where("user_id = ?", userID).First(&prefs).Error
	if err != nil {
		prefs = models.UserPrefs{
			UserID:     userID,
			Timezone:   "local",
			Theme:      models.ThemeSystem,
			WeekStart:  1,
			TimeFormat: "24h",
		}
		h.db.Create(&prefs)
	}
	return prefs
}

func orDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
