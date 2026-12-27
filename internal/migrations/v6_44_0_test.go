package migrations

import (
	"io"
	"log"
	"testing"
)

// The migration is repeatable, keeps an existing campaign default, and
// lets an opt-in default sit beside it.
func TestV6_44_0_AddsOptinTemplates(t *testing.T) {
	db := testDB(t)
	lo := log.New(io.Discard, "", 0)
	for range 2 {
		if err := V6_44_0(db, nil, nil, lo); err != nil {
			t.Fatalf("migration: %v", err)
		}
	}

	tx := db.MustBegin()
	defer tx.Rollback()
	var tenant int
	if err := tx.Get(&tenant, `INSERT INTO tenants (slug, name) VALUES ('v6440-test', 'T') RETURNING id`); err != nil {
		t.Fatal(err)
	}
	const ins = `INSERT INTO templates (tenant_id, name, type, subject, body, is_default) VALUES ($1, 'T', $2, '', '', true)`
	tx.MustExec(ins, tenant, "campaign")
	tx.MustExec(ins, tenant, "optin")
	if _, err := tx.Exec(ins, tenant, "optin"); err == nil {
		t.Error("a workspace could have two default opt-in templates")
	}
}
