package models

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestOptinEmailNormalize(t *testing.T) {
	got, err := OptinEmail{Subject: " Hi\r\nBcc: x@y.z ", Message: "\r\none\r\n\r\ntwo\n"}.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	if want := (OptinEmail{Subject: "Hi Bcc: x@y.z", Message: "one\n\ntwo"}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}

	// Limits count characters, not bytes.
	if _, err := (OptinEmail{Button: strings.Repeat("é", optinMaxButton)}).Normalize(); err != nil {
		t.Errorf("button at the limit: %v", err)
	}
	if _, err := (OptinEmail{Button: strings.Repeat("é", optinMaxButton+1)}).Normalize(); !errors.Is(err, ErrOptinEmailTooLong) {
		t.Errorf("button over the limit: err = %v", err)
	}
}

func TestOptinEmailFill(t *testing.T) {
	// The name comes from whoever signs up: it can't add header lines or
	// have its own placeholders filled in.
	sub := Subscriber{Name: "{email}\r\nBcc: x@y.z", Email: "ada@example.com"}
	got := OptinEmail{Subject: "{name} joins {site_name}", Message: "{email} {unknown}"}.Fill(sub, "Acme")
	if want := (OptinEmail{Subject: "{email} Bcc: x@y.z joins Acme", Message: "ada@example.com {unknown}"}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestOptinEmailParagraphs(t *testing.T) {
	got := OptinEmail{Message: "one\ntwo\n\n \nthree"}.Paragraphs()
	if want := [][]string{{"one", "two"}, {"three"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := (OptinEmail{}).Paragraphs(); len(got) != 0 {
		t.Errorf("empty message gave %v", got)
	}
}
