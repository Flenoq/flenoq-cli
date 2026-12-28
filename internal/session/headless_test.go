package session

import (
	"context"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestHeadlessBootstrap(t *testing.T) {
	var calls []string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.URL.Path)
		if r.Header.Get("Origin") != "https://"+r.Host {
			t.Error("wrong origin")
		}
		switch r.URL.Path {
		case "/auth/bootstrap/token":
			http.SetCookie(w, &http.Cookie{Name: "__Host-flenoq-setup", Value: "setup", Path: "/", Secure: true})
		case "/auth/bootstrap/owner":
			if _, err := r.Cookie("__Host-flenoq-setup"); err != nil {
				t.Error("missing setup cookie")
			}
			http.SetCookie(w, &http.Cookie{Name: "__Host-flenoq-session", Value: "session", Path: "/", Secure: true})
			http.SetCookie(w, &http.Cookie{Name: "__Host-flenoq-csrf", Value: "csrf", Path: "/", Secure: true})
		case "/auth/bootstrap/tenant":
			if r.Header.Get("X-CSRF-Token") != "csrf" {
				t.Error("missing CSRF")
			}
			json.NewEncoder(w).Encode(map[string]string{"id": "tenant"})
		case "/auth/bootstrap/finish", "/auth/logout":
			if r.Header.Get("X-CSRF-Token") != "csrf" {
				t.Error("missing CSRF")
			}
			w.WriteHeader(204)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	ca := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FLENOQ_CA_FILE", ca)
	id, err := Bootstrap(context.Background(), srv.URL, "token", "owner@example.test", "tenant", "workspace", func() (string, error) { return "password", nil })
	if err != nil || id != "tenant" || len(calls) != 5 {
		t.Fatalf("bootstrap %s %v %v", id, err, calls)
	}
}

func TestHeadlessLoginRejectsAmbiguousWorkspace(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/auth/local", "/auth/logout":
			w.WriteHeader(204)
		case "/auth/oauth/authorize":
			http.Redirect(w, r, "/oauth/consent?request=test", 303)
		case "/v1/mcp/consent/test":
			json.NewEncoder(w).Encode(map[string]any{"workspaces": []map[string]string{
				{"tenant_id": "tenant1", "id": "ws1", "name": "one"},
				{"tenant_id": "tenant2", "id": "ws2", "name": "two"},
			}})
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			w.WriteHeader(500)
		}
	}))
	defer srv.Close()
	ca := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FLENOQ_CA_FILE", ca)
	_, err := LocalLogin(context.Background(), srv.URL, "a", "b", "", "messages:read", "", "", func(string, string, string, string) bool { t.Fatal("ambiguous workspace approved"); return false })
	if err == nil {
		t.Fatal("expected selection error")
	}
}

func TestCreateWorkspaceLocalSession(t *testing.T) {
	const tenant = "11111111-1111-4111-8111-111111111111"
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/auth/local":
			http.SetCookie(w, &http.Cookie{Name: "__Host-flenoq-session", Value: "session", Path: "/", Secure: true})
			http.SetCookie(w, &http.Cookie{Name: "__Host-flenoq-csrf", Value: "csrf", Path: "/", Secure: true})
			w.WriteHeader(204)
		case "/v1/tenants":
			json.NewEncoder(w).Encode([]Tenant{{ID: tenant, Name: "Acme", Role: "owner"}})
		case "/v1/tenants/" + tenant + "/workspaces":
			if r.Method != "POST" || r.Header.Get("X-CSRF-Token") != "csrf" {
				t.Error("missing CSRF")
			}
			json.NewEncoder(w).Encode(map[string]string{"id": "workspace"})
		case "/auth/logout":
			w.WriteHeader(204)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(500)
		}
	}))
	defer srv.Close()
	ca := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FLENOQ_CA_FILE", ca)
	id, err := CreateWorkspace(context.Background(), srv.URL, "owner", "password", "", "Acme", "test")
	if err != nil || id != "workspace" {
		t.Fatalf("create workspace: %s %v", id, err)
	}
	if _, err = CreateWorkspace(context.Background(), srv.URL, "owner", "password", "", "../other", "test"); err == nil {
		t.Fatal("invalid tenant accepted")
	}
}

func TestIdentityLoginWithoutWorkspace(t *testing.T) {
	const tenant = "11111111-1111-4111-8111-111111111111"
	loggedOut := false
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/auth/local":
			http.SetCookie(w, &http.Cookie{Name: "__Host-flenoq-session", Value: "session", Path: "/", Secure: true})
			http.SetCookie(w, &http.Cookie{Name: "__Host-flenoq-csrf", Value: "csrf", Path: "/", Secure: true})
			w.WriteHeader(204)
		case "/auth/oauth/authorize":
			http.Redirect(w, r, "/oauth/consent?request=test", 303)
		case "/v1/mcp/consent/test":
			json.NewEncoder(w).Encode(map[string]any{"workspaces": []any{}})
		case "/v1/tenants":
			if _, err := r.Cookie("__Host-flenoq-session"); err != nil {
				t.Error("missing session")
			}
			json.NewEncoder(w).Encode([]Tenant{{ID: tenant, Name: "test", Role: "owner"}})
		case "/v1/tenants/" + tenant + "/workspaces":
			if r.Method == "GET" {
				json.NewEncoder(w).Encode([]Workspace{{ID: "workspace", Name: "test", State: "active"}})
				return
			}
			if r.Header.Get("X-CSRF-Token") != "csrf" {
				t.Error("missing CSRF")
			}
			json.NewEncoder(w).Encode(map[string]string{"id": "workspace"})
		case "/auth/logout":
			loggedOut = true
			w.WriteHeader(204)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(500)
		}
	}))
	defer srv.Close()
	ca := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FLENOQ_CA_FILE", ca)
	tok, err := LocalLogin(context.Background(), srv.URL, "owner", "password", "", "messages:read", "", "", nil)
	if err != nil || !tok.Identity || loggedOut {
		t.Fatalf("identity login failed: %v", err)
	}
	tenants, err := IdentityTenants(context.Background(), tok)
	if err != nil || len(tenants) != 1 {
		t.Fatalf("tenants: %v", err)
	}
	workspaces, err := IdentityWorkspaces(context.Background(), tok)
	if err != nil || len(workspaces) != 1 || workspaces[0].State != "active" || workspaces[0].Tenant != tenant {
		t.Fatalf("workspaces: %v %v", workspaces, err)
	}
	id, err := IdentityCreateWorkspace(context.Background(), tok, tenant, "test")
	if err != nil || id != "workspace" {
		t.Fatalf("workspace: %v", err)
	}
	if err = RevokeIdentity(context.Background(), tok); err != nil || !loggedOut {
		t.Fatalf("logout: %v", err)
	}
}
