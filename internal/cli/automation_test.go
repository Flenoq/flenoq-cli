package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Flenoq/flenoq-cli/internal/client"
)

func TestAutomationAndAnalyticsCommands(t *testing.T) {
	var method, path, query, body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path, query = r.Method, r.URL.Path, r.URL.RawQuery
		var b bytes.Buffer
		_, _ = b.ReadFrom(r.Body)
		body = b.String()
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	cfg := client.Config{URL: srv.URL, Tenant: "11111111-1111-1111-1111-111111111111", Workspace: "22222222-2222-2222-2222-222222222222", Token: "test"}
	flow := "33333333-3333-3333-3333-333333333333"
	run := "44444444-4444-4444-4444-444444444444"
	call := func(args []string, in string) int {
		var out, err bytes.Buffer
		return RunWithConfig(args, strings.NewReader(in), &out, &err, cfg, true)
	}
	cases := []struct {
		args                            []string
		in, method, suffix, query, body string
	}{
		{[]string{"automations", "list", "--cursor", flow}, "", "GET", "/automations", "cursor=" + flow, ""},
		{[]string{"automations", "create"}, `{"name":"Welcome"}`, "POST", "/automations", "", `{"name":"Welcome"}`},
		{[]string{"automations", "update", flow}, `{"name":"New"}`, "PUT", "/automations/" + flow, "", `{"name":"New"}`},
		{[]string{"automations", "cancel", flow, run}, "", "POST", "/automations/" + flow + "/runs/" + run + "/cancel", "", ""},
		{[]string{"web-analytics", "report", "--group", "campaign", "--campaign", "spring sale"}, "", "GET", "/web-analytics/report", "campaign=spring+sale&group=campaign", ""},
		{[]string{"web-analytics", "set-settings"}, `{"enabled":false}`, "PUT", "/web-analytics/settings", "", `{"enabled":false}`},
		{[]string{"web-analytics", "identify"}, `{"contact_id":"x"}`, "POST", "/web-analytics/identify", "", `{"contact_id":"x"}`},
		{[]string{"web-analytics", "delete-annotation", flow}, "", "DELETE", "/web-analytics/annotations/" + flow, "", ""},
	}
	for _, tc := range cases {
		if code := call(tc.args, tc.in); code != 0 || method != tc.method || !strings.HasSuffix(path, tc.suffix) || query != tc.query || body != tc.body {
			t.Fatalf("%v: %d %s %s %s %s", tc.args, code, method, path, query, body)
		}
	}
	if call([]string{"automations", "get", "../escape"}, "") == 0 {
		t.Fatal("accepted invalid id")
	}
	if call([]string{"automations", "create"}, "[]") == 0 {
		t.Fatal("accepted non-object")
	}
	if call([]string{"web-analytics", "set-settings"}, "{") == 0 {
		t.Fatal("accepted invalid JSON")
	}
}
