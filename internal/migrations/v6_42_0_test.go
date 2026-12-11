package migrations

import (
	"io"
	"log"
	"testing"
)

// The migration adds the reference column and the replies table, and
// running it again changes nothing.
func TestV6_42_0_AddsTxRepliesAndIsRepeatable(t *testing.T) {
	db := testDB(t)
	lo := log.New(io.Discard, "", 0)
	db.MustExec(`DROP TABLE IF EXISTS tx_message_replies; ALTER TABLE tx_messages DROP COLUMN IF EXISTS reference, DROP COLUMN IF EXISTS reply_forward_to`)

	for range 2 {
		if err := V6_42_0(db, nil, nil, lo); err != nil {
			t.Fatalf("migration: %v", err)
		}
	}

	var n int
	if err := db.Get(&n, `SELECT COUNT(*) FROM information_schema.columns
		WHERE table_name = 'tx_messages' AND column_name IN ('reference', 'reply_forward_to')`); err != nil || n != 2 {
		t.Errorf("tx_messages columns = %d, %v, want 2", n, err)
	}
	if err := db.Get(&n, `SELECT COUNT(*) FROM tx_message_replies`); err != nil {
		t.Errorf("tx_message_replies missing: %v", err)
	}
}
