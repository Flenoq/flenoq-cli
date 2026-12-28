package cli

import (
	"bytes"
	"github.com/Flenoq/flenoq-cli/internal/client"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCampaignCommands(t *testing.T) {
	var method, path, key string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path, key = r.Method, r.URL.RequestURI(), r.Header.Get("Idempotency-Key")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	cfg := client.Config{URL: srv.URL, Tenant: "11111111-1111-1111-1111-111111111111", Workspace: "22222222-2222-2222-2222-222222222222", Token: "test"}
	id := "33333333-3333-3333-3333-333333333333"
	tests := []struct {
		args                    []string
		body, method, path, key string
	}{
		{[]string{"campaigns", "list"}, "", "GET", "/campaigns?cursor=", ""},
		{[]string{"campaigns", "create"}, `{"name":"News"}`, "POST", "/campaigns", ""},
		{[]string{"campaigns", "schedule", id}, "", "POST", "/campaigns/" + id + "/schedule", ""},
		{[]string{"campaigns", "report", id, "--variant", "a"}, "", "GET", "/campaigns/" + id + "/report?variant=a", ""},
		{[]string{"campaigns", "test", id, "--idempotency-key", "stable"}, `{"to":"test@example.com"}`, "POST", "/campaigns/" + id + "/test", "stable"},
	}
	for _, tc := range tests {
		var out, errOut bytes.Buffer
		if RunWithConfig(tc.args, strings.NewReader(tc.body), &out, &errOut, cfg, true) != 0 || method != tc.method || !strings.HasSuffix(path, tc.path) || key != tc.key {
			t.Fatalf("%v: %s %s key=%q: %s", tc.args, method, path, key, errOut.String())
		}
	}
}
