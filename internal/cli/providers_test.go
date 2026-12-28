package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProviderCLI(t *testing.T) {
	var requests int
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Error("missing authorization")
		}
		if r.Method == "POST" {
			var body map[string]any
			if json.NewDecoder(r.Body).Decode(&body) != nil {
				t.Error("invalid JSON")
			}
			if body["password"] != "private-value" || body["username"] != "user" || body["tls"] != "starttls" {
				t.Error("invalid provider payload")
			}
			_, _ = w.Write([]byte(`{"id":"33333333-3333-3333-3333-333333333333"}`))
		} else {
			_, _ = w.Write([]byte(`{"items":[]}`))
		}
	}))
	defer api.Close()
	t.Setenv("FLENOQ_API_URL", api.URL)
	t.Setenv("FLENOQ_TENANT_ID", "11111111-1111-1111-1111-111111111111")
	t.Setenv("FLENOQ_WORKSPACE_ID", "22222222-2222-2222-2222-222222222222")
	t.Setenv("FLENOQ_API_KEY", "test-key")
	var out, errOut bytes.Buffer
	args := []string{"config", "email-providers", "add", "-t", "smtp", "--name", "Relay", "--host", "smtp.example.test", "--port", "587", "--tls", "starttls", "--auth", "basic", "--auth-username", "user", "--auth-password-stdin", "--from", "sender@example.test"}
	if code := Run(args, strings.NewReader("private-value\n"), &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	if strings.Contains(out.String()+errOut.String(), "private-value") {
		t.Fatal("password printed")
	}
	if code := Run([]string{"config", "email-providers", "list"}, strings.NewReader(""), &out, &errOut); code != 0 {
		t.Fatal(code)
	}
	if requests != 2 {
		t.Fatalf("requests %d", requests)
	}
	args[4] = "smpt"
	if code := Run(args, strings.NewReader("private-value"), &out, &errOut); code == 0 || requests != 2 {
		t.Fatal("invalid type accepted")
	}
	api2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if json.NewDecoder(r.Body).Decode(&body) != nil || body["type"] != "test" || body["from"] != "sender@example.test" || body["password"] != nil {
			t.Error("invalid test provider payload")
		}
		_, _ = w.Write([]byte(`{"id":"33333333-3333-3333-3333-333333333333"}`))
	}))
	defer api2.Close()
	t.Setenv("FLENOQ_API_URL", api2.URL)
	if code := Run([]string{"config", "email-providers", "add", "-t", "test", "--name", "Capture", "--from", "sender@example.test"}, strings.NewReader(""), &out, &errOut); code != 0 {
		t.Fatalf("test provider exit %d: %s", code, errOut.String())
	}
}
