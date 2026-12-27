package main

import (
	"strings"
	"testing"

	"github.com/nerd-zero/listnun/models"
)

// sendTestOptin sends an opt-in e-mail from a workspace with the given
// wording and returns it.
func sendTestOptin(t *testing.T, o models.OptinEmail) models.Message {
	t.Helper()
	own := &fakeMsgr{name: "email"}
	co := &fakeMailCore{
		settings: map[int]models.Settings{2: {AppSiteName: "Acme", AppRootURL: "https://acme.example", OptinEmail: o}},
		lists:    []models.List{{UUID: "list-uuid", Name: "Weekly", Type: models.ListTypePublic}},
	}
	sub := models.Subscriber{Name: "Ada <b>Lovelace</b>", Email: "ada@example.com"}
	sub.UUID = "sub-uuid"
	if _, err := newTestSystemMail(co, fakeResolver{2: own}, nil).optinNotify(2, sub, nil); err != nil {
		t.Fatal(err)
	}
	if len(own.sent) != 1 {
		t.Fatalf("sent %d e-mails, want 1", len(own.sent))
	}
	return own.sent[0]
}

func TestOptinNotify_CustomWording(t *testing.T) {
	m := sendTestOptin(t, models.OptinEmail{
		Subject: "Join {site_name}, {first_name}",
		Heading: "One more step",
		Message: "Hello {name},\nthanks!\n\n<script>x</script>",
		Button:  "Yes, sign me up",
	})
	if m.Subject != "Join Acme, Ada" {
		t.Errorf("subject = %q", m.Subject)
	}
	body := string(m.Body)
	for _, want := range []string{
		"<h2>One more step</h2>",
		"<p>Hello Ada &lt;b&gt;Lovelace&lt;/b&gt;,<br />thanks!</p>",
		"&lt;script&gt;x&lt;/script&gt;",
		">Yes, sign me up</a>",
		"<li>Weekly</li>",
		"https://acme.example/subscription/optin/sub-uuid?l=list-uuid",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body has no %q", want)
		}
	}
	if strings.Contains(body, "email.optin.") {
		t.Errorf("body still has standard wording:\n%s", body)
	}
}

// Each part left empty keeps its standard wording. (The test language has
// no strings, so those show as their keys.)
func TestOptinNotify_StandardWording(t *testing.T) {
	m := sendTestOptin(t, models.OptinEmail{Heading: "One more step"})
	if m.Subject != "subscribers.optinSubject" {
		t.Errorf("subject = %q", m.Subject)
	}
	for _, key := range []string{"confirmSubWelcome", "confirmSubInfo", "confirmSubHelp", "confirmSub</a>"} {
		if !strings.Contains(string(m.Body), "email.optin."+key) {
			t.Errorf("body has no standard %s", key)
		}
	}
}
