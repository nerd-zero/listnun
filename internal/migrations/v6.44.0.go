package migrations

import (
	"log"

	"github.com/jmoiron/sqlx"
	"github.com/knadh/koanf/v2"
	"github.com/knadh/stuffbin"
)

// V6_44_0 adds opt-in confirmation e-mail templates, and lets a workspace
// have a default one alongside its default campaign template.
func V6_44_0(db *sqlx.DB, fs stuffbin.FileSystem, ko *koanf.Koanf, lo *log.Logger) error {
	// On its own: Postgres can't use a new enum value in the transaction
	// that adds it.
	if _, err := db.Exec(`ALTER TYPE template_type ADD VALUE IF NOT EXISTS 'optin'`); err != nil {
		return err
	}

	_, err := db.Exec(`
		DROP INDEX IF EXISTS templates_is_default_idx;
		CREATE UNIQUE INDEX templates_is_default_idx ON templates (tenant_id, (type = 'optin')) WHERE is_default = true;
	`)
	return err
}
