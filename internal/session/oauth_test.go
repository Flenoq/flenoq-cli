package session

import (
	"context"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoginRefreshAndRevoke(t *testing.T) {
	var origin, expectedChallenge string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/auth/oauth/register":
			var body struct {
				Redirects []string `json:"redirect_uris"`
			}
			if json.NewDecoder(r.Body).Decode(&body) != nil || len(body.Redirects) != 1 || !strings.HasPrefix(body.Redirects[0], "http://127.0.0.1:") {
				t.Error("invalid registration")
			}
			fmt.Fprint(w, `{"client_id":"client"}`)
		case "/auth/oauth/token":
			_ = r.ParseForm()
			if r.Form.Get("resource") != origin+"/v1" || r.Form.Get("client_id") != "Zyw6AcpXSFAICnNLOGOwp_WhBA_hatNdl2j5CZVozSA" {
				t.Error("invalid audience")
			}
			if r.Form.Get("grant_type") == "authorization_code" && challenge(r.Form.Get("code_verifier")) != expectedChallenge {
				t.Error("invalid PKCE")
			}
			if r.Form.Get("grant_type") == "refresh_token" && r.Form.Get("refresh_token") != "refresh" {
				t.Error("invalid refresh")
			}
			fmt.Fprint(w, `{"access_token":"access","refresh_token":"refresh","token_type":"Bearer","expires_in":900,"tenant_id":"11111111-1111-1111-1111-111111111111","workspace_id":"22222222-2222-2222-2222-222222222222"}`)
		case "/auth/oauth/revoke":
			_ = r.ParseForm()
			if r.Form.Get("resource") != origin+"/v1" || r.Form.Get("token") != "refresh" {
				t.Error("invalid revoke")
			}
			w.WriteHeader(200)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	origin = srv.URL
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	open := func(raw string) error {
		u, e := url.Parse(raw)
		if e != nil {
			return e
		}
		q := u.Query()
		if q.Get("resource") != origin+"/v1" || q.Get("code_challenge_method") != "S256" {
			t.Error("invalid authorization")
		}
		expectedChallenge = q.Get("code_challenge")
		cb := q.Get("redirect_uri")
		bad, e := http.Get(cb + "?state=bad&iss=" + url.QueryEscape(origin) + "&code=code")
		if e != nil {
			return e
		}
		bad.Body.Close()
		if bad.StatusCode != 400 {
			t.Error("invalid state accepted")
		}
		res, e := http.Get(cb + "?" + url.Values{"state": {q.Get("state")}, "iss": {origin}, "code": {"code"}}.Encode())
		if e != nil {
			return e
		}
		res.Body.Close()
		return nil
	}
	token, e := Login(ctx, origin, "messages:send", ioDiscard{}, open)
	if e != nil || token.Origin != origin || token.Access != "access" {
		t.Fatal("login failed", e)
	}
	fresh, e := Refresh(ctx, origin, token)
	if e != nil || fresh.Workspace != token.Workspace {
		t.Fatal("refresh failed", e)
	}
	if e = Revoke(ctx, origin, fresh); e != nil {
		t.Fatal(e)
	}
}

type ioDiscard struct{}

func (ioDiscard) Write(p []byte) (int, error) { return len(p), nil }
func TestScopeValidation(t *testing.T) {
	for _, s := range []string{"", "keys:manage", "messages:read messages:read"} {
		if ValidScopes(s) {
			t.Fatal("invalid scopes accepted")
		}
	}
	if !ValidScopes(DefaultScopes) {
		t.Fatal("default scopes invalid")
	}
}

func TestOAuthCustomCA(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/oauth/token" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `{"access_token":"access","refresh_token":"refresh","token_type":"Bearer","expires_in":900,"tenant_id":"11111111-1111-1111-1111-111111111111","workspace_id":"22222222-2222-2222-2222-222222222222"}`)
	}))
	defer srv.Close()
	t.Setenv("FLENOQ_CA_FILE", "")
	_, e := Refresh(context.Background(), srv.URL, Token{ClientID: "client", Refresh: "refresh"})
	if e == nil || !strings.Contains(e.Error(), "TLS certificate verification failed") {
		t.Fatal("untrusted certificate must fail", e)
	}
	path := filepath.Join(t.TempDir(), "ca.pem")
	if e = os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}), 0600); e != nil {
		t.Fatal(e)
	}
	t.Setenv("FLENOQ_CA_FILE", path)
	token, e := Refresh(context.Background(), srv.URL, Token{ClientID: "client", Refresh: "refresh"})
	if e != nil || token.Access != "access" {
		t.Fatal("custom CA must work", e)
	}
	t.Setenv("FLENOQ_CA_FILE", filepath.Join(t.TempDir(), "missing"))
	if _, e = Refresh(context.Background(), srv.URL, Token{}); e == nil {
		t.Fatal("missing CA must fail")
	}
}
