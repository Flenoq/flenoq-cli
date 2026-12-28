package cli

import (
	"bytes"
	"github.com/Flenoq/flenoq-cli/internal/client"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBlockCommands(t *testing.T) {
	var method, path, query, body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path, query = r.Method, r.URL.Path, r.URL.RawQuery
		var b bytes.Buffer
		_, _ = b.ReadFrom(r.Body)
		body = b.String()
		_, _ = w.Write([]byte(`{"key":"header","version":1}`))
	}))
	defer srv.Close()
	cfg := client.Config{URL: srv.URL, Tenant: "11111111-1111-1111-1111-111111111111", Workspace: "22222222-2222-2222-2222-222222222222", Token: "test"}
	run := func(args []string, in string) int {
		var out, err bytes.Buffer
		return RunWithConfig(args, strings.NewReader(in), &out, &err, cfg, true)
	}
	if c := run([]string{"blocks", "put", "header"}, "<mj-section />"); c != 0 || method != "PUT" || !strings.HasSuffix(path, "/blocks/header") || !strings.Contains(body, "mj-section") {
		t.Fatal("put", c)
	}
	if c := run([]string{"blocks", "get", "header", "--version", "2"}, ""); c != 0 || method != "GET" || query != "version=2" {
		t.Fatal("get", c)
	}
	if c := run([]string{"blocks", "list"}, ""); c != 0 || !strings.HasSuffix(path, "/blocks") {
		t.Fatal("list", c)
	}
	if c := run([]string{"blocks", "put", "../other"}, "x"); c == 0 {
		t.Fatal("path traversal")
	}
}
