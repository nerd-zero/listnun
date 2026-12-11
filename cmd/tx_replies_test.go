package main

import (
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
