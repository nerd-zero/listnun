package main

import "testing"

func TestSettingsRootURL(t *testing.T) {
	const cur = "http://localhost:9000"
	for _, c := range []struct {
		name, cur, next string
		multiTenant     bool
		want            string
		wantErr         bool
	}{
		{name: "changed", cur: cur, next: " https://mailing.example.com/ ", want: "https://mailing.example.com"},
		{name: "with a port", cur: cur, next: "http://10.0.0.5:9000", want: "http://10.0.0.5:9000"},
		{name: "set by the platform", cur: cur, next: "https://evil.example", multiTenant: true, want: cur},
		{name: "old invalid value unchanged", cur: "mailing", next: "mailing", want: "mailing"},
		{name: "no scheme", cur: cur, next: "mailing.example.com", wantErr: true},
		{name: "empty", cur: cur, next: "", wantErr: true},
		{name: "script", cur: cur, next: "javascript:alert(1)", wantErr: true},
		{name: "no host", cur: cur, next: "https://:9000", wantErr: true},
		{name: "query", cur: cur, next: "https://a.example?x=1", wantErr: true},
		{name: "credentials", cur: cur, next: "https://u:p@a.example", wantErr: true},
	} {
		got, err := settingsRootURL(c.cur, c.next, c.multiTenant)
		if (err != nil) != c.wantErr || got != c.want {
			t.Errorf("%s: got %q, %v; want %q, error %v", c.name, got, err, c.want, c.wantErr)
		}
	}
}
