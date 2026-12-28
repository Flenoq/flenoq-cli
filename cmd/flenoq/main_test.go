package main

import (
	"bytes"
	"github.com/Flenoq/flenoq-cli/internal/cli"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health/live" || r.URL.Path == "/health/ready" {
			_, _ = w.Write([]byte(`{"status":"ok"}`))
			return
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Error("missing token")
		}
		if r.Method == "POST" && r.Header.Get("Idempotency-Key") != "stable" {
			t.Error("missing idempotency")
		}
		_, _ = w.Write([]byte(`{"id":"33333333-3333-3333-3333-333333333333","status":"queued"}`))
	}))
	defer srv.Close()
	t.Setenv("FLENOQ_API_URL", srv.URL)
	t.Setenv("FLENOQ_TENANT_ID", "11111111-1111-1111-1111-111111111111")
	t.Setenv("FLENOQ_WORKSPACE_ID", "22222222-2222-2222-2222-222222222222")
	t.Setenv("FLENOQ_API_KEY", "test-token")
	t.Setenv("FLENOQ_CA_FILE", "")
	var out, errs bytes.Buffer
	code := cli.Run([]string{"messages", "send", "--idempotency-key", "stable"}, strings.NewReader(`{"to":"test@example.test","subject":"Hello","html":"Hi"}`), &out, &errs)
	if code != 0 || !strings.Contains(out.String(), "queued") || strings.Contains(out.String(), "test-token") {
		t.Fatalf("send failed: %d %s", code, errs.String())
	}
	out.Reset()
	errs.Reset()
	if code = cli.Run([]string{"messages", "send"}, strings.NewReader("{}"), &out, &errs); code != 2 {
		t.Fatal("missing key accepted")
	}
}

func TestCLIStatusNotReady(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health/ready" {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	defer srv.Close()
	t.Setenv("FLENOQ_API_URL", srv.URL)
	t.Setenv("FLENOQ_TENANT_ID", "")
	t.Setenv("FLENOQ_WORKSPACE_ID", "")
	t.Setenv("FLENOQ_CA_FILE", "")
	var out, errs bytes.Buffer
	if code := cli.Run([]string{"status"}, strings.NewReader(""), &out, &errs); code != 1 || !strings.Contains(out.String(), "FAILED") || strings.Contains(out.String(), "{") {
		t.Fatalf("unready status must be nonzero with readable output: %d", code)
	}
}
