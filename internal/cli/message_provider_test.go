package cli

import (
	"bytes"
	"github.com/Flenoq/flenoq-cli/internal/client"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSendProvider(t *testing.T) {
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || !strings.HasSuffix(r.URL.Path, "/messages") {
			t.Error("unexpected route")
		}
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.WriteHeader(202)
		io.WriteString(w, `{"status":"queued"}`)
	}))
	defer srv.Close()
	cfg := client.Config{URL: srv.URL, Token: "test", Tenant: "11111111-1111-1111-1111-111111111111", Workspace: "22222222-2222-2222-2222-222222222222"}
	var out, errOut bytes.Buffer
	code := RunWithConfig([]string{"messages", "send", "--provider", "SMTP Sandbox", "--idempotency-key", "stable"}, strings.NewReader(`{"to":"a@example.test","subject":"Hi","html":"Hi"}`), &out, &errOut, cfg, true)
	if code != 0 || !strings.Contains(body, `"provider":"SMTP Sandbox"`) {
		t.Fatalf("code=%d body=%s error=%s", code, body, errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if RunWithConfig([]string{"messages", "send", "--provider", "one", "--idempotency-key", "stable"}, strings.NewReader(`{"to":"a@example.test","provider":"two"}`), &out, &errOut, cfg, true) == 0 {
		t.Fatal("duplicate provider accepted")
	}
}
