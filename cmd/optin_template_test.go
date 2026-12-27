package main

import (
	"errors"
	"html/template"
	"strings"
	"testing"

	"github.com/nerd-zero/listnun/models"
)

const testOptinBody = `<h1>Hi {{ .Subscriber.FirstName }}</h1>
{{ range .Lists }}<li>{{ .Name }}</li>{{ end }}<p>{{ .ListNames }} from {{ .SiteName }}</p>
<a href="{{ OptinURL }}">Yes</a> <a href="{{ UnsubscribeURL }}">No</a> <a href="https://acme.example/about@TrackLink">About</a>`

// sendTemplateOptin sends an opt-in e-mail from a workspace whose default
// opt-in template is tpl, and returns it.
func sendTemplateOptin(t *testing.T, tpl models.Template) models.Message {
	t.Helper()
	own := &fakeMsgr{name: "email"}
	co := &fakeMailCore{
		settings: map[int]models.Settings{2: {AppSiteName: "Acme", AppFromEmail: "news@acme.example", AppRootURL: "https://acme.example", PrivacyUnsubHeader: true}},
		lists: []models.List{
			{UUID: "l1", Name: "Weekly", Type: models.ListTypePublic},
			{UUID: "l2", Name: "Secret prospects", Type: models.ListTypePrivate},
		},
		optinTpl: map[int]models.Template{2: tpl},
	}
	sub := models.Subscriber{Name: "Ada\r\nBcc: <b>x@evil.example</b>", Email: "ada@example.com"}
	sub.UUID = "sub-uuid"
	n, err := newTestSystemMail(co, fakeResolver{2: own}, nil).optinNotify(2, sub, nil)
	if err != nil || n != 2 || len(own.sent) != 1 {
		t.Fatalf("optinNotify = %d, %v with %d sent; want 2 lists, 1 sent", n, err, len(own.sent))
	}
	return own.sent[0]
}

func TestOptinNotify_OwnTemplate(t *testing.T) {
	m := sendTemplateOptin(t, models.Template{Subject: "Confirm, {{ .Subscriber.Name }}", Body: testOptinBody})
	if strings.ContainsAny(m.Subject, "\r\n") || !strings.HasPrefix(m.Subject, "Confirm, Ada Bcc:") {
		t.Errorf("subject = %q, want it on one line", m.Subject)
	}
	if m.From != "news@acme.example" || m.TenantID != 2 || len(m.To) != 1 || m.To[0] != "ada@example.com" {
		t.Errorf("from %q to %v as tenant %d", m.From, m.To, m.TenantID)
	}
	if m.Headers.Get("List-Unsubscribe") == "" || m.ContentType != models.CampaignContentTypeHTML {
		t.Errorf("headers %v, content type %q", m.Headers, m.ContentType)
	}

	body := string(m.Body)
	for _, want := range []string{
		"<li>Weekly</li>",
		"from Acme",
		`href="https://acme.example/subscription/optin/sub-uuid?l=l1&amp;l=l2"`,
		`href="https://acme.example/subscription/` + dummyUUID + `/sub-uuid"`,
		`href="https://acme.example/about"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body has no %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, "Secret prospects") {
		t.Error("body names a private list")
	}
}

// People must be able to confirm whatever is wrong with the template.
func TestOptinNotify_BrokenTemplateSendsStandard(t *testing.T) {
	for name, body := range map[string]string{
		"syntax error":     `{{ if }}`,
		"unknown function": `{{ TrackView }}{{ OptinURL }}`,
		"fails rendering":  `{{ OptinURL }}{{ .Nope }}`,
		"no link":          `<p>Hello</p>`,
	} {
		m := sendTemplateOptin(t, models.Template{Subject: "Mine", Body: body})
		if m.Subject == "Mine" || !strings.Contains(string(m.Body), "/subscription/optin/sub-uuid") {
			t.Errorf("%s: subject %q, want the standard e-mail with its link", name, m.Subject)
		}
	}
}

func TestRenderOptin_NeedsVisibleLink(t *testing.T) {
	m := optinMail{OptinURL: "https://acme.example/subscription/optin/u?l=1"}
	for body, want := range map[string]error{
		`<a href="{{ OptinURL }}">x</a>`:                   nil,
		`{{OptinURL}}`:                                     nil,
		`<!-- {{ OptinURL }} -->`:                          errNoOptinLink,
		`{{/* OptinURL */}}`:                               errNoOptinLink,
		`{{ if .Subscriber.Name }}{{ OptinURL }}{{ end }}`: errNoOptinLink,
	} {
		if _, _, err := renderOptin(models.Template{Subject: "s", Body: body}, template.FuncMap{}, m); !errors.Is(err, want) {
			t.Errorf("%s: err = %v, want %v", body, err, want)
		}
	}
}
