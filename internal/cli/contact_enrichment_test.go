package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Flenoq/flenoq-cli/internal/client"
)

func TestSendContactEnrichment(t *testing.T) {
	var body client.SendRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if e := json.NewDecoder(r.Body).Decode(&body); e != nil {
			t.Error(e)
		}
		_, _ = w.Write([]byte(`{"id":"ok"}`))
	}))
	defer srv.Close()
	cfg := client.Config{URL: srv.URL, Tenant: "11111111-1111-1111-1111-111111111111", Workspace: "22222222-2222-2222-2222-222222222222", Token: "test"}
	id := "33333333-3333-3333-3333-333333333333"
	run := func(args ...string) int {
		var out, err bytes.Buffer
		return RunWithConfig(args, strings.NewReader(""), &out, &err, cfg, true)
	}
	args := []string{"messages", "send", "--to", "a@example.test", "--template-version", id, "--idempotency-key", "stable", "--contact-id", id, "--contact-field", "Name=first_name", "--var", "Name=Override"}
	if code := run(args...); code != 0 || body.ContactEnrichment == nil || body.ContactEnrichment.ContactID != id || body.ContactEnrichment.Fields["Name"] != "first_name" || body.Variables["Name"] != "Override" {
		t.Fatal(code, body)
	}
	if run("messages", "send", "--to", "a@example.test", "--template-version", id, "--idempotency-key", "stable", "--contact-id", id) == 0 {
		t.Fatal("missing field accepted")
	}
}
