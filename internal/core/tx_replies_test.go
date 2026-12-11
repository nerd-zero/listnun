package core

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/knadh/goyesql/v2"
	"github.com/nerd-zero/listnun/models"
)

// testCoreForTxReplies builds a *Core with the tx message, reply and
// webhook statements prepared from the query files themselves.
func testCoreForTxReplies(t *testing.T, pool *sqlx.DB) *Core {
	t.Helper()
	prep := func(file, name string) *sqlx.Stmt {
		qs, err := goyesql.ParseFile("../../queries/" + file)
		if err != nil {
			t.Fatalf("parsing queries/%s: %v", file, err)
		}
		stmt, err := pool.Preparex(qs[name].Query)
		if err != nil {
			t.Fatalf("prepare %s: %v", name, err)
		}
		t.Cleanup(func() { stmt.Close() })
		return stmt
	}
	return &Core{
		db:  pool,
		log: log.New(io.Discard, "", 0),
		q: &models.Queries{
			CreateTxMessage:             prep("txlog.sql", "create-tx-message"),
			SetTxMessageStatus:          prep("txlog.sql", "set-tx-message-status"),
			EnqueueWebhookDeliveries:    prep("webhooks.sql", "enqueue-webhook-deliveries"),
			GetReplyTxMessage:           prep("replies.sql", "get-reply-tx-message"),
			InsertTxMessageReply:        prep("replies.sql", "insert-tx-message-reply"),
			MarkTxMessageReplyForwarded: prep("replies.sql", "mark-tx-message-reply-forwarded"),
		},
	}
}

// webhookPayloads returns the payloads queued for event in the tenant, oldest first.
func webhookPayloads(t *testing.T, f *listFixture, event string) []models.WebhookPayload {
	t.Helper()
	var raw []json.RawMessage
	if err := f.db.Select(&raw, `SELECT payload FROM webhook_deliveries WHERE tenant_id = $1 AND event = $2 ORDER BY id`, f.tenant, event); err != nil {
		t.Fatalf("reading webhook deliveries: %v", err)
	}
	out := make([]models.WebhookPayload, len(raw))
	for i, r := range raw {
		if err := json.Unmarshal(r, &out[i]); err != nil {
			t.Fatalf("decoding payload: %v", err)
		}
	}
	return out
}

func TestTxReplies_RecordReportAndDedupe(t *testing.T) {
	pool := testPool(t)
	c := testCoreForTxReplies(t, pool)
	f := newListFixture(t, pool)
	ctx := context.Background()

	pool.MustExec(`INSERT INTO webhook_endpoints (tenant_id, url, events, secret) VALUES ($1, 'https://example.com/h', $2, 'whsec_x')`,
		f.tenant, `{"message.replied","message.sent"}`)

	id, err := c.CreateTxMessage(ctx, f.tenant, models.NewTxLogMessage{
		UUID: NewTxMessageUUID(), Recipient: "ada@example.com", Status: models.TxStatusQueued,
		Reference: "order-17", ReplyForward: "support@example.com",
		Events: []models.NewTxLogEvent{{Type: models.TxEventAccepted}},
	})
	if err != nil {
		t.Fatalf("CreateTxMessage: %v", err)
	}

	msg, err := c.GetReplyTxMessage(ctx, f.tenant, id)
	if err != nil {
		t.Fatalf("GetReplyTxMessage: %v", err)
	}
	if msg.Reference != "order-17" || msg.ReplyForward != "support@example.com" {
		t.Fatalf("message = %+v, want its reference and forward address", msg)
	}

	reply := models.TxMessageReply{FromEmail: "ada@example.com", FromName: "Ada", Subject: "Re: hi", TextBody: "yes", ProviderMessageID: "pm-1"}
	replyID, inserted, err := c.InsertTxMessageReply(ctx, msg, reply)
	if err != nil || !inserted || replyID == 0 {
		t.Fatalf("InsertTxMessageReply = %d, %v, %v", replyID, inserted, err)
	}

	got := webhookPayloads(t, f, models.WebhookEventReplied)
	if len(got) != 1 {
		t.Fatalf("%d message.replied events queued, want 1", len(got))
	}
	d := got[0].Data
	if d.MessageID != msg.UUID || d.Status != "replied" || d.Reference != "order-17" || d.Recipient != "ada@example.com" ||
		d.Reply == nil || d.Reply.FromEmail != "ada@example.com" || d.Reply.Text != "yes" || d.Reply.ID == "" || d.Reply.ReceivedAt.IsZero() {
		t.Errorf("event data = %+v reply %+v", d, d.Reply)
	}

	// The same provider message again: nothing recorded, nothing queued.
	if _, inserted, err := c.InsertTxMessageReply(ctx, msg, reply); err != nil || inserted {
		t.Fatalf("redelivery inserted = %v, err %v", inserted, err)
	}
	if n := len(webhookPayloads(t, f, models.WebhookEventReplied)); n != 1 {
		t.Errorf("%d events after redelivery, want 1", n)
	}

	// An auto-reply is stored but not reported.
	auto := models.TxMessageReply{FromEmail: "ada@example.com", Subject: "Out of office", IsAuto: true, ProviderMessageID: "pm-2"}
	if _, inserted, err := c.InsertTxMessageReply(ctx, msg, auto); err != nil || !inserted {
		t.Fatalf("auto-reply inserted = %v, err %v", inserted, err)
	}
	if n := len(webhookPayloads(t, f, models.WebhookEventReplied)); n != 1 {
		t.Errorf("%d events after an auto-reply, want 1", n)
	}
	var stored int
	pool.Get(&stored, `SELECT COUNT(*) FROM tx_message_replies WHERE tx_message_id = $1`, id)
	if stored != 2 {
		t.Errorf("%d replies stored, want 2", stored)
	}

	// Every other event echoes the reference too.
	c.SetTxMessageStatus(ctx, f.tenant, id, models.TxStatusSent, models.TxEventSent, "email", "")
	sent := webhookPayloads(t, f, models.WebhookEventSent)
	if len(sent) != 1 || sent[0].Data.Reference != "order-17" {
		t.Errorf("message.sent events = %+v, want one carrying the reference", sent)
	}

	if err := c.MarkTxMessageReplyForwarded(ctx, f.tenant, replyID, "support@example.com"); err != nil {
		t.Errorf("MarkTxMessageReplyForwarded: %v", err)
	}
}

func TestTxReplies_UnknownMessageIsNotFound(t *testing.T) {
	pool := testPool(t)
	c := testCoreForTxReplies(t, pool)
	f := newListFixture(t, pool)

	if _, err := c.GetReplyTxMessage(context.Background(), f.tenant, 999_999_999); err != ErrReplyTxMessageNotFound {
		t.Fatalf("err = %v, want ErrReplyTxMessageNotFound", err)
	}
}
