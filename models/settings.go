package models

import (
	"github.com/nerd-zero/listnun/internal/cleanup"
	"gopkg.in/volatiletech/null.v6"
)

// Settings represents the app settings stored in the DB.
type Settings struct {
	AppSiteName                   string   `json:"app.site_name"`
	AppRootURL                    string   `json:"app.root_url"`
	AppLogoURL                    string   `json:"app.logo_url"`
	AppFaviconURL                 string   `json:"app.favicon_url"`
	AppFromEmail                  string   `json:"app.from_email"`
	AppNotifyEmails               []string `json:"app.notify_emails"`
	EnablePublicSubPage           bool     `json:"app.enable_public_subscription_page"`
	EnablePublicArchive           bool     `json:"app.enable_public_archive"`
	EnablePublicArchiveRSSContent bool     `json:"app.enable_public_archive_rss_content"`
	ShowOptinPage                 bool     `json:"app.show_optin_page"`
	SendOptinConfirmation         bool     `json:"app.send_optin_confirmation"`
	CheckUpdates                  bool     `json:"app.check_updates"`
	AppLang                       string   `json:"app.lang"`

	// OptinEmail is the workspace's own wording for the opt-in confirmation
	// e-mail.
	OptinEmail OptinEmail `json:"app.optin_email"`

	AppBatchSize             int    `json:"app.batch_size"`
	AppConcurrency           int    `json:"app.concurrency"`
	AppMaxSendErrors         int    `json:"app.max_send_errors"`
	AppMessageRate           int    `json:"app.message_rate"`
	CacheSlowQueries         bool   `json:"app.cache_slow_queries"`
	CacheSlowQueriesInterval string `json:"app.cache_slow_queries_interval"`

	AppMessageSlidingWindow         bool   `json:"app.message_sliding_window"`
	AppMessageSlidingWindowDuration string `json:"app.message_sliding_window_duration"`
	AppMessageSlidingWindowRate     int    `json:"app.message_sliding_window_rate"`

	PrivacyIndividualTracking bool     `json:"privacy.individual_tracking"`
	PrivacyDisableTracking    bool     `json:"privacy.disable_tracking"`
	PrivacyUnsubHeader        bool     `json:"privacy.unsubscribe_header"`
	PrivacyAllowBlocklist     bool     `json:"privacy.allow_blocklist"`
	PrivacyAllowPreferences   bool     `json:"privacy.allow_preferences"`
	PrivacyAllowExport        bool     `json:"privacy.allow_export"`
	PrivacyAllowWipe          bool     `json:"privacy.allow_wipe"`
	PrivacyExportable         []string `json:"privacy.exportable"`
	PrivacyRecordOptinIP      bool     `json:"privacy.record_optin_ip"`
	DomainBlocklist           []string `json:"privacy.domain_blocklist"`
	DomainAllowlist           []string `json:"privacy.domain_allowlist"`

	SecurityCaptcha struct {
		Altcha struct {
			Enabled    bool `json:"enabled"`
			Complexity int  `json:"complexity"`
		} `json:"altcha"`
		HCaptcha struct {
			Enabled bool   `json:"enabled"`
			Key     string `json:"key"`
			Secret  string `json:"secret"`
		} `json:"hcaptcha"`
		Turnstile struct {
			Enabled bool   `json:"enabled"`
			Key     string `json:"key"`
			Secret  string `json:"secret"`
		} `json:"turnstile"`
		// Login also asks for the captcha on the admin sign-in page.
		Login bool `json:"login"`
	} `json:"security.captcha"`

	OIDC struct {
		Enabled           bool     `json:"enabled"`
		ProviderURL       string   `json:"provider_url"`
		ProviderName      string   `json:"provider_name"`
		ClientID          string   `json:"client_id"`
		ClientSecret      string   `json:"client_secret"`
		AutoCreateUsers   bool     `json:"auto_create_users"`
		DefaultUserRoleID null.Int `json:"default_user_role_id"`
		DefaultListRoleID null.Int `json:"default_list_role_id"`
	} `json:"security.oidc"`

	SecurityTrustedURLs []string `json:"security.trusted_urls"`
	// SecurityRequire2FA holds password users at their profile until they
	// set up two-step verification (see auth.NeedsTwofaSetup).
	SecurityRequire2FA bool `json:"security.require_2fa"`

	// InactiveCleanup is inactive-subscriber cleanup (Settings › Inactive
	// cleanup); see internal/cleanup.
	InactiveCleanup cleanup.Settings `json:"inactive_cleanup"`

	UploadProvider   string   `json:"upload.provider"`
	UploadExtensions []string `json:"upload.extensions"`
	// UploadMaxFileSize is the largest upload in KB; 0 means no limit.
	UploadMaxFileSize          int    `json:"upload.max_file_size"`
	UploadFilesystemUploadPath string `json:"upload.filesystem.upload_path"`
	UploadFilesystemUploadURI  string `json:"upload.filesystem.upload_uri"`
	UploadS3URL                string `json:"upload.s3.url"`
	UploadS3PublicURL          string `json:"upload.s3.public_url"`
	UploadS3AwsAccessKeyID     string `json:"upload.s3.aws_access_key_id"`
	UploadS3AwsDefaultRegion   string `json:"upload.s3.aws_default_region"`
	UploadS3AwsSecretAccessKey string `json:"upload.s3.aws_secret_access_key,omitempty"`
	UploadS3Bucket             string `json:"upload.s3.bucket"`
	UploadS3BucketDomain       string `json:"upload.s3.bucket_domain"`
	UploadS3BucketPath         string `json:"upload.s3.bucket_path"`
	UploadS3BucketType         string `json:"upload.s3.bucket_type"`
	UploadS3Expiry             string `json:"upload.s3.expiry"`

	SMTP []SMTPServer `json:"smtp"`

	Messengers []struct {
		UUID          string `json:"uuid"`
		Enabled       bool   `json:"enabled"`
		Name          string `json:"name"`
		RootURL       string `json:"root_url"`
		Username      string `json:"username"`
		Password      string `json:"password,omitempty"`
		MaxConns      int    `json:"max_conns"`
		Timeout       string `json:"timeout"`
		MaxMsgRetries int    `json:"max_msg_retries"`
	} `json:"messengers"`

	BounceEnabled        bool `json:"bounce.enabled"`
	BounceEnableWebhooks bool `json:"bounce.webhooks_enabled"`
	BounceActions        map[string]struct {
		Count  int    `json:"count"`
		Action string `json:"action"`
	} `json:"bounce.actions"`
	SESEnabled      bool   `json:"bounce.ses_enabled"`
	SendgridEnabled bool   `json:"bounce.sendgrid_enabled"`
	SendgridKey     string `json:"bounce.sendgrid_key"`
	BounceAzure     struct {
		Enabled            bool   `json:"enabled"`
		SharedSecret       string `json:"shared_secret"`
		SharedSecretHeader string `json:"shared_secret_header"`
	} `json:"bounce.azure"`
	BouncePostmark struct {
		Enabled  bool   `json:"enabled"`
		Username string `json:"username"`
		Password string `json:"password"`
	} `json:"bounce.postmark"`
	BounceForwardEmail struct {
		Enabled bool   `json:"enabled"`
		Key     string `json:"key"`
	} `json:"bounce.forwardemail"`
	BounceLettermint struct {
		Enabled bool   `json:"enabled"`
		Key     string `json:"key"`
	} `json:"bounce.lettermint"`
	BounceBoxes []struct {
		UUID          string `json:"uuid"`
		Enabled       bool   `json:"enabled"`
		Type          string `json:"type"`
		Host          string `json:"host"`
		Port          int    `json:"port"`
		AuthProtocol  string `json:"auth_protocol"`
		ReturnPath    string `json:"return_path"`
		Username      string `json:"username"`
		Password      string `json:"password,omitempty"`
		TLSEnabled    bool   `json:"tls_enabled"`
		TLSSkipVerify bool   `json:"tls_skip_verify"`
		ScanInterval  string `json:"scan_interval"`
	} `json:"bounce.mailboxes"`

	MaintenanceDB struct {
		Vacuum         bool   `json:"vacuum"`
		VacuumInterval string `json:"vacuum_cron_interval"`
	} `json:"maintenance.db"`

	AdminCustomCSS  string `json:"appearance.admin.custom_css"`
	AdminCustomJS   string `json:"appearance.admin.custom_js"`
	PublicCustomCSS string `json:"appearance.public.custom_css"`
	PublicCustomJS  string `json:"appearance.public.custom_js"`

	Scrub struct {
		Enabled bool   `json:"enabled"`
		URL     string `json:"url"`
		APIKey  string `json:"api_key"`
		// IntegrationID is a Scrub integration UUID (as a string), not a
		// number -- Scrub's integrations table moved from a SERIAL/int PK
		// to a native UUID PK (see v6.17.0 migration doc comment for the
		// existing-row coercion this required).
		IntegrationID string `json:"integration_id"`
		// ManagedByPlatform is true once a listnun-console operator push
		// (PUT /api/operator/tenants/{id}/scrub) has set this tenant's
		// Scrub config -- while true, every other field on this struct is
		// locked: internal/core.UpdateSettings/UpdateSettingsByKey refuse
		// to let a tenant admin's own settings save change them, and the
		// Settings > Mail Validation UI greys the whole section out.
		ManagedByPlatform bool `json:"managed_by_platform"`
	} `json:"scrub"`

	// Branding is the workspace logo shown in transactional emails through
	// the brand-logo template block (Developers > Email branding).
	Branding Branding `json:"branding"`
} // @name Settings

// Branding alignments.
const (
	BrandAlignLeft   = "left"
	BrandAlignCenter = "center"
)

// Branding is the logo transactional templates show with
// {{ template "brand-logo" . }}. It isn't used in campaigns or the app.
type Branding struct {
	Logo *BrandLogo `json:"logo"`
	// LogoDark is used by email clients in dark mode. Without it, Logo sits
	// on a white tile there.
	LogoDark *BrandLogo `json:"logo_dark"`
	// Width is the logo's display width in px.
	Width   int    `json:"width"`
	Align   string `json:"align"`
	LinkURL string `json:"link_url"`
} // @name Branding

// BrandLogo is an uploaded logo from the media library.
type BrandLogo struct {
	MediaID     int    `json:"media_id"`
	URL         string `json:"url"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Size        int    `json:"size"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	UploadedAt  string `json:"uploaded_at"`
} // @name BrandLogo

// SMTPManaged says whether the platform manages the workspace's SMTP (any
// of its servers was set up through the Operator API). Its admins then
// can't see the servers' details, change them, add their own or test one.
func (s Settings) SMTPManaged() bool {
	for _, m := range s.SMTP {
		if m.ManagedByPlatform {
			return true
		}
	}
	return false
}

// ManagedSMTPView is what a workspace's admins see of its platform-managed
// SMTP servers: each one's name, whether it's on, and that it's managed,
// with no host, username or other detail.
func (s Settings) ManagedSMTPView() []SMTPServer {
	out := make([]SMTPServer, 0, len(s.SMTP))
	for _, m := range s.SMTP {
		out = append(out, SMTPServer{
			Name:              m.Name,
			UUID:              m.UUID,
			Enabled:           m.Enabled,
			EmailHeaders:      []map[string]string{},
			FromAddresses:     []string{},
			ManagedByPlatform: m.ManagedByPlatform,
		})
	}
	return out
}

// SMTPServer is one of a workspace's SMTP servers (Settings › SMTP).
type SMTPServer struct {
	Name          string              `json:"name"`
	UUID          string              `json:"uuid"`
	Enabled       bool                `json:"enabled"`
	Host          string              `json:"host"`
	HelloHostname string              `json:"hello_hostname"`
	Port          int                 `json:"port"`
	AuthProtocol  string              `json:"auth_protocol"`
	Username      string              `json:"username"`
	Password      string              `json:"password,omitempty"`
	EmailHeaders  []map[string]string `json:"email_headers"`
	MaxConns      int                 `json:"max_conns"`
	MaxMsgRetries int                 `json:"max_msg_retries"`
	MsgRetryDelay string              `json:"msg_retry_delay"`
	IdleTimeout   string              `json:"idle_timeout"`
	WaitTimeout   string              `json:"wait_timeout"`
	TLSType       string              `json:"tls_type"`
	TLSSkipVerify bool                `json:"tls_skip_verify"`
	FromAddresses []string            `json:"from_addresses"`

	// ManagedByPlatform marks a server set up by the platform through
	// the Operator API (PUT /api/operator/tenants/{id}/smtp). Its
	// credentials work outside listnun, so a workspace whose SMTP is
	// managed never sees its servers' details and can't change them:
	// see Settings.SMTPManaged.
	ManagedByPlatform bool `json:"managed_by_platform"`
}
