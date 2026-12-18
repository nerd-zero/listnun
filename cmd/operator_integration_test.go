package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/nerd-zero/listnun/internal/i18n"
	"github.com/nerd-zero/listnun/models"
)

func newIntegrationTestApp(t *testing.T) *App {
	t.Helper()
	lang, err := i18n.New([]byte(`{"_.code":"en","_.name":"English"}`))
	if err != nil {
		t.Fatal(err)
	}
	return &App{i18n: lang, cfg: &Config{}}
}

func jsonContext(body string) echo.Context {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	return echo.New().NewContext(req, httptest.NewRecorder())
}

func httpStatus(err error) int {
	if he, ok := err.(*echo.HTTPError); ok {
		return he.Code
	}
	return 0
}

func TestBindNewAPIKey(t *testing.T) {
	a := newIntegrationTestApp(t)
	for name, tc := range map[string]struct {
		body       string
		wantStatus int
		wantName   string
		wantScopes string
	}{
		"valid, name normalised": {`{"name":" Homwe ","scopes":["tx:send"]}`, 0, "homwe", "tx:send"},
		"required scopes added":  {`{"name":"homwe","scopes":["webhooks:manage","lists:read"]}`, 0, "homwe", "lists:read,webhooks:manage"},
		"bad name":               {`{"name":"a","scopes":["tx:send"]}`, http.StatusBadRequest, "", ""},
		"unknown scope":          {`{"name":"homwe","scopes":["settings:manage"]}`, http.StatusBadRequest, "", ""},
		"no scopes":              {`{"name":"homwe","scopes":[]}`, http.StatusBadRequest, "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			req, scopes, err := a.bindNewAPIKey(jsonContext(tc.body))
			if httpStatus(err) != tc.wantStatus {
				t.Fatalf("status = %d (%v), want %d", httpStatus(err), err, tc.wantStatus)
			}
			if err == nil && (req.Name != tc.wantName || strings.Join(scopes, ",") != tc.wantScopes) {
				t.Errorf("got %q %v, want %q %s", req.Name, scopes, tc.wantName, tc.wantScopes)
			}
		})
	}
}

func TestBindWebhookEndpointValidation(t *testing.T) {
	a := newIntegrationTestApp(t)
	for name, tc := range map[string]struct {
		body       string
		wantStatus int
	}{
		"valid":          {`{"url":"https://example.com/hook","events":["message.sent"]}`, 0},
		"plain http":     {`{"url":"http://example.com/hook","events":["message.sent"]}`, http.StatusBadRequest},
		"unknown event":  {`{"url":"https://example.com/hook","events":["nope"]}`, http.StatusBadRequest},
		"no events":      {`{"url":"https://example.com/hook","events":[]}`, http.StatusBadRequest},
		"credentials in": {`{"url":"https://u:p@example.com/hook","events":["message.sent"]}`, http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := a.bindWebhookEndpoint(jsonContext(tc.body))
			if httpStatus(err) != tc.wantStatus {
				t.Fatalf("status = %d (%v), want %d", httpStatus(err), err, tc.wantStatus)
			}
		})
	}
}

func TestOperatorAPIKeyResponseHasFullKey(t *testing.T) {
	k := models.APIKeyWithSecret{
		APIKey: models.APIKey{Name: "homwe", Scopes: []string{"tx:send"}},
		Secret: models.APIKeyPrefix + "abc",
	}
	k.ID = 7

	got := operatorAPIKeyFrom(k)

	if got.ID != 7 || got.Name != "homwe" || got.Key != "homwe:lnk_live_abc" || len(got.Scopes) != 1 {
		t.Errorf("unexpected response %+v", got)
	}
}
