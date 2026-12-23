package models

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Longest wording, in characters, a workspace can set for each part of its
// opt-in e-mail. The subject's is what mail apps show at most, with room
// for placeholders.
const (
	optinMaxSubject = 200
	optinMaxHeading = 200
	optinMaxButton  = 100
	optinMaxMessage = 5000
)

// ErrOptinEmailTooLong means a part of the opt-in e-mail is over its limit.
var ErrOptinEmailTooLong = errors.New("too long")

// OptinEmail is a workspace's own wording for the e-mail that asks people
// to confirm a subscription. An empty field uses the built-in, translated
// wording. The text is plain, not HTML or a template: only the
// placeholders in Fill are replaced.
type OptinEmail struct {
	Subject string `json:"subject"`
	Heading string `json:"heading"`
	// Message replaces the greeting and introduction above the lists. A
	// blank line starts a new paragraph.
	Message string `json:"message"`
	Button  string `json:"button"`
} // @name OptinEmail

// Normalize trims the wording, puts the subject, heading and button on one
// line (a line break in a subject could add e-mail headers), and checks
// the lengths.
func (o OptinEmail) Normalize() (OptinEmail, error) {
	o.Subject = oneLine(o.Subject)
	o.Heading = oneLine(o.Heading)
	o.Button = oneLine(o.Button)
	o.Message = strings.TrimSpace(strings.ReplaceAll(o.Message, "\r\n", "\n"))

	for _, f := range []struct {
		name, val string
		max       int
	}{
		{"subject", o.Subject, optinMaxSubject},
		{"heading", o.Heading, optinMaxHeading},
		{"button", o.Button, optinMaxButton},
		{"message", o.Message, optinMaxMessage},
	} {
		if utf8.RuneCountInString(f.val) > f.max {
			return o, fmt.Errorf("%s: %w (at most %d characters)", f.name, ErrOptinEmailTooLong, f.max)
		}
	}
	return o, nil
}

// Fill replaces the placeholders {first_name}, {name}, {email} and
// {site_name}. Values aren't themselves searched for placeholders.
func (o OptinEmail) Fill(sub Subscriber, siteName string) OptinEmail {
	r := strings.NewReplacer(
		"{first_name}", sub.FirstName(),
		"{name}", sub.Name,
		"{email}", sub.Email,
		"{site_name}", siteName,
	)
	return OptinEmail{
		Subject: oneLine(r.Replace(o.Subject)),
		Heading: oneLine(r.Replace(o.Heading)),
		Message: r.Replace(o.Message),
		Button:  oneLine(r.Replace(o.Button)),
	}
}

// Paragraphs is the message as paragraphs of lines, for the template to
// lay out: e-mail apps don't all keep line breaks in text.
func (o OptinEmail) Paragraphs() [][]string {
	var (
		out [][]string
		cur []string
	)
	for l := range strings.Lines(o.Message) {
		if l = strings.TrimSpace(l); l != "" {
			cur = append(cur, l)
			continue
		}
		if len(cur) > 0 {
			out, cur = append(out, cur), nil
		}
	}
	if len(cur) > 0 {
		out = append(out, cur)
	}
	return out
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
