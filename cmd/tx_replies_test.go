package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/nerd-zero/listnun/models"
)

func TestTxReplyForward(t *testing.T) {
	cases := map[string]struct {
		tpl, req models.Headers
		want     string
	}{
		"request Reply-To":                   {nil, models.Headers{{"Reply-To": " support@x.com "}}, "support@x.com"},
		"request wins over the template":     {models.Headers{{"Reply-To": "tpl@x.com"}}, models.Headers{{"reply-to": "req@x.com"}}, "req@x.com"},
		"template Reply-To":                  {models.Headers{{"Reply-To": "tpl@x.com"}}, nil, "tpl@x.com"},
		"none":                               {nil, models.Headers{{"X-Other": "1"}}, ""},
		"templated value can't be forwarded": {models.Headers{{"Reply-To": "{{ .Tx.Data.rep }}"}}, nil, ""},
	}
	for name, c := range cases {
		if got := txReplyForward(c.tpl, c.req); got != c.want {
			t.Errorf("%s: txReplyForward = %q, want %q", name, got, c.want)
		}
	}
}

// Without a reply tracking setup (or without the flag) a message keeps its
// own Reply-To: there's no addresser to swap it for.
func TestTxReplyAddresser_NoSetupOrFlagMeansNoTracking(t *testing.T) {
	a := &App{}
	if got := a.txReplyAddresser(1, models.TxMessage{TrackReplies: true}); got != nil {
		t.Errorf("addresser without a replies setup = %v, want nil", got)
	}
}

func TestValidateTxContent(t *testing.T) {
	cases := map[string]struct {
		m       models.TxMessage
		wantErr bool
	}{
		"template only":              {models.TxMessage{TemplateID: 3}, false},
		"template with subject":      {models.TxMessage{TemplateID: 3, Subject: "Hi"}, false},
		"subject and body":           {models.TxMessage{Subject: "Hi", Content: "Hello"}, false},
		"neither":                    {models.TxMessage{}, true},
		"subject without body":       {models.TxMessage{Subject: "Hi"}, true},
		"body without subject":       {models.TxMessage{Content: "Hello"}, true},
		"blank subject":              {models.TxMessage{Subject: "  ", Content: "Hello"}, true},
		"template and body together": {models.TxMessage{TemplateID: 3, Content: "Hello"}, true},
	}
	for name, c := range cases {
		if err := validateTxContent(c.m); (err != nil) != c.wantErr {
			t.Errorf("%s: err = %v, wantErr %v", name, err, c.wantErr)
		}
	}
}

// With no template the message goes out as given: nothing in the subject,
// body or alt body is templated, and the log and webhooks name no template.
func TestTxWithoutTemplateIsSentAsGiven(t *testing.T) {
	a := &App{}
	tpl, err := a.txTemplate(1, models.TxMessage{Subject: "Total {{ x }}"})
	if err != nil || tpl.Tpl != nil {
		t.Fatalf("txTemplate = %+v, %v, want an empty template", tpl, err)
	}

	m := models.TxMessage{Subject: "Total {{ x }}", Content: "<p>{{ y }}</p>", AltBody: "{{ z }}"}
	if err := m.Render(models.Subscriber{Email: "a@b.c"}, tpl, nil); err != nil {
		t.Fatalf("Render: %v", err)
	}
	if string(m.Body) != "<p>{{ y }}</p>" || m.Subject != "Total {{ x }}" || m.AltBody != "{{ z }}" {
		t.Errorf("rendered = %q / %q / %q, want the request as given", m.Body, m.Subject, m.AltBody)
	}

	payload, _ := json.Marshal(models.WebhookPayload{Data: models.WebhookMessageData{MessageID: "msg_1"}})
	if strings.Contains(string(payload), "template_id") {
		t.Errorf("webhook payload names a template: %s", payload)
	}
}
