package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Flenoq/flenoq-cli/internal/client"
)

func TestAuditAndRetentionCommands(t *testing.T) {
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
	id := "33333333-3333-3333-3333-333333333333"
	call := func(args ...string) int {
		var out, err bytes.Buffer
		return RunWithConfig(args, strings.NewReader(""), &out, &err, cfg, true)
	}
	cases := []struct {
		args                        []string
		method, suffix, query, body string
	}{
		{[]string{"audit", "list", "--limit", "10", "--actor", id}, "GET", "/audit", "actor=" + id + "&limit=10", ""},
		{[]string{"retention", "list"}, "GET", "/retention", "", ""},
		{[]string{"retention", "jobs"}, "GET", "/retention-jobs", "", ""},
		{[]string{"retention", "policy", "tracking", "--days", "30"}, "PUT", "/retention/tracking", "", `{"days":30,"inherit":false}`},
		{[]string{"retention", "policy", "tracking", "--inherit"}, "PUT", "/retention/tracking", "", `{"days":null,"inherit":true}`},
		{[]string{"retention", "policy", "tracking", "--disable"}, "PUT", "/retention/tracking", "", `{"days":null,"inherit":false}`},
		{[]string{"retention", "preview", "message-content"}, "POST", "/retention/message-content/preview", "", ""},
		{[]string{"retention", "confirm", id}, "POST", "/retention-jobs/" + id + "/confirm", "", ""},
		{[]string{"retention", "cancel", id}, "POST", "/retention-jobs/" + id + "/cancel", "", ""},
		{[]string{"retention", "execute", id}, "POST", "/retention-jobs/" + id + "/execute", "", ""},
	}
	for _, tc := range cases {
		if code := call(tc.args...); code != 0 || method != tc.method || !strings.HasSuffix(path, tc.suffix) || query != tc.query || body != tc.body {
			t.Fatalf("%v: %d %s %s %s %s", tc.args, code, method, path, query, body)
		}
	}
	for _, args := range [][]string{{"retention", "policy", "tracking"}, {"retention", "policy", "tracking", "--days", "-1"}, {"retention", "policy", "tracking", "--inherit", "--disable"}, {"retention", "preview", "../x"}, {"retention", "execute", "../x"}, {"audit", "list", "--limit", "201"}} {
		if call(args...) == 0 {
			t.Fatal("accepted invalid request", args)
		}
	}
}
