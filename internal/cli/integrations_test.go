package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Flenoq/flenoq-cli/internal/client"
)

func TestTurnstileCommands(t *testing.T) {
	var method, path, body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.Path
		var b bytes.Buffer
		_, _ = b.ReadFrom(r.Body)
		body = b.String()
		_, _ = w.Write([]byte(`{"enabled":true}`))
	}))
	defer srv.Close()
	cfg := client.Config{URL: srv.URL, Tenant: "11111111-1111-1111-1111-111111111111", Workspace: "22222222-2222-2222-2222-222222222222", Token: "test"}
	call := func(op, input string) int {
		var out, err bytes.Buffer
		return RunWithConfig([]string{"integrations", "turnstile", op}, strings.NewReader(input), &out, &err, cfg, true)
	}
	input := `{"site_key":"public-key","secret":"private-key","hostname":"example.com","enabled":true}`
	for _, tc := range []struct{ op, in, method, body string }{{"get", "", "GET", ""}, {"set", input, "PUT", input}, {"delete", "", "DELETE", ""}} {
		if code := call(tc.op, tc.in); code != 0 || method != tc.method || !strings.HasSuffix(path, "/integrations/turnstile") || body != tc.body {
			t.Fatal(tc.op, code, method, path)
		}
	}
	if call("set", "[]") == 0 {
		t.Fatal("invalid configuration accepted")
	}
}
