package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Flenoq/flenoq-cli/internal/client"
)

func TestCampaignSourcesAndWebVersion(t *testing.T) {
	var method, path, body, key string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path, key = r.Method, r.URL.Path, r.Header.Get("Idempotency-Key")
		var b bytes.Buffer
		_, _ = b.ReadFrom(r.Body)
		body = b.String()
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	cfg := client.Config{URL: srv.URL, Tenant: "11111111-1111-1111-1111-111111111111", Workspace: "22222222-2222-2222-2222-222222222222", Token: "test"}
	id := "33333333-3333-3333-3333-333333333333"
	input := `{"name":"CRM","url":"https://example.test/data","bearer_token":"private-token"}`
	call := func(args []string, in string) (int, string) {
		var out, err bytes.Buffer
		code := RunWithConfig(args, strings.NewReader(in), &out, &err, cfg, true)
		return code, out.String() + err.String()
	}
	cases := []struct {
		args                     []string
		in, method, suffix, body string
	}{
		{[]string{"config", "campaign-data-sources", "list"}, "", "GET", "/campaign-data-sources", ""},
		{[]string{"config", "campaign-data-sources", "add"}, input, "POST", "/campaign-data-sources", input},
		{[]string{"config", "campaign-data-sources", "update", id}, input, "PUT", "/campaign-data-sources/" + id, input},
		{[]string{"config", "campaign-data-sources", "delete", id}, "", "DELETE", "/campaign-data-sources/" + id, ""},
		{[]string{"delivery", "web-version", "get"}, "", "GET", "/delivery/web-version", ""},
		{[]string{"delivery", "web-version", "set"}, `{"enabled":true}`, "PUT", "/delivery/web-version", `{"enabled":true}`},
	}
	for _, tc := range cases {
		code, out := call(tc.args, tc.in)
		if code != 0 || method != tc.method || !strings.HasSuffix(path, tc.suffix) || body != tc.body || strings.Contains(out, "private-token") {
			t.Fatalf("%v: %d %s %s", tc.args, code, method, path)
		}
	}
	code, _ := call([]string{"messages", "send", "--to", "a@example.test", "--template-version", id, "--idempotency-key", "stable", "--web-version"}, "")
	if code != 0 || method != "POST" || !strings.HasSuffix(path, "/messages") || key != "stable" || !strings.Contains(body, `"web_version":true`) {
		t.Fatal(code, method, path, body)
	}
	code, _ = call([]string{"config", "campaign-data-sources", "delete", "../escape"}, "")
	if code == 0 {
		t.Fatal("invalid id")
	}
	code, _ = call([]string{"config", "campaign-data-sources", "add"}, "[]")
	if code == 0 {
		t.Fatal("invalid input")
	}
}
