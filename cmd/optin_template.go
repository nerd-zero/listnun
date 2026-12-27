package main

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"maps"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/nerd-zero/listnun/internal/messenger/email"
	"github.com/nerd-zero/listnun/internal/notifs"
	"github.com/nerd-zero/listnun/models"
)

const (
	// optinURLTag is what an opt-in template must have: without the link
	// nobody can confirm.
	optinURLTag = `{{ OptinURL }}`

	// trackLinkSuffix marks a link to track in campaigns, and the visual
	// editor offers it. Opt-in e-mails aren't tracked, so it's removed.
	trackLinkSuffix = "@TrackLink"
)

// errNoOptinLink means an opt-in template rendered without the
// confirmation link.
var errNoOptinLink = errors.New("the e-mail has no confirmation link")

// optinTplList is a list as opt-in templates see it. It's only the name:
// a private list's is replaced before it gets here.
type optinTplList struct {
	Name string
}

// optinTplData is what an opt-in template gets as its data.
type optinTplData struct {
	Subscriber models.Subscriber
	Lists      []optinTplList
	SiteName   string
	Brand      *models.BrandBlock
}

// optinMail is one opt-in e-mail to render with a workspace's template.
type optinMail struct {
	Data     optinTplData
	OptinURL string
	UnsubURL string
	RootURL  string
	LogoURL  string
}

// ListNames is the names of the lists to confirm, separated by commas.
func (d optinTplData) ListNames() string {
	names := make([]string, len(d.Lists))
	for i, l := range d.Lists {
		names[i] = l.Name
	}
	return strings.Join(names, ", ")
}

// optinTplLists returns lists for a template, with private lists' names
// replaced by privateName: subscribers aren't told those.
func optinTplLists(lists []models.List, privateName string) []optinTplList {
	out := make([]optinTplList, len(lists))
	for i, l := range lists {
		out[i].Name = l.Name
		if l.Type != models.ListTypePublic {
			out[i].Name = privateName
		}
	}
	return out
}

// renderOptin renders m with a workspace's opt-in template and returns the
// subject and body. base has the functions every template can use. It fails
// with errNoOptinLink when the result has no confirmation link.
func renderOptin(tpl models.Template, base template.FuncMap, m optinMail) (string, []byte, error) {
	str := func(s string) func() string { return func() string { return s } }
	funcs := maps.Clone(base)
	if funcs == nil {
		funcs = template.FuncMap{}
	}
	// The same names as in campaigns.
	maps.Copy(funcs, template.FuncMap{
		"OptinURL":       str(m.OptinURL),
		"UnsubscribeURL": str(m.UnsubURL),
		"ManageURL":      str(m.UnsubURL + "?manage=true"),
		"RootURL":        str(m.RootURL),
		"LogoURL":        str(m.LogoURL),
	})

	tpl.Body = strings.ReplaceAll(tpl.Body, trackLinkSuffix, "")
	if err := tpl.Compile(funcs); err != nil {
		return "", nil, err
	}

	var body strings.Builder
	if err := tpl.Tpl.ExecuteTemplate(&body, models.BaseTpl, m.Data); err != nil {
		return "", nil, fmt.Errorf("error rendering body: %w", err)
	}
	// Checked in the result, not the source: the tag may be in a comment or
	// a condition. The path has nothing that HTML escaping changes.
	path, _, _ := strings.Cut(m.OptinURL, "?")
	if !strings.Contains(body.String(), path) {
		return "", nil, errNoOptinLink
	}

	subject := tpl.Subject
	if tpl.SubjectTpl != nil {
		var b strings.Builder
		if err := tpl.SubjectTpl.ExecuteTemplate(&b, models.BaseTpl, m.Data); err != nil {
			return "", nil, fmt.Errorf("error rendering subject: %w", err)
		}
		subject = b.String()
	}
	// One line: a line break, e.g. in a name, could add e-mail headers.
	return strings.Join(strings.Fields(subject), " "), []byte(body.String()), nil
}

// optinURLs returns the confirmation link for lists and the unsubscribe
// link of the subscriber with the given UUID.
func (w workspaceMail) optinURLs(subUUID string, lists []models.List) (optin, unsub string) {
	q := make([]string, len(lists))
	for i, l := range lists {
		q[i] = "l=" + l.UUID
	}
	return fmt.Sprintf("%s/subscription/optin/%s?%s", w.RootURL, subUUID, strings.Join(q, "&")),
		fmt.Sprintf("%s/subscription/%s/%s", w.RootURL, dummyUUID, subUUID)
}

// renderOptinTemplate renders tenantID's opt-in template tpl for sub, with
// the links given.
func (s *systemMail) renderOptinTemplate(ctx context.Context, tenantID int, w workspaceMail, tpl models.Template,
	sub models.Subscriber, lists []models.List, optinURL, unsubURL string) (string, []byte, error) {
	m := optinMail{
		Data: optinTplData{
			Subscriber: sub,
			Lists:      optinTplLists(lists, s.i18n.T("email.optin.privateList")),
			SiteName:   w.SiteName,
		},
		OptinURL: optinURL,
		UnsubURL: unsubURL,
		RootURL:  w.RootURL,
		LogoURL:  w.LogoURL,
	}
	if s.brand != nil {
		m.Data.Brand = s.brand(ctx, tenantID)
	}
	return renderOptin(tpl, s.tplFuncs, m)
}

// customOptin returns sub's opt-in e-mail made with tenantID's own
// template. ok is false when the workspace hasn't picked one, and also when
// its template can't be used: the standard e-mail goes out instead, so
// people can still confirm.
func (s *systemMail) customOptin(ctx context.Context, tenantID int, w workspaceMail, sub models.Subscriber,
	lists []models.List, optinURL, unsubURL string) (msg models.Message, ok bool) {
	tpl, ok, err := s.core.GetDefaultOptinTemplate(ctx, tenantID)
	if err != nil {
		s.log.Printf("opt-in e-mail: error reading tenant %d's template, sending the standard one: %v", tenantID, err)
		return msg, false
	}
	if !ok {
		return msg, false
	}

	if s.embedImages != nil {
		tpl.Body, msg.Attachments = s.embedImages(tenantID, tpl.Body)
	}
	msg.Subject, msg.Body, err = s.renderOptinTemplate(ctx, tenantID, w, tpl, sub, lists, optinURL, unsubURL)
	if err != nil {
		s.log.Printf("opt-in e-mail: error with tenant %d's template %d, sending the standard one: %v", tenantID, tpl.ID, err)
		return models.Message{}, false
	}
	msg.ContentType = models.CampaignContentTypeHTML
	return msg, true
}

// sampleOptin renders an opt-in template for sub with a sample list and
// links that confirm nothing, for previews, tests and checking a template
// before it's saved. Errors are ready to return to the client.
func (a *App) sampleOptin(ctx context.Context, tenantID int, tpl models.Template, sub models.Subscriber) (string, []byte, error) {
	w := a.sysMail.workspace(ctx, tenantID)
	lists := []models.List{{UUID: dummyUUID, Name: a.i18n.T("templates.optin.sampleList"), Type: models.ListTypePublic}}
	optinURL, unsubURL := w.optinURLs(dummyUUID, lists)

	subject, body, err := a.sysMail.renderOptinTemplate(ctx, tenantID, w, tpl, sub, lists, optinURL, unsubURL)
	if errors.Is(err, errNoOptinLink) {
		return "", nil, echo.NewHTTPError(http.StatusBadRequest, a.i18n.Ts("templates.optin.linkHelp", "tag", optinURLTag))
	}
	if err != nil {
		return "", nil, echo.NewHTTPError(http.StatusBadRequest, a.i18n.Ts("templates.errorRendering", "error", err.Error()))
	}
	return subject, body, nil
}

// sendOptinTests sends an opt-in template, as it is in the editor, to subs.
func (a *App) sendOptinTests(ctx context.Context, tenantID int, tpl models.Template, subs []models.Subscriber) error {
	if strings.TrimSpace(tpl.Subject) == "" {
		return echo.NewHTTPError(http.StatusBadRequest, a.i18n.Ts("globals.messages.missingFields", "name", "subject"))
	}

	w := a.sysMail.workspace(ctx, tenantID)
	var atts []models.Attachment
	if a.sysMail.embedImages != nil {
		tpl.Body, atts = a.sysMail.embedImages(tenantID, tpl.Body)
	}
	for _, sub := range subs {
		subject, body, err := a.sampleOptin(ctx, tenantID, tpl, sub)
		if err != nil {
			return err
		}
		if err := a.sysMail.push(ctx, tenantID, w, models.Message{
			ContentType: models.CampaignContentTypeHTML,
			To:          []string{sub.Email},
			Subject:     subject,
			Body:        body,
			Attachments: atts,
		}); err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, a.i18n.Ts("campaigns.errorSendTest", "error", err.Error()))
		}
	}
	return nil
}

// push sends msg as tenantID: from w's address, through its messenger.
func (s *systemMail) push(ctx context.Context, tenantID int, w workspaceMail, msg models.Message) error {
	msgr, err := s.messenger(ctx, tenantID)
	if err != nil {
		return err
	}
	msg.TenantID = tenantID
	msg.Messenger = email.MessengerName
	msg.From = w.From
	if msg.ContentType == "" {
		msg.ContentType = notifs.ContentType()
	}
	if err := msgr.Push(msg); err != nil {
		s.log.Printf("system e-mail: error sending '%s' for tenant %d: %v", msg.Subject, tenantID, err)
		return err
	}
	return nil
}
