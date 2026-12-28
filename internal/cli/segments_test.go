package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Flenoq/flenoq-cli/internal/client"
)

func TestEventAndSegmentCommands(t *testing.T) {
	var method, path, body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.RequestURI()
		b := new(bytes.Buffer)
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
	tests := []struct {
		args                      []string
		input, method, path, body string
	}{
		{[]string{"events", "create"}, `{"contact_id":"` + id + `","name":"purchase"}`, "POST", "/events", "purchase"},
		{[]string{"events", "list", id, "--cursor", "a+b"}, "", "GET", "/contacts/" + id + "/events?cursor=a%2Bb", ""},
		{[]string{"segments", "list", "--cursor", "abc"}, "", "GET", "/segments?cursor=abc", ""},
		{[]string{"segments", "create"}, `{"name":"News","rules":{"op":"and","rules":[]}}`, "POST", "/segments", "News"},
		{[]string{"segments", "preview"}, `{"rules":{"op":"and","rules":[]}}`, "POST", "/segments/preview", "rules"},
		{[]string{"segments", "update", id}, `{"name":"News","rules":{}}`, "PUT", "/segments/" + id, "News"},
		{[]string{"segments", "get", id}, "", "GET", "/segments/" + id, ""},
		{[]string{"segments", "delete", id}, "", "DELETE", "/segments/" + id, ""},
		{[]string{"segments", "members", id, "--cursor", "abc"}, "", "GET", "/segments/" + id + "/members?cursor=abc", ""},
		{[]string{"segments", "members", id, "--eligible-only"}, "", "GET", "/segments/" + id + "/members?cursor=&eligible_only=true", ""},
	}
	for _, tc := range tests {
		var out, errOut bytes.Buffer
		code := RunWithConfig(tc.args, strings.NewReader(tc.input), &out, &errOut, cfg, true)
		if code != 0 || method != tc.method || !strings.HasSuffix(path, tc.path) || !strings.Contains(body, tc.body) {
			t.Fatalf("%v: code %d, %s %s, error %s", tc.args, code, method, path, errOut.String())
		}
	}
	for _, args := range [][]string{{"segments", "get", "../other"}, {"events", "create"}, {"segments", "preview"}} {
		var out, errOut bytes.Buffer
		if RunWithConfig(args, strings.NewReader("{"), &out, &errOut, cfg, true) == 0 {
			t.Fatalf("invalid input accepted: %v", args)
		}
	}
}
