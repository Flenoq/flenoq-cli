package session

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/Flenoq/flenoq-cli/internal/client"
)

const DefaultScopes = "messages:read templates:read"

func random() (string, error) {
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		return "", e
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
func challenge(v string) string {
	h := sha256.Sum256([]byte(v))
	return base64.RawURLEncoding.EncodeToString(h[:])
}
func ValidScopes(raw string) bool {
	allowed := map[string]bool{"campaigns:read": true, "campaigns:write": true, "messages:read": true, "messages:send": true, "test:read": true, "test:manage": true, "templates:read": true, "templates:write": true, "providers:read": true, "providers:manage": true, "contacts:read": true, "contacts:write": true, "contacts:erase": true, "lists:read": true, "lists:write": true, "events:read": true, "events:write": true, "segments:read": true, "segments:write": true, "tracking:read": true, "tracking:manage": true, "assets:read": true, "assets:write": true, "webhooks:read": true, "webhooks:manage": true, "automations:reply": true, "automations:read": true, "automations:write": true, "analytics:read": true, "analytics:write": true, "integrations:manage": true, "audit:read": true, "retention:manage": true}
	seen := map[string]bool{}
	for _, s := range strings.Fields(raw) {
		if !allowed[s] || seen[s] {
			return false
		}
		seen[s] = true
	}
	return len(seen) > 0
}

func post(ctx context.Context, base, path, content string, body io.Reader, out any) error {
	httpClient, e := client.NewHTTPClient(os.Getenv("FLENOQ_CA_FILE"))
	if e != nil {
		return e
	}
	defer httpClient.CloseIdleConnections()
	req, e := http.NewRequestWithContext(ctx, "POST", base+path, body)
	if e != nil {
		return errors.New("invalid OAuth request")
	}
	req.Header.Set("Content-Type", content)
	res, e := httpClient.Do(req)
	if e != nil {
		var unknown x509.UnknownAuthorityError
		var hostname x509.HostnameError
		var invalid x509.CertificateInvalidError
		if errors.As(e, &unknown) || errors.As(e, &hostname) || errors.As(e, &invalid) {
			return errors.New("OAuth TLS certificate verification failed; check the certificate and FLENOQ_CA_FILE")
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("OAuth server unavailable")
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("OAuth operation failed (HTTP %d)", res.StatusCode)
	}
	if out != nil && json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(out) != nil {
		return errors.New("invalid OAuth response")
	}
	return nil
}

type tokenResponse struct {
	Access    string `json:"access_token"`
	Refresh   string `json:"refresh_token"`
	Type      string `json:"token_type"`
	Expires   int    `json:"expires_in"`
	Tenant    string `json:"tenant_id"`
	Workspace string `json:"workspace_id"`
}

func exchange(ctx context.Context, base, clientID string, form url.Values) (Token, error) {
	var r tokenResponse
	form.Set("client_id", clientID)
	form.Set("resource", base+"/v1")
	if e := post(ctx, base, "/auth/oauth/token", "application/x-www-form-urlencoded", strings.NewReader(form.Encode()), &r); e != nil {
		return Token{}, e
	}
	if r.Type != "Bearer" || r.Access == "" || r.Refresh == "" || r.Expires < 1 || r.Tenant == "" || r.Workspace == "" {
		return Token{}, errors.New("invalid OAuth token response")
	}
	return Token{Origin: base, ClientID: clientID, Access: r.Access, Refresh: r.Refresh, Expires: time.Now().Add(time.Duration(r.Expires) * time.Second), Tenant: r.Tenant, Workspace: r.Workspace}, nil
}
func Browser(raw string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", raw)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", raw)
	default:
		cmd = exec.Command("xdg-open", raw)
	}
	if e := cmd.Start(); e != nil {
		return e
	}
	go cmd.Wait()
	return nil
}

// Login uses a loopback callback, state, PKCE S256 and issuer validation.
func Login(ctx context.Context, base, scopes string, notice io.Writer, open func(string) error) (Token, error) {
	base = strings.TrimRight(base, "/")
	if _, e := client.New(client.Config{URL: base, CAFile: os.Getenv("FLENOQ_CA_FILE")}); e != nil {
		return Token{}, e
	}
	if !ValidScopes(scopes) {
		return Token{}, errors.New("invalid URL or scopes")
	}
	ln, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		return Token{}, e
	}
	defer ln.Close()
	redirect := "http://" + ln.Addr().String() + "/callback"
	// Public client pre-registered by Flenoq; no per-login registration.
	const clientID = "Zyw6AcpXSFAICnNLOGOwp_WhBA_hatNdl2j5CZVozSA"
	state, e := random()
	if e != nil {
		return Token{}, e
	}
	verifier, e := random()
	if e != nil {
		return Token{}, e
	}
	type result struct {
		code   string
		denied bool
	}
	results := make(chan result, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if subtle.ConstantTimeCompare([]byte(q.Get("state")), []byte(state)) != 1 || q.Get("iss") != base || (q.Get("code") == "" && q.Get("error") == "") {
			http.Error(w, "Invalid callback", 400)
			return
		}
		select {
		case results <- result{code: q.Get("code"), denied: q.Get("error") != ""}:
		default:
		}
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprint(w, "You can close this window.")
	})
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go server.Serve(ln)
	defer server.Close()
	q := url.Values{"client_id": {clientID}, "redirect_uri": {redirect}, "response_type": {"code"}, "state": {state}, "code_challenge": {challenge(verifier)}, "code_challenge_method": {"S256"}, "resource": {base + "/v1"}, "scope": {scopes}}
	authURL := base + "/auth/oauth/authorize?" + q.Encode()
	fmt.Fprintln(notice, "Open this URL to authorize access:", authURL)
	if open != nil {
		_ = open(authURL)
	}
	select {
	case <-ctx.Done():
		return Token{}, errors.New("login cancelled or timed out")
	case r := <-results:
		if r.denied {
			return Token{}, errors.New("authorization denied")
		}
		return exchange(ctx, base, clientID, url.Values{"grant_type": {"authorization_code"}, "code": {r.code}, "redirect_uri": {redirect}, "code_verifier": {verifier}})
	}
}
func Refresh(ctx context.Context, base string, t Token) (Token, error) {
	return exchange(ctx, base, t.ClientID, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {t.Refresh}})
}
func Revoke(ctx context.Context, base string, t Token) error {
	if t.Identity {
		return RevokeIdentity(ctx, t)
	}
	f := url.Values{"client_id": {t.ClientID}, "token": {t.Refresh}, "resource": {base + "/v1"}}
	return post(ctx, base, "/auth/oauth/revoke", "application/x-www-form-urlencoded", strings.NewReader(f.Encode()), nil)
}

// Prevent accidental credential disclosure when a profile URL is edited.
func OpenBrowser(raw string) error {
	if os.Getenv("FLENOQ_NO_BROWSER") == "1" {
		return nil
	}
	return Browser(raw)
}
