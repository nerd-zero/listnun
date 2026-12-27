package migrations

import (
	"log"

	"github.com/jmoiron/sqlx"
	"github.com/knadh/koanf/v2"
	"github.com/knadh/stuffbin"
)

// V6_43_0 adds each workspace's own wording for the opt-in confirmation
// e-mail (Settings › General). Empty fields use the built-in wording, so
// existing workspaces' e-mails don't change.
func V6_43_0(db *sqlx.DB, fs stuffbin.FileSystem, ko *koanf.Koanf, lo *log.Logger) error {
	_, err := db.Exec(`
		INSERT INTO settings (tenant_id, key, value)
		SELECT id, 'app.optin_email', '{"subject": "", "heading": "", "message": "", "button": ""}'::JSONB
		FROM tenants
		ON CONFLICT (tenant_id, key) DO NOTHING;
	`)
	return err
}
