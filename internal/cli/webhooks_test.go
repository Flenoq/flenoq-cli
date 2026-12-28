package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Flenoq/flenoq-cli/internal/client"
)

func TestWebhookCommands(t *testing.T) {
	var method, path, body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.Path
		var b bytes.Buffer
		_, _ = b.ReadFrom(r.Body)
		body = b.String()
		if r.Header.Get("Authorization") != "Bearer test" {
			t.Error("missing authorization")
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	cfg := client.Config{URL: srv.URL, Tenant: "11111111-1111-1111-1111-111111111111", Workspace: "22222222-2222-2222-2222-222222222222", Token: "test"}
	id := "33333333-3333-3333-3333-333333333333"
	input := `{"url":"https://example.test/hook","kinds":["automation.step"],"enabled":true}`
	call := func(args []string, in string) int {
		var out, err bytes.Buffer
		return RunWithConfig(args, strings.NewReader(in), &out, &err, cfg, true)
	}
	cases := []struct {
		args                     []string
		in, method, suffix, body string
	}{
		{[]string{"webhooks", "list"}, "", "GET", "/webhooks", ""},
		{[]string{"webhooks", "create"}, input, "POST", "/webhooks", input},
		{[]string{"webhooks", "update", id}, input, "PUT", "/webhooks/" + id, input},
		{[]string{"webhooks", "delete", id}, "", "DELETE", "/webhooks/" + id, ""},
		{[]string{"webhooks", "rotate", id}, "", "POST", "/webhooks/" + id + "/rotate", ""},
		{[]string{"webhooks", "deliveries", id}, "", "GET", "/webhooks/" + id + "/deliveries", ""},
	}
	for _, tc := range cases {
		if code := call(tc.args, tc.in); code != 0 || method != tc.method || !strings.HasSuffix(path, tc.suffix) || body != tc.body {
			t.Fatalf("%v: %d %s %s %s", tc.args, code, method, path, body)
		}
	}
	if call([]string{"webhooks", "rotate", "../escape"}, "") == 0 {
		t.Fatal("accepted invalid id")
	}
	if call([]string{"webhooks", "create"}, "[]") == 0 {
		t.Fatal("accepted invalid body")
	}
	if call([]string{"webhooks", "delete"}, "") == 0 {
		t.Fatal("accepted missing id")
	}
}
