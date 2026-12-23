package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/gdgvda/cron"
	"github.com/gofrs/uuid/v5"
	"github.com/jmoiron/sqlx/types"
	koanfjson "github.com/knadh/koanf/parsers/json"
	"github.com/knadh/koanf/providers/rawbytes"
	"github.com/knadh/koanf/v2"
	"github.com/labstack/echo/v4"
	"github.com/nerd-zero/listnun/internal/auth"
	"github.com/nerd-zero/listnun/internal/cleanup"
	"github.com/nerd-zero/listnun/internal/messenger/email"
	"github.com/nerd-zero/listnun/models"
)

const pwdMask = "•"

type aboutHost struct {
	OS       string `json:"os"`
	Machine  string `json:"arch"`
	Hostname string `json:"hostname"`
} // @name AboutHost

type aboutSystem struct {
	NumCPU  int    `json:"num_cpu"`
	AllocMB uint64 `json:"memory_alloc_mb"`
	OSMB    uint64 `json:"memory_from_os_mb"`
} // @name AboutSystem

type about struct {
	Version   string         `json:"version"`
	Build     string         `json:"build"`
	GoVersion string         `json:"go_version"`
	GoArch    string         `json:"go_arch"`
	Database  types.JSONText `json:"database"`
	System    aboutSystem    `json:"system"`
	Host      aboutHost      `json:"host"`
} // @name About

var (
	reAlphaNum = regexp.MustCompile(`[^a-z0-9\-]`)
)

// GetSettings returns settings from the DB.
//
//	@ID				getSettings
//	@Summary		Get application settings
//	@Tags			settings
//	@Produce		json
//	@Success		200	{object}	models.Settings
//	@Failure		500	{object}	echo.HTTPError
//	@Router			/api/settings [get]
func (a *App) GetSettings(c echo.Context) error {
	s, err := a.core.GetSettings(c.Request().Context(), tenantID(c))
	if err != nil {
		return err
	}

	// Empty out passwords. Platform-managed SMTP servers go out as their
	// names only: their usernames are credentials too.
	if s.SMTPManaged() {
		s.SMTP = s.ManagedSMTPView()
	}
	for i := range s.SMTP {
		s.SMTP[i].Password = strings.Repeat(pwdMask, utf8.RuneCountInString(s.SMTP[i].Password))
	}
	for i := range s.BounceBoxes {
		s.BounceBoxes[i].Password = strings.Repeat(pwdMask, utf8.RuneCountInString(s.BounceBoxes[i].Password))
	}
	for i := range s.Messengers {
		s.Messengers[i].Password = strings.Repeat(pwdMask, utf8.RuneCountInString(s.Messengers[i].Password))
	}

	s.Scrub.APIKey = strings.Repeat(pwdMask, utf8.RuneCountInString(s.Scrub.APIKey))
	s.UploadS3AwsSecretAccessKey = strings.Repeat(pwdMask, utf8.RuneCountInString(s.UploadS3AwsSecretAccessKey))
	s.SendgridKey = strings.Repeat(pwdMask, utf8.RuneCountInString(s.SendgridKey))
	s.BounceAzure.SharedSecret = strings.Repeat(pwdMask, utf8.RuneCountInString(s.BounceAzure.SharedSecret))
	s.BouncePostmark.Password = strings.Repeat(pwdMask, utf8.RuneCountInString(s.BouncePostmark.Password))
	s.BounceForwardEmail.Key = strings.Repeat(pwdMask, utf8.RuneCountInString(s.BounceForwardEmail.Key))
	s.BounceLettermint.Key = strings.Repeat(pwdMask, utf8.RuneCountInString(s.BounceLettermint.Key))
	s.SecurityCaptcha.HCaptcha.Secret = strings.Repeat(pwdMask, utf8.RuneCountInString(s.SecurityCaptcha.HCaptcha.Secret))
	s.SecurityCaptcha.Turnstile.Secret = strings.Repeat(pwdMask, utf8.RuneCountInString(s.SecurityCaptcha.Turnstile.Secret))
	s.OIDC.ClientSecret = strings.Repeat(pwdMask, utf8.RuneCountInString(s.OIDC.ClientSecret))

	return c.JSON(http.StatusOK, okResp{s})
}

// UpdateSettings updates and saves settings to the DB.
//
//	@ID				updateSettings
//	@Summary		Update application settings
//	@Tags			settings
//	@Accept			json
//	@Produce		json
//	@Param			body	body		models.Settings	true	"Settings payload"
//	@Success		200
//	@Failure		400		{object}	echo.HTTPError
//	@Failure		500		{object}	echo.HTTPError
//	@Router			/api/settings [put]
func (a *App) UpdateSettings(c echo.Context) error {
	// Unmarshal and marshal the fields once to sanitize the settings blob.
	var set models.Settings
	if err := c.Bind(&set); err != nil {
		return err
	}

	// Get the existing settings.
	cur, err := a.core.GetSettings(c.Request().Context(), tenantID(c))
	if err != nil {
		return err
	}

	// Platform-managed SMTP can't be changed here: whatever came in, the
	// stored servers stay (core.UpdateSettings enforces this too).
	if cur.SMTPManaged() {
		set.SMTP = cur.SMTP
	}

	// Validate and sanitize postback Messenger names along with SMTP names
	// (where each SMTP is also considered as a standalone messenger).
	// Duplicates are disallowed and "email" is a reserved name.
	names := map[string]bool{emailMsgr: true}

	// There should be at least one SMTP block that's enabled.
	has := false
	for i, s := range set.SMTP {
		if s.Enabled {
			has = true
		}

		// Sanitize and normalize the SMTP server name.
		name := reAlphaNum.ReplaceAllString(strings.ToLower(strings.TrimSpace(s.Name)), "-")
		if name != "" {
			if !strings.HasPrefix(name, "email-") {
				name = "email-" + name
			}

			if _, ok := names[name]; ok {
				return echo.NewHTTPError(http.StatusBadRequest,
					a.i18n.Ts("settings.duplicateMessengerName", "name", name))
			}

			names[name] = true
		}
		set.SMTP[i].Name = name

		// Assign a UUID. The frontend only sends a password when the user explicitly
		// changes the password. In other cases, the existing password in the DB
		// is copied while updating the settings and the UUID is used to match
		// the incoming array of SMTP blocks with the array in the DB.
		if s.UUID == "" {
			set.SMTP[i].UUID = uuid.Must(uuid.NewV4()).String()
		}

		// Ensure the HOST is trimmed of any whitespace.
		// This is a common mistake when copy-pasting SMTP settings.
		set.SMTP[i].Host = strings.TrimSpace(s.Host)

		// If there's no password coming in from the frontend, copy the existing
		// password by matching the UUID.
		if s.Password == "" {
			for _, c := range cur.SMTP {
				if s.UUID == c.UUID {
					set.SMTP[i].Password = c.Password
				}
			}
		}
	}
	if !has {
		return echo.NewHTTPError(http.StatusBadRequest, a.i18n.T("settings.errorNoSMTP"))
	}

	// Normalize `from_addresses``. Values are either an e-mail address
	// or an FQDN. Duplicate domains across server blocks are allowed
	// (they get round-robin'd while sending).
	for i, s := range set.SMTP {
		if !s.Enabled {
			continue
		}

		addrs := make([]string, 0, len(s.FromAddresses))
		for _, addr := range s.FromAddresses {
			if k := email.NormalizeAddr(addr); k != "" {
				addrs = append(addrs, k)
			}
		}
		set.SMTP[i].FromAddresses = addrs
	}

	set.AppRootURL, err = settingsRootURL(cur.AppRootURL, set.AppRootURL, a.cfg.MultiTenancyEnabled)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest,
			a.i18n.Ts("globals.messages.invalidFields", "name", a.i18n.T("settings.general.rootURL")))
	}

	set.OptinEmail, err = set.OptinEmail.Normalize()
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, a.i18n.T("globals.messages.invalidData")+": opt-in email: "+err.Error())
	}

	// Bounce boxes.
	for i, s := range set.BounceBoxes {
		// Assign a UUID. The frontend only sends a password when the user explicitly
		// changes the password. In other cases, the existing password in the DB
		// is copied while updating the settings and the UUID is used to match
		// the incoming array of blocks with the array in the DB.
		if s.UUID == "" {
			set.BounceBoxes[i].UUID = uuid.Must(uuid.NewV4()).String()
		}

		// Ensure the HOST is trimmed of any whitespace.
		// This is a common mistake when copy-pasting SMTP settings.
		set.BounceBoxes[i].Host = strings.TrimSpace(s.Host)

		if d, _ := time.ParseDuration(s.ScanInterval); d.Minutes() < 1 {
			return echo.NewHTTPError(http.StatusBadRequest, a.i18n.T("settings.bounces.invalidScanInterval"))
		}

		// If there's no password coming in from the frontend, copy the existing
		// password by matching the UUID.
		if s.Password == "" {
			for _, c := range cur.BounceBoxes {
				if s.UUID == c.UUID {
					set.BounceBoxes[i].Password = c.Password
				}
			}
		}
	}

	for i, m := range set.Messengers {
		// UUID to keep track of password changes similar to the SMTP logic above.
		if m.UUID == "" {
			set.Messengers[i].UUID = uuid.Must(uuid.NewV4()).String()
		}

		if m.Password == "" {
			for _, c := range cur.Messengers {
				if m.UUID == c.UUID {
					set.Messengers[i].Password = c.Password
				}
			}
		}

		name := reAlphaNum.ReplaceAllString(strings.ToLower(m.Name), "")
		if _, ok := names[name]; ok {
			return echo.NewHTTPError(http.StatusBadRequest,
				a.i18n.Ts("settings.duplicateMessengerName", "name", name))
		}
		if len(name) == 0 {
			return echo.NewHTTPError(http.StatusBadRequest, a.i18n.T("settings.invalidMessengerName"))
		}

		set.Messengers[i].Name = name
		names[name] = true
	}

	// Scrub API key — preserve if masked or empty.
	if set.Scrub.APIKey == "" || strings.Contains(set.Scrub.APIKey, pwdMask) {
		set.Scrub.APIKey = cur.Scrub.APIKey
	}
	if set.Scrub.Enabled && set.Scrub.URL != "" {
		if u, err := url.ParseRequestURI(set.Scrub.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") {
			return echo.NewHTTPError(http.StatusBadRequest,
				a.i18n.Ts("globals.messages.invalidData")+": invalid Scrub URL")
		}
	}

	// S3 password?
	if set.UploadS3AwsSecretAccessKey == "" {
		set.UploadS3AwsSecretAccessKey = cur.UploadS3AwsSecretAccessKey
	}
	if set.SendgridKey == "" {
		set.SendgridKey = cur.SendgridKey
	}
	if set.BounceAzure.SharedSecret == "" {
		set.BounceAzure.SharedSecret = cur.BounceAzure.SharedSecret
	}
	if set.BouncePostmark.Password == "" {
		set.BouncePostmark.Password = cur.BouncePostmark.Password
	}
	if set.BounceForwardEmail.Key == "" {
		set.BounceForwardEmail.Key = cur.BounceForwardEmail.Key
	}
	if set.BounceLettermint.Key == "" {
		set.BounceLettermint.Key = cur.BounceLettermint.Key
	}
	if set.SecurityCaptcha.HCaptcha.Secret == "" {
		set.SecurityCaptcha.HCaptcha.Secret = cur.SecurityCaptcha.HCaptcha.Secret
	}
	if set.SecurityCaptcha.Turnstile.Secret == "" {
		set.SecurityCaptcha.Turnstile.Secret = cur.SecurityCaptcha.Turnstile.Secret
	}

	// Turnstile without its keys would reject every form and, with the
	// sign-in captcha on, lock everyone out.
	if t := set.SecurityCaptcha.Turnstile; t.Enabled && (strings.TrimSpace(t.Key) == "" || strings.TrimSpace(t.Secret) == "") {
		return echo.NewHTTPError(http.StatusBadRequest,
			a.i18n.Ts("globals.messages.invalidFields", "name", "Turnstile key/secret"))
	}
	if set.OIDC.ClientSecret == "" {
		set.OIDC.ClientSecret = cur.OIDC.ClientSecret
	}

	// OIDC user auto-creation is enabled. Validate.
	if set.OIDC.AutoCreateUsers {
		if set.OIDC.DefaultUserRoleID.Int < 1 {
			return echo.NewHTTPError(http.StatusBadRequest,
				a.i18n.Ts("globals.messages.invalidFields", "name", a.i18n.T("settings.security.OIDCDefaultRole")))
		}
	}

	for n, v := range set.UploadExtensions {
		set.UploadExtensions[n] = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(v), "."))
	}

	// Domain blocklist / allowlist.
	doms := make([]string, 0, len(set.DomainBlocklist))
	for _, d := range set.DomainBlocklist {
		if d = strings.TrimSpace(strings.ToLower(d)); d != "" {
			doms = append(doms, d)
		}
	}
	set.DomainBlocklist = doms

	doms = make([]string, 0, len(set.DomainAllowlist))
	for _, d := range set.DomainAllowlist {
		if d = strings.TrimSpace(strings.ToLower(d)); d != "" {
			doms = append(doms, d)
		}
	}
	set.DomainAllowlist = doms

	// Validate and clean trusted URLs.
	urls := make([]string, 0, len(set.SecurityTrustedURLs))
	for _, d := range set.SecurityTrustedURLs {
		if d = strings.TrimSpace(d); d != "" {
			if d == "*" {
				urls = append(urls, d)
				continue
			}

			// Parse and validate the URL.
			u, err := url.Parse(d)
			if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
				return echo.NewHTTPError(http.StatusBadRequest,
					a.i18n.Ts("globals.messages.invalidData")+": invalid trusted URL: "+d)
			}
			urls = append(urls, d)
		}
	}
	set.SecurityTrustedURLs = urls

	if err := validateCleanup(set.InactiveCleanup); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, a.i18n.Ts("globals.messages.invalidData")+": inactive cleanup: "+err.Error())
	}

	// Validate slow query caching cron.
	if set.CacheSlowQueries {
		if _, err := cron.ParseStandard(set.CacheSlowQueriesInterval); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, a.i18n.Ts("globals.messages.invalidData")+": slow query cron: "+err.Error())
		}
	}

	// Update the settings in the DB.
	if err := a.core.UpdateSettings(c.Request().Context(), tenantID(c), set); err != nil {
		return err
	}

	// The two-step verification requirement may have changed.
	a.twofa.forget(tenantID(c))
	a.core.LogActivity(tenantID(c), models.ActivityInfo, "settings", fmt.Sprintf("settings saved by %s", auth.GetUser(c).Username))

	// SMTP/upload/OIDC settings can be applied by invalidating that
	// tenant's cached resolver (cmd/tenant_messenger.go, cmd/tenant_media.go,
	// internal/auth's OIDC cache) instead of the full-process restart every
	// other settings group still needs - a full restart affects every
	// tenant on the process, not just the one saving.
	// Invalidated even when a restart follows: with campaigns running the
	// restart is put off, and these groups shouldn't wait for it.
	changes := diffSettingsGroups(cur, set)
	a.invalidateTenantCaches(tenantID(c), changes)
	if changes.other {
		return a.handleSettingsRestart(c)
	}

	return c.JSON(http.StatusOK, okResp{true})
}

// errInvalidRootURL means a root URL isn't an absolute http(s) address.
var errInvalidRootURL = errors.New("invalid root URL")

// settingsRootURL returns the root URL to store when a settings save asks
// for next. With multi-tenancy the platform sets it from the workspace's
// address, so cur stays. A value that isn't changing isn't checked, so an
// old invalid one doesn't block saving everything else.
func settingsRootURL(cur, next string, multiTenant bool) (string, error) {
	if multiTenant || next == cur {
		return cur, nil
	}
	return parseRootURL(next)
}

// parseRootURL checks that s is an absolute http(s) URL links can be built
// on, and returns it without surrounding space or a trailing slash.
func parseRootURL(s string) (string, error) {
	s = strings.TrimRight(strings.TrimSpace(s), "/")
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" ||
		u.User != nil || strings.ContainsAny(s, "?#") {
		return "", errInvalidRootURL
	}
	return s, nil
}

// smtpEnabled is the part of an SMTP server setting UpdateSettingsByKey checks.
type smtpEnabled struct {
	Enabled bool `json:"enabled"`
}

// UpdateSettingsByKey updates a single setting key-value in the DB.
//
//	@ID				updateSettingByKey
//	@Summary		Update a single setting by key
//	@Tags			settings
//	@Accept			json
//	@Produce		json
//	@Param			key		path		string			true	"Setting key"
//	@Param			body	body		interface{}		true	"Value (raw JSON)"
//	@Success		200
//	@Failure		400		{object}	echo.HTTPError
//	@Router			/api/settings/{key} [put]
func (a *App) UpdateSettingsByKey(c echo.Context) error {
	key := c.Param("key")
	if key == "" {
		return echo.NewHTTPError(http.StatusBadRequest, a.i18n.T("globals.messages.invalidData"))
	}

	// Read the raw JSON body as the value.
	var b json.RawMessage
	if err := c.Bind(&b); err != nil {
		return err
	}

	// The full settings save requires an enabled SMTP server; without one
	// nothing can send, so saving the key on its own does too.
	if key == "smtp" {
		var servers []smtpEnabled
		if err := json.Unmarshal(b, &servers); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, a.i18n.T("globals.messages.invalidData"))
		}
		if !slices.ContainsFunc(servers, func(s smtpEnabled) bool { return s.Enabled }) {
			return echo.NewHTTPError(http.StatusBadRequest, a.i18n.T("settings.errorNoSMTP"))
		}
	}

	if key == "app.root_url" {
		if a.cfg.MultiTenancyEnabled {
			return echo.NewHTTPError(http.StatusForbidden, a.i18n.T("settings.general.rootURLManaged"))
		}
		var v string
		if err := json.Unmarshal(b, &v); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, a.i18n.T("globals.messages.invalidData"))
		}
		v, err := parseRootURL(v)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest,
				a.i18n.Ts("globals.messages.invalidFields", "name", a.i18n.T("settings.general.rootURL")))
		}
		if b, err = json.Marshal(v); err != nil {
			return err
		}
	}

	if key == "app.optin_email" {
		var o models.OptinEmail
		if err := json.Unmarshal(b, &o); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, a.i18n.T("globals.messages.invalidData"))
		}
		o, err := o.Normalize()
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, a.i18n.T("globals.messages.invalidData")+": opt-in email: "+err.Error())
		}
		if b, err = json.Marshal(o); err != nil {
			return err
		}
	}

	if key == "inactive_cleanup" {
		var ic cleanup.Settings
		if err := json.Unmarshal(b, &ic); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, a.i18n.T("globals.messages.invalidData"))
		}
		if err := validateCleanup(ic); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, a.i18n.Ts("globals.messages.invalidData")+": inactive cleanup: "+err.Error())
		}
	}

	// Update the value in the DB.
	if err := a.core.UpdateSettingsByKey(c.Request().Context(), tenantID(c), key, b); err != nil {
		return err
	}

	// Every settings row is keyed by one of models.Settings' top-level JSON
	// tags (schema.sql's `settings` seed rows, one row per key) - so the
	// key alone says which per-tenant cache to invalidate, same groups as
	// diffSettingsGroups. Anything outside those still needs the full
	// restart.
	a.twofa.forget(tenantID(c))
	a.core.LogActivity(tenantID(c), models.ActivityInfo, "settings", fmt.Sprintf("%s changed by %s", key, auth.GetUser(c).Username))
	switch {
	case key == "smtp":
		a.tenantMsgrs.Invalidate(tenantID(c))
	case strings.HasPrefix(key, "upload."):
		a.media.Invalidate(tenantID(c))
	case key == "security.oidc":
		a.auth.InvalidateOIDC(tenantID(c))
	case key == "privacy.disable_tracking" || key == "privacy.individual_tracking":
		a.tracking.invalidate(tenantID(c))
	case key == "inactive_cleanup":
		// Read fresh by the scheduler on every tick.
	case key == "app.optin_email":
		// Read fresh for every e-mail.
	default:
		return a.handleSettingsRestart(c)
	}

	return c.JSON(http.StatusOK, okResp{true})
}

// tenantCacheChanges describes which process-lifetime per-tenant caches
// (cmd/tenant_messenger.go, cmd/tenant_media.go, internal/auth's OIDC
// cache, cmd/tenant_tracking.go) are stale after a settings save, and
// whether anything outside those groups also changed.
type tenantCacheChanges struct {
	smtp     bool
	media    bool
	oidc     bool
	tracking bool
	other    bool
}

// withoutTenantCachedGroups zeroes out the SMTP/upload/OIDC/tracking fields so the
// remainder can be compared to detect changes outside those groups.
func withoutTenantCachedGroups(s models.Settings) models.Settings {
	var zero models.Settings
	s.SMTP = nil
	s.OIDC = zero.OIDC
	s.UploadProvider = ""
	s.UploadExtensions = nil
	s.UploadFilesystemUploadPath = ""
	s.UploadFilesystemUploadURI = ""
	s.UploadS3URL = ""
	s.UploadS3PublicURL = ""
	s.UploadS3AwsAccessKeyID = ""
	s.UploadS3AwsDefaultRegion = ""
	s.UploadS3AwsSecretAccessKey = ""
	s.UploadS3Bucket = ""
	s.UploadS3BucketDomain = ""
	s.UploadS3BucketPath = ""
	s.UploadS3BucketType = ""
	s.UploadS3Expiry = ""
	s.PrivacyDisableTracking = false
	s.PrivacyIndividualTracking = false
	// The cleanup scheduler reads settings on every tick, so no restart.
	s.InactiveCleanup = zero.InactiveCleanup
	// Read fresh for every opt-in e-mail.
	s.OptinEmail = zero.OptinEmail
	return s
}

// diffSettingsGroups compares settings before and after a save to work out
// which per-tenant caches need invalidating. "other" is deliberately a
// diff of everything *except* the three known groups (rather than a list
// of every other field) so that any field added to models.Settings in the
// future safely falls into "other" (triggering the existing full-restart
// fallback) instead of silently being ignored by this optimization.
func diffSettingsGroups(cur, set models.Settings) tenantCacheChanges {
	return tenantCacheChanges{
		smtp: !reflect.DeepEqual(cur.SMTP, set.SMTP),
		media: cur.UploadProvider != set.UploadProvider ||
			!reflect.DeepEqual(cur.UploadExtensions, set.UploadExtensions) ||
			cur.UploadFilesystemUploadPath != set.UploadFilesystemUploadPath ||
			cur.UploadFilesystemUploadURI != set.UploadFilesystemUploadURI ||
			cur.UploadS3URL != set.UploadS3URL ||
			cur.UploadS3PublicURL != set.UploadS3PublicURL ||
			cur.UploadS3AwsAccessKeyID != set.UploadS3AwsAccessKeyID ||
			cur.UploadS3AwsDefaultRegion != set.UploadS3AwsDefaultRegion ||
			cur.UploadS3AwsSecretAccessKey != set.UploadS3AwsSecretAccessKey ||
			cur.UploadS3Bucket != set.UploadS3Bucket ||
			cur.UploadS3BucketDomain != set.UploadS3BucketDomain ||
			cur.UploadS3BucketPath != set.UploadS3BucketPath ||
			cur.UploadS3BucketType != set.UploadS3BucketType ||
			cur.UploadS3Expiry != set.UploadS3Expiry,
		oidc: !reflect.DeepEqual(cur.OIDC, set.OIDC),
		tracking: cur.PrivacyDisableTracking != set.PrivacyDisableTracking ||
			cur.PrivacyIndividualTracking != set.PrivacyIndividualTracking,
		other: !reflect.DeepEqual(withoutTenantCachedGroups(cur), withoutTenantCachedGroups(set)),
	}
}

// invalidateTenantCaches evicts the given tenant's cached SMTP messengers,
// media store, and/or OIDC config so the next request rebuilds them from
// this tenant's just-saved settings, in place of the full-process restart
// handleSettingsRestart still uses for changes outside these groups.
func (a *App) invalidateTenantCaches(tenantID int, c tenantCacheChanges) {
	if c.smtp {
		a.tenantMsgrs.Invalidate(tenantID)
	}
	if c.media {
		a.media.Invalidate(tenantID)
	}
	if c.oidc {
		a.auth.InvalidateOIDC(tenantID)
	}
	if c.tracking {
		a.tracking.invalidate(tenantID)
	}
}

// handleSettingsRestart checks for running campaigns and either triggers an
// immediate app restart or marks the app as needing a restart.
func (a *App) handleSettingsRestart(c echo.Context) error {
	// If there are any active campaigns, don't do an auto reload and
	// warn the user on the frontend.
	if a.manager.HasRunningCampaigns() {
		a.Lock()
		a.needsRestart = true
		a.Unlock()

		return c.JSON(http.StatusOK, okResp{struct {
			NeedsRestart bool `json:"needs_restart"`
		}{true}})
	}

	// No running campaigns. Reload the app.
	go func() {
		<-time.After(time.Millisecond * 500)
		a.chReload <- syscall.SIGHUP
	}()

	return c.JSON(http.StatusOK, okResp{true})
}

// TestSMTPSettings tests an SMTP server connection by sending a test e-mail.
//
//	@ID				testSmtpSettings
//	@Summary		Test SMTP settings
//	@Tags			settings
//	@Accept			json
//	@Produce		json
//	@Param			body	body		interface{}		true	"SMTP config with target email"
//	@Success		200		{array}		string
//	@Failure		400		{object}	echo.HTTPError
//	@Failure		500		{object}	echo.HTTPError
//	@Router			/api/settings/smtp/test [post]
func (a *App) TestSMTPSettings(c echo.Context) error {
	// A workspace whose SMTP the platform manages can't test servers of
	// its own either.
	cur, err := a.core.GetSettings(c.Request().Context(), tenantID(c))
	if err != nil {
		return err
	}
	if cur.SMTPManaged() {
		return echo.NewHTTPError(http.StatusForbidden, a.i18n.T("settings.smtp.managedByPlatform"))
	}

	// Copy the raw JSON post body.
	reqBody, err := io.ReadAll(c.Request().Body)
	if err != nil {
		a.log.Printf("error reading SMTP test: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, a.i18n.Ts("globals.messages.internalError"))
	}

	// Load the JSON into koanf to parse SMTP settings properly including timestrings.
	ko := koanf.New(".")
	if err := ko.Load(rawbytes.Provider(reqBody), koanfjson.Parser()); err != nil {
		a.log.Printf("error unmarshalling SMTP test request: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, a.i18n.Ts("globals.messages.internalError"))
	}

	req := email.Server{}
	if err := ko.UnmarshalWithConf("", &req, koanf.UnmarshalConf{Tag: "json"}); err != nil {
		a.log.Printf("error scanning SMTP test request: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, a.i18n.Ts("globals.messages.internalError"))
	}

	to := ko.String("email")
	if to == "" {
		return echo.NewHTTPError(http.StatusBadRequest, a.i18n.Ts("globals.messages.missingFields", "name", "email"))
	}

	// Initialize a new SMTP pool.
	req.MaxConns = 1
	req.IdleTimeout = time.Second * 2
	req.PoolWaitTimeout = time.Second * 2
	msgr, err := email.New("", req)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest,
			a.i18n.Ts("globals.messages.errorCreating", "name", "SMTP", "error", err.Error()))
	}

	// Render the test email template body, with the workspace's logo.
	w := a.sysMail.workspace(c.Request().Context(), tenantID(c))
	_, body, err := render(w, a.i18n.T("settings.smtp.testConnection"), "smtp-test", nil)
	if err != nil {
		a.log.Printf("%v", err)
		return err
	}

	m := models.Message{}
	m.From = w.From
	m.To = []string{to}
	m.Subject = a.i18n.T("settings.smtp.testConnection")
	m.Body = body
	if err := msgr.Push(m); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	// The log is the whole process's, every tenant's lines included, so
	// none of it goes back to a tenant. The response keeps its shape.
	return c.JSON(http.StatusOK, okResp{[]string{}})
}

// TestScrubSettings verifies that the Scrub URL and API key are reachable.
//
//	@ID				testScrubSettings
//	@Summary		Test Scrub integration settings
//	@Tags			settings
//	@Accept			json
//	@Produce		json
//	@Param			body	body		interface{}		true	"Scrub URL and API key"
//	@Success		200
//	@Failure		400		{object}	echo.HTTPError
//	@Router			/api/settings/scrub/test [post]
func (a *App) TestScrubSettings(c echo.Context) error {
	var req struct {
		URL    string `json:"url"`
		APIKey string `json:"api_key"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, a.i18n.T("globals.messages.invalidData"))
	}

	req.URL = strings.TrimRight(strings.TrimSpace(req.URL), "/")
	if req.URL == "" || req.APIKey == "" {
		return echo.NewHTTPError(http.StatusBadRequest,
			a.i18n.Ts("globals.messages.missingFields", "name", "url / api_key"))
	}

	// Use the current stored key if the UI sent back a masked placeholder.
	if strings.Contains(req.APIKey, pwdMask) {
		s, err := a.core.GetSettings(c.Request().Context(), tenantID(c))
		if err != nil {
			return err
		}
		req.APIKey = s.Scrub.APIKey
	}

	httpReq, err := http.NewRequestWithContext(c.Request().Context(), http.MethodGet, req.URL+"/usage/daily", nil)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest,
			a.i18n.Ts("globals.messages.errorCreating", "name", "request", "error", err.Error()))
	}
	httpReq.Header.Set("X-API-Key", req.APIKey)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest,
			a.i18n.Ts("globals.messages.errorFetching", "name", "Scrub", "error", err.Error()))
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return echo.NewHTTPError(http.StatusBadRequest, a.i18n.T("settings.scrub.invalidKey"))
	}
	if resp.StatusCode >= 400 {
		return echo.NewHTTPError(http.StatusBadRequest,
			a.i18n.Ts("globals.messages.errorFetching", "name", "Scrub", "error", resp.Status))
	}

	return c.JSON(http.StatusOK, okResp{true})
}

// GetScrubListStatus returns every list's Scrub validation status --
// whether an active list-validate job is running (active_job_request_id,
// really a scrub_validation_jobs id) and, once one has finished, the
// last result (last_result). Both are local now (lists.scrub_last_*
// columns, scrub_validation_jobs), not proxied from Scrub -- see
// cmd/scrub_batch.go's submitScrubListValidation/reconcileScrubJob, which
// replaced this handler's old GET /v1/integrations/{id}/lists proxy.
//
//	@ID			getScrubListStatus
//	@Summary	Get Scrub list validation status
//	@Tags		settings
//	@Produce	json
//	@Success	200	{object}	object
//	@Failure	400	{object}	echo.HTTPError
//	@Router		/api/lists/scrub [get]
func (a *App) GetScrubListStatus(c echo.Context) error {
	tID := tenantID(c)

	s, err := a.core.GetSettings(c.Request().Context(), tID)
	if err != nil {
		return err
	}
	if !s.Scrub.Enabled || s.Scrub.URL == "" || s.Scrub.APIKey == "" || s.Scrub.IntegrationID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, a.i18n.T("settings.scrub.notConfigured"))
	}

	var statuses []models.ListScrubStatus
	if err := a.queries.GetListScrubStatus.Select(&statuses, tID); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError,
			a.i18n.Ts("globals.messages.errorFetching", "name", "{globals.terms.lists}", "error", err.Error()))
	}

	var jobs []models.ScrubValidationJob
	if err := a.queries.GetActiveScrubJobsForTenant.Select(&jobs, tID); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError,
			a.i18n.Ts("globals.messages.errorFetching", "name", "Scrub", "error", err.Error()))
	}
	activeJobByList := make(map[int]string, len(jobs))
	for _, j := range jobs {
		for _, id := range j.ListIDs {
			activeJobByList[int(id)] = j.JobID
		}
	}

	type lastResult struct {
		CompletedAt  time.Time `json:"completed_at"`
		ValidCount   int       `json:"valid_count"`
		InvalidCount int       `json:"invalid_count"`
	}
	type listStatus struct {
		ID                 int         `json:"id"`
		ActiveJobRequestID string      `json:"active_job_request_id,omitempty"`
		LastResult         *lastResult `json:"last_result,omitempty"`
	}

	out := make([]listStatus, 0, len(statuses))
	for _, st := range statuses {
		ls := listStatus{ID: st.ID, ActiveJobRequestID: activeJobByList[st.ID]}
		if st.ScrubLastValidatedAt.Valid {
			ls.LastResult = &lastResult{
				CompletedAt:  st.ScrubLastValidatedAt.Time,
				ValidCount:   st.ScrubLastValidCount.Int,
				InvalidCount: st.ScrubLastInvalidCount.Int,
			}
		}
		out = append(out, ls)
	}

	return c.JSON(http.StatusOK, okResp{out})
}

// ScrubList triggers a Scrub email validation job on a subscriber list --
// fetches the list's own subscriber emails (everyone except those already
// unsubscribed from it) and submits them directly via
// submitScrubListValidation, the same async batch pipeline CSV import
// uses, chunked as needed for lists over Scrub's 30,000-email cap. This
// replaced the old call into Scrub's own list-sync endpoint (which
// required Scrub to call back into listnun using per-tenant reverse
// credentials) since that path was unreliable in production.
//
//	@ID			scrubList
//	@Summary	Trigger Scrub validation on a list
//	@Tags		settings
//	@Produce	json
//	@Param		id	path	int	true	"List ID"
//	@Success	200	{object}	object
//	@Failure	400	{object}	echo.HTTPError
//	@Router		/api/lists/{id}/scrub [post]
func (a *App) ScrubList(c echo.Context) error {
	id := getID(c)
	tID := tenantID(c)
	ctx := c.Request().Context()

	s, err := a.core.GetSettings(ctx, tID)
	if err != nil {
		return err
	}
	if !s.Scrub.Enabled || s.Scrub.URL == "" || s.Scrub.APIKey == "" || s.Scrub.IntegrationID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, a.i18n.T("settings.scrub.notConfigured"))
	}
	if strings.TrimRight(strings.TrimSpace(s.AppRootURL), "/") == "" {
		return echo.NewHTTPError(http.StatusBadRequest, a.i18n.T("settings.scrub.notConfigured"))
	}

	var active models.ScrubValidationJob
	if err := a.queries.GetActiveScrubJobForList.Get(&active, tID, id); err == nil {
		return echo.NewHTTPError(http.StatusBadRequest, a.i18n.T("settings.scrub.tooManyJobs"))
	} else if !errors.Is(err, sql.ErrNoRows) {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	var emails []string
	if err := a.queries.GetListSubscriberEmails.Select(&emails, id, tID); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError,
			a.i18n.Ts("globals.messages.errorFetching", "name", "{globals.terms.subscribers}", "error", err.Error()))
	}
	if len(emails) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, a.i18n.T("settings.scrub.noSubscribers"))
	}

	jobID, err := submitScrubListValidation(ctx, a.queries, tID, s, []int{id}, emails)
	if err != nil {
		a.log.Printf("error submitting scrub list validation (list %d, tenant %d): %v", id, tID, err)
		return echo.NewHTTPError(http.StatusBadGateway,
			a.i18n.Ts("globals.messages.errorFetching", "name", "Scrub", "error", err.Error()))
	}

	// Scrub gives no synchronous signal back beyond this handler's own
	// successful submission -- this is the hook point, so pause inline
	// right after.
	pauseCampaignsForRiskySubscriberWith(ctx, a.core, a.manager, tID, []int{id}, "scrub_job_started")

	return c.JSON(http.StatusOK, okResp{map[string]string{"job_id": jobID, "request_id": jobID}})
}

// GetScrubListProgress returns how many subscribers have been validated
// so far for a running list-validate job (request_id is really a
// scrub_validation_jobs id ScrubList returned). Distinct from
// GetScrubListStatus's last_result, which only appears once a job
// finishes; the frontend polls this one while a job is still running
// (activeJobRequestId set). Local now (scrub_validation_jobs), not
// proxied from Scrub -- see this file's ScrubList doc comment.
//
//	@ID			getScrubListProgress
//	@Summary	Get progress for a running Scrub validation job
//	@Tags		settings
//	@Produce	json
//	@Param		id			path		int		true	"List ID"
//	@Param		request_id	path		string	true	"Validation job request ID (from ScrubList's response)"
//	@Success	200	{object}	object
//	@Failure	400	{object}	echo.HTTPError
//	@Router		/api/lists/{id}/scrub/progress/{request_id} [get]
func (a *App) GetScrubListProgress(c echo.Context) error {
	id := getID(c)
	requestID := c.Param("request_id")
	tID := tenantID(c)

	var job models.ScrubValidationJob
	if err := a.queries.GetScrubValidationJob.Get(&job, requestID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return echo.NewHTTPError(http.StatusNotFound, "job not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if job.TenantID != tID {
		return echo.NewHTTPError(http.StatusNotFound, "job not found")
	}
	found := false
	for _, lid := range job.ListIDs {
		if int(lid) == id {
			found = true
			break
		}
	}
	if !found {
		return echo.NewHTTPError(http.StatusNotFound, "job not found")
	}

	return c.JSON(http.StatusOK, okResp{map[string]int{"validated": job.ValidatedCount}})
}

// GetScrubHistory proxies Scrub's GET /v1/history for this tenant's
// integration -- the actual per-email validation log, distinct from
// GetScrubListStatus's per-list job/last-result summary above. Scrub's
// history API has no per-list filter, so this is the tenant's whole
// integration-wide log; invalid_only/limit/cursor pass straight through
// to page it.
//
//	@ID			getScrubHistory
//	@Summary	Get Scrub validation history
//	@Tags		settings
//	@Produce	json
//	@Param		invalid_only	query		bool	false	"Only return invalid results"
//	@Param		limit			query		int		false	"Page size"
//	@Param		cursor			query		string	false	"Continue a previous page's next_cursor"
//	@Success	200	{object}	object
//	@Failure	400	{object}	echo.HTTPError
//	@Router		/api/lists/scrub/history [get]
func (a *App) GetScrubHistory(c echo.Context) error {
	s, err := a.core.GetSettings(c.Request().Context(), tenantID(c))
	if err != nil {
		return err
	}
	if !s.Scrub.Enabled || s.Scrub.URL == "" || s.Scrub.APIKey == "" || s.Scrub.IntegrationID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, a.i18n.T("settings.scrub.notConfigured"))
	}

	q := url.Values{}
	q.Set("integration_id", s.Scrub.IntegrationID)
	if v := c.QueryParam("invalid_only"); v != "" {
		q.Set("invalid_only", v)
	}
	if v := c.QueryParam("limit"); v != "" {
		q.Set("limit", v)
	}
	if v := c.QueryParam("cursor"); v != "" {
		q.Set("cursor", v)
	}

	scrubURL := strings.TrimRight(strings.TrimSpace(s.Scrub.URL), "/")
	apiURL := fmt.Sprintf("%s/v1/history?%s", scrubURL, q.Encode())
	httpReq, err := http.NewRequestWithContext(c.Request().Context(), http.MethodGet, apiURL, nil)
	if err != nil {
		return err
	}
	httpReq.Header.Set("X-API-Key", s.Scrub.APIKey)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadGateway,
			a.i18n.Ts("globals.messages.errorFetching", "name", "Scrub", "error", err.Error()))
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return echo.NewHTTPError(http.StatusBadGateway,
			a.i18n.Ts("globals.messages.errorFetching", "name", "Scrub", "error", resp.Status))
	}

	var out interface{}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, okResp{out})
}

// GetAboutInfo returns version, build, system, and host information about the app.
//
//	@ID				getAboutInfo
//	@Summary		Get application info
//	@Tags			settings
//	@Produce		json
//	@Success		200	{object}	about
//	@Router			/api/about [get]
func (a *App) GetAboutInfo(c echo.Context) error {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	out := a.about
	out.System.AllocMB = mem.Alloc / 1024 / 1024
	out.System.OSMB = mem.Sys / 1024 / 1024

	return c.JSON(http.StatusOK, out)
}

// validateCleanup checks the mode and, in custom mode, the workspace's
// own rules. Managed rules come from config and are checked at boot.
func validateCleanup(s cleanup.Settings) error {
	switch s.Mode {
	case cleanup.ModeManaged:
		return nil
	case cleanup.ModeCustom:
		return s.Rules.Validate()
	}
	return fmt.Errorf("unknown mode %q", s.Mode)
}

// tenantFromEmail returns tenantID's own default From (its app.from_email).
// a.cfg.FromEmail is a single boot-time value derived from tenant 1's
// settings (see cmd/init.go's initSettings), so it's only the fallback for
// when the lookup fails or the tenant hasn't set one -- anything sent on a
// tenant's behalf must not go out under tenant 1's address.
func (a *App) tenantFromEmail(ctx context.Context, tenantID int) string {
	if s, err := a.core.GetSettings(ctx, tenantID); err == nil && s.AppFromEmail != "" {
		return s.AppFromEmail
	}
	return a.cfg.FromEmail
}
