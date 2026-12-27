package core

import (
	"context"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/knadh/goyesql/v2"
	"github.com/nerd-zero/listnun/models"
)

// A workspace's campaign and opt-in defaults are separate, and so are
// different workspaces'.
func TestDefaultOptinTemplate(t *testing.T) {
	pool := testPool(t)
	qs, err := goyesql.ParseFile("../../queries/templates.sql")
	if err != nil {
		t.Fatal(err)
	}
	prep := func(name string) *sqlx.Stmt {
		stmt, err := pool.Preparex(qs[name].Query)
		if err != nil {
			t.Fatalf("prepare %s: %v", name, err)
		}
		t.Cleanup(func() { stmt.Close() })
		return stmt
	}
	c := &Core{db: pool, q: &models.Queries{
		SetDefaultTemplate:   prep("set-default-template"),
		UnsetDefaultOptinTpl: prep("unset-default-optin-template"),
		GetDefaultOptinTpl:   prep("get-default-optin-template"),
	}}

	add := func(tenant int, typ string) (id int) {
		t.Helper()
		if err := pool.Get(&id, `INSERT INTO templates (tenant_id, name, type, subject, body) VALUES ($1, 'T', $2, '', 'x') RETURNING id`, tenant, typ); err != nil {
			t.Fatal(err)
		}
		return id
	}
	ctx := context.Background()
	want := func(tenant, id int) {
		t.Helper()
		tpl, ok, err := c.GetDefaultOptinTemplate(ctx, tenant)
		if err != nil || ok != (id != 0) || tpl.ID != id {
			t.Fatalf("default opt-in template of %d = %d, %v, %v; want %d", tenant, tpl.ID, ok, err, id)
		}
	}
	set := func(tenant, id int) {
		t.Helper()
		if err := c.SetDefaultTemplate(ctx, tenant, id); err != nil {
			t.Fatal(err)
		}
	}

	a, b := newListFixture(t, pool), newListFixture(t, pool)
	camp, tx := add(a.tenant, "campaign"), add(a.tenant, "tx")
	first, second, other := add(a.tenant, "optin"), add(a.tenant, "optin"), add(b.tenant, "optin")

	want(a.tenant, 0)
	set(a.tenant, camp)
	set(b.tenant, other)
	set(a.tenant, first)
	want(a.tenant, first)
	set(a.tenant, second)
	want(a.tenant, second)
	want(b.tenant, other)

	// Transactional templates have no default: nothing changes.
	set(a.tenant, tx)
	want(a.tenant, second)

	if err := c.UnsetDefaultOptinTemplate(ctx, a.tenant, second); err != nil {
		t.Fatal(err)
	}
	want(a.tenant, 0)

	var isDef bool
	if err := pool.Get(&isDef, `SELECT is_default FROM templates WHERE id = $1`, camp); err != nil || !isDef {
		t.Errorf("campaign default = %v, %v; want it kept", isDef, err)
	}
}
