package cli

import (
	"bytes"
	"github.com/Flenoq/flenoq-cli/internal/client"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNotificationCommands(t *testing.T) {
	var method, path, body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.Path
		var b bytes.Buffer
		_, _ = b.ReadFrom(r.Body)
		body = b.String()
		_, _ = w.Write([]byte(`{"key":"reset"}`))
	}))
	defer srv.Close()
	cfg := client.Config{URL: srv.URL, Tenant: "11111111-1111-1111-1111-111111111111", Workspace: "22222222-2222-2222-2222-222222222222", Token: "test"}
	run := func(args []string, input string) int {
		var out, err bytes.Buffer
		return RunWithConfig(args, strings.NewReader(input), &out, &err, cfg, true)
	}
	if c := run([]string{"notifications", "list"}, ""); c != 0 || method != "GET" || !strings.HasSuffix(path, "/notifications") {
		t.Fatal("list failed", c)
	}
	if c := run([]string{"notifications", "put", "reset"}, `{"template_version_id":"11111111-1111-1111-1111-111111111111","required_variables":["name"],"enabled":true}`); c != 0 || method != "PUT" || !strings.HasSuffix(path, "/notifications/reset") || !strings.Contains(body, "name") {
		t.Fatal("put failed", c)
	}
	if c := run([]string{"notifications", "put", "../other"}, "{}"); c == 0 {
		t.Fatal("path traversal accepted")
	}
}
