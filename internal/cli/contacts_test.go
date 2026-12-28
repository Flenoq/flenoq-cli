package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Flenoq/flenoq-cli/internal/client"
)

func TestContactCommands(t *testing.T) {
	var method, path, body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		path = r.URL.RequestURI()
		b := new(bytes.Buffer)
		_, _ = b.ReadFrom(r.Body)
		body = b.String()
		if r.Header.Get("Authorization") != "Bearer test" {
			t.Error("missing auth")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	cfg := client.Config{URL: srv.URL, Tenant: "11111111-1111-1111-1111-111111111111", Workspace: "22222222-2222-2222-2222-222222222222", Token: "test"}
	var out, errOut bytes.Buffer
	code := RunWithConfig([]string{"contacts", "upsert"}, strings.NewReader(`{"email":"a@example.test","profile":{}}`), &out, &errOut, cfg, true)
	if code != 0 || method != "POST" || !strings.HasSuffix(path, "/contacts") || !strings.Contains(body, "a@example.test") {
		t.Fatalf("upsert failed: %d %s %s", code, method, path)
	}
	code = RunWithConfig([]string{"contacts", "get", "../other"}, strings.NewReader(""), &out, &errOut, cfg, true)
	if code == 0 {
		t.Fatal("path traversal accepted")
	}
	code = RunWithConfig([]string{"contacts", "upsert"}, strings.NewReader("{"), &out, &errOut, cfg, true)
	if code == 0 {
		t.Fatal("invalid JSON accepted")
	}
}
