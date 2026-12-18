package migrations

import (
	"log"

	"github.com/jmoiron/sqlx"
	"github.com/knadh/koanf/v2"
	"github.com/knadh/stuffbin"
)

// V6_42_0 adds replies to transactional messages: a caller's reference on
// each message, where its replies are forwarded to, and the replies
// themselves (like campaign_replies, for messages sent with track_replies).
func V6_42_0(db *sqlx.DB, fs stuffbin.FileSystem, ko *koanf.Koanf, lo *log.Logger) error {
	_, err := db.Exec(`
		ALTER TABLE tx_messages ADD COLUMN IF NOT EXISTS reference TEXT NOT NULL DEFAULT '';
		ALTER TABLE tx_messages ADD COLUMN IF NOT EXISTS reply_forward_to TEXT NOT NULL DEFAULT '';

		CREATE TABLE IF NOT EXISTS tx_message_replies (
    id                   BIGSERIAL PRIMARY KEY,
    uuid                 uuid NOT NULL UNIQUE,
    tenant_id            INTEGER NOT NULL DEFAULT 1 REFERENCES tenants(id) ON DELETE CASCADE ON UPDATE CASCADE,
    tx_message_id        BIGINT NOT NULL REFERENCES tx_messages(id) ON DELETE CASCADE,
    from_email           TEXT NOT NULL,
    from_name            TEXT NOT NULL DEFAULT '',
    subject              TEXT NOT NULL DEFAULT '',
    text_body            TEXT NOT NULL DEFAULT '',
    html_body            TEXT NOT NULL DEFAULT '',
    stripped_text        TEXT NOT NULL DEFAULT '',
    is_auto              BOOLEAN NOT NULL DEFAULT false,
    provider_message_id  TEXT NOT NULL,
    forwarded_to         TEXT NOT NULL DEFAULT '',
    forwarded_at         TIMESTAMP WITH TIME ZONE NULL,
    received_at          TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_tx_message_replies_provider_msg ON tx_message_replies(tenant_id, provider_message_id);
CREATE INDEX IF NOT EXISTS idx_tx_message_replies_message ON tx_message_replies(tx_message_id, received_at DESC);
ALTER TABLE tx_message_replies ENABLE ROW LEVEL SECURITY; ALTER TABLE tx_message_replies FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON tx_message_replies;
CREATE POLICY tenant_isolation ON tx_message_replies USING (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::INTEGER OR NULLIF(current_setting('app.current_tenant', true), '') IS NULL);
	`)
	return err
}
