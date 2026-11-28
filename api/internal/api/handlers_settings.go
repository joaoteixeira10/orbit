package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/joaoteixeira10/orbit/api/internal/models"

	"github.com/gin-gonic/gin"
)

// Branding setting keys.
const (
	keyAppName        = "app_name"
	keyAccentColor    = "accent_color"
	keyLogoDataURL    = "logo_data_url"
	keyFaviconDataURL = "favicon_data_url"
	keyShowAppName    = "show_app_name"
	keyShowLogo       = "show_logo"
	keyLoginMessage   = "login_message"
	// The instance's privacy policy and terms (Markdown; "" = the built-in
	// privacy text, and no terms), public at /privacy and /terms.
	keyPrivacyPolicy = "privacy_policy"
	keyTerms         = "terms_of_service"

	// Developer themes: a closed set of curated themes (accent + UBonito Orbit
	// crest + "UBonito" wordmark); per asset, the theme's or the org's own.
	keyDevThemesEnabled  = "developer_themes_enabled"
	keyDevTheme          = "developer_theme"           // blue | gold | red | ink | green | purple | orange
	keyDevThemesPersonal = "developer_themes_personal" // each person may pick their own
	keyAssetSrcLogo      = "asset_source_logo"         // theme | keep
	keyAssetSrcWordmark  = "asset_source_wordmark"     // theme | keep
	keyAssetSrcFavicon   = "asset_source_favicon"      // theme | keep

	// Holiday themes: off, auto (each in its season) or one shown now.
	keyHolidayTheme = "holiday_theme"
	// Season themes: off, auto (the season today is in) or one shown now.
	keySeasonTheme = "season_theme"
	// Each person may pick their own holiday / season theme (Settings).
	keyHolidaysPersonal = "holiday_themes_personal"
	keySeasonsPersonal  = "season_themes_personal"
)

// validDevTheme / validAssetSource clamp stored values to the closed sets.
func validDevTheme(s string) string {
	switch s {
	case "blue", "gold", "red", "ink", "green", "purple", "orange":
		return s
	}
	return "blue"
}

// validHolidayTheme clamps the holiday setting to the closed set (the
// holidays of web/src/lib/holidayThemes.ts); anything else is off.
func validHolidayTheme(s string) string {
	switch s {
	case "auto", "christmas", "halloween", "nye", "easter", "santos", "lunar":
		return s
	}
	return "off"
}

// validSeasonTheme clamps the season setting to the closed set (the
// seasons of web/src/lib/seasonThemes.ts); anything else is off.
func validSeasonTheme(s string) string {
	switch s {
	case "auto", "spring", "summer", "autumn", "winter":
		return s
	}
	return "off"
}

func validAssetSource(s string) string {
	if s == "keep" {
		return "keep"
	}
	return "theme"
}

// brandingResponse is the public theming payload the SPA loads at boot.
type brandingResponse struct {
	AppName             string      `json:"app_name"`
	AccentColor         string      `json:"accent_color"`
	LogoDataURL         string      `json:"logo_data_url"`
	FaviconDataURL      string      `json:"favicon_data_url"`
	ShowAppName         bool        `json:"show_app_name"`
	ShowLogo            bool        `json:"show_logo"` // show the sidebar/login logo mark
	LoginMessage        string      `json:"login_message"`
	HasTerms            bool        `json:"has_terms"`            // the owner wrote terms of service (/terms)
	OIDCEnabled         bool        `json:"oidc_enabled"`         // SPA shows the "Sign in with SSO" button
	SSOProviders        []ssoButton `json:"sso_providers"`        // one "Sign in with …" button each
	HideLocalLogin      bool        `json:"hide_local_login"`     // hide the password form on /login (when SSO is available)
	PasswordlessEnabled bool        `json:"passwordless_enabled"` // SPA shows the "Sign in with a passkey" button
	AutoSSO             bool        `json:"auto_sso"`             // login page auto-starts SSO (unless ?local=1)

	DeveloperThemesEnabled  bool   `json:"developer_themes_enabled"`
	DeveloperTheme          string `json:"developer_theme"` // blue | gold | red | ink | green | purple | orange
	DeveloperThemesPersonal bool   `json:"developer_themes_personal"`
	AssetSourceLogo         string `json:"asset_source_logo"`     // theme | keep
	AssetSourceWordmark     string `json:"asset_source_wordmark"` // theme | keep
	AssetSourceFavicon      string `json:"asset_source_favicon"`  // theme | keep
	// HolidayTheme: off | auto | christmas | halloween | nye | easter | santos | lunar.
	HolidayTheme string `json:"holiday_theme"`
	// SeasonTheme: off | auto | spring | summer | autumn | winter (a holiday in its days wins).
	SeasonTheme string `json:"season_theme"`
	// HolidayThemesPersonal / SeasonThemesPersonal: each person may choose
	// their own holiday / season theme (theirs wins over the owner's).
	HolidayThemesPersonal bool `json:"holiday_themes_personal"`
	SeasonThemesPersonal  bool `json:"season_themes_personal"`

	DrawioURL string `json:"drawio_url"` // where Diagrams load the draw.io editor from
	// PageVersionsKept: how many versions each page's history keeps.
	PageVersionsKept int `json:"page_versions_kept"`
}

type updateSettingsRequest struct {
	AppName        *string `json:"app_name"`
	AccentColor    *string `json:"accent_color"`
	LogoDataURL    *string `json:"logo_data_url"`
	FaviconDataURL *string `json:"favicon_data_url"`
	ShowAppName    *bool   `json:"show_app_name"`
	ShowLogo       *bool   `json:"show_logo"`
	LoginMessage   *string `json:"login_message"`
	// PrivacyPolicy / Terms: Markdown shown at /privacy and /terms ("" = the
	// built-in privacy text; no terms page).
	PrivacyPolicy *string `json:"privacy_policy" binding:"omitempty,max=50000"`
	Terms         *string `json:"terms_of_service" binding:"omitempty,max=50000"`

	DeveloperThemesEnabled  *bool   `json:"developer_themes_enabled"`
	DeveloperTheme          *string `json:"developer_theme"`
	DeveloperThemesPersonal *bool   `json:"developer_themes_personal"`
	AssetSourceLogo         *string `json:"asset_source_logo"`
	AssetSourceWordmark     *string `json:"asset_source_wordmark"`
	AssetSourceFavicon      *string `json:"asset_source_favicon"`
	// HolidayTheme: off, auto (each holiday in its season) or one of them now.
	HolidayTheme *string `json:"holiday_theme" binding:"omitempty,oneof=off auto christmas halloween nye easter santos lunar"`
	// SeasonTheme: off, auto (the season today is in) or one of them now.
	SeasonTheme *string `json:"season_theme" binding:"omitempty,oneof=off auto spring summer autumn winter"`
	// HolidayThemesPersonal / SeasonThemesPersonal: let each person choose.
	HolidayThemesPersonal *bool `json:"holiday_themes_personal"`
	SeasonThemesPersonal  *bool `json:"season_themes_personal"`

	DrawioURL *string `json:"drawio_url"` // "" goes back to DRAWIO_URL (or draw.io's own)
	// EmbedSites: the sites the Apps module may show (origins; "*." for
	// subdomains). Once saved it wins over EMBED_SITES, even empty.
	EmbedSites *[]string `json:"embed_sites"`
	// PageVersionsKept: how many versions each page keeps (5–1000).
	PageVersionsKept *int `json:"page_versions_kept" binding:"omitempty,min=5,max=1000"`
}

// getBranding returns public branding (no auth) so the SPA can theme at boot.
//
//	@Summary	Get branding
//	@Tags		settings
//	@Produce	json
//	@Success	200	{object}	brandingResponse
//	@Router		/branding [get]
func (h *Handlers) getBranding(c *gin.Context) {
	m := h.loadSettings()
	appName := m[keyAppName]
	if appName == "" {
		appName = "Orbit"
	}
	// Show the app name + logo mark unless explicitly disabled.
	showAppName := m[keyShowAppName] != "false"
	showLogo := m[keyShowLogo] != "false"
	c.JSON(http.StatusOK, brandingResponse{
		AppName:             appName,
		AccentColor:         m[keyAccentColor],
		LogoDataURL:         m[keyLogoDataURL],
		FaviconDataURL:      m[keyFaviconDataURL],
		ShowAppName:         showAppName,
		ShowLogo:            showLogo,
		LoginMessage:        m[keyLoginMessage],
		HasTerms:            strings.TrimSpace(m[keyTerms]) != "",
		OIDCEnabled:         h.oidc != nil && h.oidc.Enabled(),
		SSOProviders:        h.ssoButtons(),
		HideLocalLogin:      h.hideLocalLogin(),
		PasswordlessEnabled: h.passwordlessEnabled(),
		AutoSSO:             h.autoSSO(),

		DeveloperThemesEnabled:  m[keyDevThemesEnabled] == "true",
		DeveloperTheme:          validDevTheme(m[keyDevTheme]),
		DeveloperThemesPersonal: m[keyDevThemesPersonal] == "true",
		AssetSourceLogo:         validAssetSource(m[keyAssetSrcLogo]),
		AssetSourceWordmark:     validAssetSource(m[keyAssetSrcWordmark]),
		AssetSourceFavicon:      validAssetSource(m[keyAssetSrcFavicon]),
		HolidayTheme:            validHolidayTheme(m[keyHolidayTheme]),
		SeasonTheme:             validSeasonTheme(m[keySeasonTheme]),
		HolidayThemesPersonal:   m[keyHolidaysPersonal] == "true",
		SeasonThemesPersonal:    m[keySeasonsPersonal] == "true",

		DrawioURL:        h.refreshDrawio(),
		PageVersionsKept: versionsKept(h.db),
	})
}

// updateSettings patches branding (admin only).
//
//	@Summary	Update settings/branding
//	@Tags		settings
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		body	body		updateSettingsRequest	true	"Branding"
//	@Success	200		{object}	brandingResponse
//	@Router		/settings [put]
func (h *Handlers) updateSettings(c *gin.Context) {
	var req updateSettingsRequest
	if !bindJSON(c, &req) {
		return
	}
	// Validate the free-form fields before persisting.
	if req.AccentColor != nil && !validHexColor(*req.AccentColor) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "accent_color must be a #rrggbb hex colour"})
		return
	}
	if req.LogoDataURL != nil && !validImageDataURL(*req.LogoDataURL) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "logo must be an image data URL"})
		return
	}
	if req.FaviconDataURL != nil && !validImageDataURL(*req.FaviconDataURL) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "favicon must be an image data URL"})
		return
	}
	if req.DrawioURL != nil && strings.TrimSpace(*req.DrawioURL) != "" && cleanDrawioURL(*req.DrawioURL) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "the draw.io address must be an http(s) address, with no query"})
		return
	}
	var sites []string
	if req.EmbedSites != nil {
		var bad string
		if sites, bad = cleanEmbedSites(*req.EmbedSites); bad != "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "“" + bad + "” isn't a site: write it as https://host or https://host:port (https://*.host for its subdomains)"})
			return
		}
		if len(sites) > maxEmbedSites {
			c.JSON(http.StatusBadRequest, gin.H{"error": "up to 50 sites"})
			return
		}
	}
	if req.DrawioURL != nil {
		h.setSetting(keyDrawioURL, cleanDrawioURL(*req.DrawioURL))
	}
	if req.EmbedSites != nil {
		h.setSetting(keyEmbedSites, encodeList(sites))
		h.refreshEmbedSites()
	}
	if req.PageVersionsKept != nil {
		h.setSetting(keyVersionsKept, strconv.Itoa(*req.PageVersionsKept))
	}
	if req.AppName != nil {
		h.setSetting(keyAppName, *req.AppName)
	}
	if req.AccentColor != nil {
		h.setSetting(keyAccentColor, *req.AccentColor)
	}
	if req.LogoDataURL != nil {
		h.setSetting(keyLogoDataURL, *req.LogoDataURL)
	}
	if req.FaviconDataURL != nil {
		h.setSetting(keyFaviconDataURL, *req.FaviconDataURL)
	}
	if req.ShowAppName != nil {
		v := "true"
		if !*req.ShowAppName {
			v = "false"
		}
		h.setSetting(keyShowAppName, v)
	}
	if req.ShowLogo != nil {
		v := "true"
		if !*req.ShowLogo {
			v = "false"
		}
		h.setSetting(keyShowLogo, v)
	}
	if req.LoginMessage != nil {
		h.setSetting(keyLoginMessage, *req.LoginMessage)
	}
	if req.PrivacyPolicy != nil {
		h.setSetting(keyPrivacyPolicy, strings.TrimSpace(*req.PrivacyPolicy))
	}
	if req.Terms != nil {
		h.setSetting(keyTerms, strings.TrimSpace(*req.Terms))
	}
	if req.DeveloperThemesEnabled != nil {
		v := "false"
		if *req.DeveloperThemesEnabled {
			v = "true"
		}
		h.setSetting(keyDevThemesEnabled, v)
	}
	if req.DeveloperTheme != nil {
		h.setSetting(keyDevTheme, validDevTheme(*req.DeveloperTheme))
	}
	if req.DeveloperThemesPersonal != nil {
		v := "false"
		if *req.DeveloperThemesPersonal {
			v = "true"
		}
		h.setSetting(keyDevThemesPersonal, v)
	}
	if req.AssetSourceLogo != nil {
		h.setSetting(keyAssetSrcLogo, validAssetSource(*req.AssetSourceLogo))
	}
	if req.AssetSourceWordmark != nil {
		h.setSetting(keyAssetSrcWordmark, validAssetSource(*req.AssetSourceWordmark))
	}
	if req.AssetSourceFavicon != nil {
		h.setSetting(keyAssetSrcFavicon, validAssetSource(*req.AssetSourceFavicon))
	}
	if req.HolidayTheme != nil {
		h.setSetting(keyHolidayTheme, validHolidayTheme(*req.HolidayTheme))
	}
	if req.SeasonTheme != nil {
		h.setSetting(keySeasonTheme, validSeasonTheme(*req.SeasonTheme))
	}
	if req.HolidayThemesPersonal != nil {
		v := "false"
		if *req.HolidayThemesPersonal {
			v = "true"
		}
		h.setSetting(keyHolidaysPersonal, v)
	}
	if req.SeasonThemesPersonal != nil {
		v := "false"
		if *req.SeasonThemesPersonal {
			v = "true"
		}
		h.setSetting(keySeasonsPersonal, v)
	}
	h.recordCtx(c, "settings.update", "settings", "branding", gin.H{"changed": changes(req)})
	h.getBranding(c)
}

func (h *Handlers) loadSettings() map[string]string {
	var rows []models.Setting
	h.db.Find(&rows)
	m := make(map[string]string, len(rows))
	for _, r := range rows {
		m[r.Key] = r.Value
	}
	return m
}

func (h *Handlers) setSetting(key, value string) {
	h.db.Save(&models.Setting{Key: key, Value: value, UpdatedAt: time.Now()})
}

// ssoButton is a sign-in provider as the login page shows it.
type ssoButton struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}

func (h *Handlers) ssoButtons() []ssoButton {
	out := []ssoButton{}
	if h.oidc == nil {
		return out
	}
	for _, p := range h.oidc.Usable() {
		out = append(out, ssoButton{ID: p.ID, Name: p.Name, Kind: p.Kind})
	}
	return out
}

type legalResponse struct {
	AppName string `json:"app_name"`
	// Text is the owner's Markdown; "" for privacy means the built-in text
	// (the page shows it in the reader's language).
	Text string `json:"text"`
}

// getLegal returns the instance's privacy policy or terms of service (no
// sign-in: linked from the sign-in page, and given to Google for signing in).
//
//	@Summary	Get the privacy policy or terms of service
//	@Tags		settings
//	@Produce	json
//	@Param		doc	path		string	true	"privacy or terms"
//	@Success	200	{object}	legalResponse
//	@Failure	404	{object}	map[string]string
//	@Router		/legal/{doc} [get]
func (h *Handlers) getLegal(c *gin.Context) {
	m := h.loadSettings()
	appName := m[keyAppName]
	if appName == "" {
		appName = "Orbit"
	}
	switch c.Param("doc") {
	case "privacy":
		c.JSON(http.StatusOK, legalResponse{AppName: appName, Text: m[keyPrivacyPolicy]})
	case "terms":
		if strings.TrimSpace(m[keyTerms]) == "" {
			c.JSON(http.StatusNotFound, gin.H{"error": "this instance has no terms of service"})
			return
		}
		c.JSON(http.StatusOK, legalResponse{AppName: appName, Text: m[keyTerms]})
	default:
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
	}
}
