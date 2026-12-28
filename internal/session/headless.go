package session

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/Flenoq/flenoq-cli/internal/client"
)

type localSession struct {
	base string
	http *http.Client
	jar  http.CookieJar
}

func newLocalSession(base string) (*localSession, error) {
	base = strings.TrimRight(base, "/")
	if _, err := client.New(client.Config{URL: base, CAFile: os.Getenv("FLENOQ_CA_FILE")}); err != nil {
		return nil, err
	}
	if !strings.HasPrefix(base, "https://") {
		return nil, errors.New("local authentication requires HTTPS")
	}
	h, err := client.NewHTTPClient(os.Getenv("FLENOQ_CA_FILE"))
	if err != nil {
		return nil, err
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	h.Jar = jar
	return &localSession{base, h, jar}, nil
}

func (s *localSession) call(ctx context.Context, method, path string, body any, out any) (int, http.Header, error) {
	var data io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		data = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, s.base+path, data)
	if err != nil {
		return 0, nil, errors.New("invalid request")
	}
	req.Header.Set("Origin", s.base)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	u, _ := url.Parse(s.base)
	for _, c := range s.jar.Cookies(u) {
		if c.Name == "__Host-flenoq-csrf" {
			req.Header.Set("X-CSRF-Token", c.Value)
		}
	}
	res, err := s.http.Do(req)
	if err != nil {
		var authority x509.UnknownAuthorityError
		var hostname x509.HostnameError
		var certificate x509.CertificateInvalidError
		if errors.As(err, &authority) || errors.As(err, &hostname) || errors.As(err, &certificate) {
			return 0, nil, errors.New("TLS certificate verification failed; check the server certificate or FLENOQ_CA_FILE")
		}
		return 0, nil, errors.New("Flenoq connection failed")
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		return res.StatusCode, nil, fmt.Errorf("Flenoq operation failed (HTTP %d)", res.StatusCode)
	}
	if out != nil && json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(out) != nil {
		return res.StatusCode, nil, errors.New("invalid Flenoq response")
	}
	return res.StatusCode, res.Header, nil
}
func (s *localSession) close(ctx context.Context) {
	_, _, _ = s.call(ctx, "POST", "/auth/logout", nil, nil)
	s.http.CloseIdleConnections()
}

// Bootstrap follows the same staged installation API as the web console.
func Bootstrap(ctx context.Context, base, token, email, tenant, workspace string, passwordPrompt func() (string, error)) (string, error) {
	s, err := newLocalSession(base)
	if err != nil {
		return "", err
	}
	defer s.close(ctx)
	post := func(path string, b any, out any) error { _, _, e := s.call(ctx, "POST", path, b, out); return e }
	if err = post("/auth/bootstrap/token", map[string]string{"token": token}, nil); err != nil {
		return "", err
	}
	if passwordPrompt == nil {
		return "", errors.New("owner password required")
	}
	password, err := passwordPrompt()
	if err != nil {
		return "", err
	}
	if err = post("/auth/bootstrap/owner", map[string]string{"email": email, "password": password}, nil); err != nil {
		return "", err
	}
	var result struct {
		ID string `json:"id"`
	}
	if err = post("/auth/bootstrap/tenant", map[string]string{"name": tenant}, &result); err != nil {
		return "", err
	}
	if err = post("/auth/bootstrap/finish", map[string]string{"workspace": workspace}, nil); err != nil {
		return "", err
	}
	return result.ID, nil
}

// LocalLogin uses the normal OAuth authorization code + PKCE grant. Consent is
// explicitly supplied by the CLI caller, never inferred from a password.
func LocalLogin(ctx context.Context, base, email, password, code, scopes, tenant, workspace string, approve func(string, string, string, string) bool) (Token, error) {
	var zero Token
	if !ValidScopes(scopes) {
		return zero, errors.New("invalid scopes")
	}
	s, err := newLocalSession(base)
	if err != nil {
		return zero, err
	}
	keepSession := false
	defer func() {
		if !keepSession {
			s.close(ctx)
		} else {
			s.http.CloseIdleConnections()
		}
	}()
	if err = s.login(ctx, email, password, code); err != nil {
		return zero, err
	}
	token, err := s.authorize(ctx, scopes, tenant, workspace, approve)
	if err == nil {
		if token.Identity {
			keepSession = true
		} else if identity, e := s.identityToken(); e == nil {
			token.Session, token.CSRF = identity.Session, identity.CSRF
			keepSession = true
		}
	}
	return token, err
}

func (s *localSession) authorize(ctx context.Context, scopes, tenant, workspace string, approve func(string, string, string, string) bool) (Token, error) {
	var zero Token
	if !ValidScopes(scopes) {
		return zero, errors.New("invalid scopes")
	}
	state, err := random()
	if err != nil {
		return zero, err
	}
	verifier, err := random()
	if err != nil {
		return zero, err
	}
	const id = "Zyw6AcpXSFAICnNLOGOwp_WhBA_hatNdl2j5CZVozSA"
	// The authorization code is exchanged directly in memory; no listener is needed.
	const redirect = "http://127.0.0.1:49152/callback"
	q := url.Values{"client_id": {id}, "redirect_uri": {redirect}, "response_type": {"code"}, "state": {state}, "code_challenge": {challengeFor(verifier)}, "code_challenge_method": {"S256"}, "resource": {s.base + "/v1"}, "scope": {scopes}}
	status, h, err := s.call(ctx, "GET", "/auth/oauth/authorize?"+q.Encode(), nil, nil)
	if err != nil {
		return zero, fmt.Errorf("authorization request failed: %w", err)
	}
	if status != 303 {
		return zero, fmt.Errorf("authorization request failed (HTTP %d)", status)
	}
	loc, err := url.Parse(h.Get("Location"))
	if err != nil || loc.IsAbs() || loc.Path != "/oauth/consent" {
		return zero, errors.New("invalid authorization response")
	}
	request := loc.Query().Get("request")
	var info struct {
		Workspaces []struct {
			Tenant     string `json:"tenant_id"`
			TenantName string `json:"tenant_name"`
			ID         string `json:"id"`
			Name       string `json:"name"`
		} `json:"workspaces"`
	}
	if _, _, err = s.call(ctx, "GET", "/v1/mcp/consent/"+url.PathEscape(request), nil, &info); err != nil {
		return zero, err
	}
	matches := 0
	var selectedTenant, selectedWorkspace, selectedName string
	for _, w := range info.Workspaces {
		if (tenant == "" || tenant == w.Tenant || strings.EqualFold(strings.TrimSpace(tenant), w.TenantName)) &&
			(workspace == "" || workspace == w.ID || strings.EqualFold(strings.TrimSpace(workspace), w.Name)) {
			selectedTenant, selectedWorkspace, selectedName = w.Tenant, w.ID, w.TenantName+" / "+w.Name
			matches++
		}
	}
	if matches != 1 {
		if tenant == "" && workspace == "" {
			t, err := s.identityToken()
			if err != nil {
				return zero, err
			}
			return t, nil
		}
		return zero, errors.New("select an authorized workspace by name with --tenant and --workspace")
	}
	tenant, workspace = selectedTenant, selectedWorkspace
	if approve == nil || !approve(scopes, selectedName, tenant, workspace) {
		return zero, errors.New("authorization cancelled")
	}
	var consent struct {
		Redirect string `json:"redirect_uri"`
	}
	if _, _, err = s.call(ctx, "POST", "/v1/mcp/consent/"+url.PathEscape(request), map[string]any{"approve": true, "tenant_id": tenant, "workspace_id": workspace}, &consent); err != nil {
		return zero, err
	}
	dest, err := url.Parse(consent.Redirect)
	if err != nil || dest.Scheme != "http" || dest.Host != "127.0.0.1:49152" || dest.Path != "/callback" || dest.Query().Get("state") != state || dest.Query().Get("iss") != s.base || dest.Query().Get("code") == "" {
		return zero, errors.New("invalid OAuth callback")
	}
	return exchange(ctx, s.base, id, url.Values{"grant_type": {"authorization_code"}, "code": {dest.Query().Get("code")}, "redirect_uri": {redirect}, "code_verifier": {verifier}})
}

func challengeFor(v string) string { return challenge(v) }

func (s *localSession) login(ctx context.Context, email, password, code string) error {
	status, _, err := s.call(ctx, "POST", "/auth/local", map[string]string{"email": email, "password": password}, nil)
	if err != nil {
		return err
	}
	u, _ := url.Parse(s.base)
	challenge := false
	for _, c := range s.jar.Cookies(u) {
		if strings.Contains(c.Name, "mfa") {
			challenge = true
		}
	}
	if challenge || status == 202 {
		if code == "" {
			return errors.New("MFA code required")
		}
		if _, _, err = s.call(ctx, "POST", "/auth/mfa/verify", map[string]string{"code": code}, nil); err != nil {
			return err
		}
	}
	return nil
}

// CreateWorkspace authenticates the local tenant administrator without a
// browser. The server enforces tenant membership and CSRF.
func CreateWorkspace(ctx context.Context, base, email, password, code, tenant, name string) (string, error) {
	if strings.TrimSpace(tenant) == "" || strings.TrimSpace(name) == "" {
		return "", errors.New("invalid tenant or workspace name")
	}
	s, err := newLocalSession(base)
	if err != nil {
		return "", err
	}
	defer s.close(ctx)
	if err = s.login(ctx, email, password, code); err != nil {
		return "", err
	}
	var tenants []Tenant
	if _, _, err = s.call(ctx, "GET", "/v1/tenants", nil, &tenants); err != nil {
		return "", err
	}
	var tenantID string
	for _, item := range tenants {
		if strings.EqualFold(strings.TrimSpace(tenant), item.Name) || tenant == item.ID {
			tenantID = item.ID
			break
		}
	}
	if tenantID == "" || !regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`).MatchString(tenantID) {
		return "", errors.New("tenant not found")
	}
	var result struct {
		ID string `json:"id"`
	}
	_, _, err = s.call(ctx, "POST", "/v1/tenants/"+tenantID+"/workspaces", map[string]string{"name": name}, &result)
	if err != nil {
		return "", err
	}
	if result.ID == "" {
		return "", errors.New("invalid workspace response")
	}
	return result.ID, nil
}

func (s *localSession) identityToken() (Token, error) {
	u, _ := url.Parse(s.base)
	t := Token{Identity: true, Origin: s.base, Expires: time.Now().Add(8 * time.Hour)}
	for _, c := range s.jar.Cookies(u) {
		switch c.Name {
		case "__Host-flenoq-session":
			t.Session = c.Value
		case "__Host-flenoq-csrf":
			t.CSRF = c.Value
		}
	}
	if t.Session == "" || t.CSRF == "" {
		return Token{}, errors.New("local identity session unavailable")
	}
	return t, nil
}

func restoreIdentity(t Token) (*localSession, error) {
	if !t.Identity || t.Session == "" || t.CSRF == "" || time.Now().After(t.Expires) {
		return nil, errors.New("identity session expired; run login")
	}
	s, err := newLocalSession(t.Origin)
	if err != nil {
		return nil, err
	}
	u, _ := url.Parse(s.base)
	s.jar.SetCookies(u, []*http.Cookie{
		{Name: "__Host-flenoq-session", Value: t.Session, Path: "/", Secure: true},
		{Name: "__Host-flenoq-csrf", Value: t.CSRF, Path: "/", Secure: true},
	})
	return s, nil
}

func RevokeIdentity(ctx context.Context, t Token) error {
	s, err := restoreIdentity(t)
	if err != nil {
		return err
	}
	defer s.http.CloseIdleConnections()
	_, _, err = s.call(ctx, "POST", "/auth/logout", nil, nil)
	return err
}

type Tenant struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

func IdentityTenants(ctx context.Context, t Token) ([]Tenant, error) {
	s, err := restoreIdentity(t)
	if err != nil {
		return nil, err
	}
	defer s.http.CloseIdleConnections()
	var tenants []Tenant
	_, _, err = s.call(ctx, "GET", "/v1/tenants", nil, &tenants)
	return tenants, err
}

func IdentityCreateWorkspace(ctx context.Context, t Token, tenant, name string) (string, error) {
	if !regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`).MatchString(tenant) || strings.TrimSpace(name) == "" {
		return "", errors.New("invalid tenant or workspace name")
	}
	s, err := restoreIdentity(t)
	if err != nil {
		return "", err
	}
	defer s.http.CloseIdleConnections()
	var result struct {
		ID string `json:"id"`
	}
	_, _, err = s.call(ctx, "POST", "/v1/tenants/"+tenant+"/workspaces", map[string]string{"name": name}, &result)
	if err != nil {
		return "", err
	}
	if result.ID == "" {
		return "", errors.New("invalid workspace response")
	}
	return result.ID, nil
}

// AuthorizeIdentity obtains workspace-scoped OAuth tokens without asking for
// the local password again. The existing identity session remains active.
func AuthorizeIdentity(ctx context.Context, t Token, scopes, tenant, workspace string, approve func(string, string, string, string) bool) (Token, error) {
	s, err := restoreIdentity(t)
	if err != nil {
		return Token{}, err
	}
	defer s.http.CloseIdleConnections()
	result, err := s.authorize(ctx, scopes, tenant, workspace, approve)
	if err == nil && result.Identity {
		return t, nil
	}
	return result, err
}

type Workspace struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	State  string `json:"state"`
	Tenant string `json:"tenant_id"`
}

func IdentityWorkspaces(ctx context.Context, t Token) ([]Workspace, error) {
	s, err := restoreIdentity(t)
	if err != nil {
		return nil, err
	}
	defer s.http.CloseIdleConnections()
	var tenants []Tenant
	if _, _, err = s.call(ctx, "GET", "/v1/tenants", nil, &tenants); err != nil {
		return nil, err
	}
	result := []Workspace{}
	for _, tenant := range tenants {
		if !regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`).MatchString(tenant.ID) {
			return nil, errors.New("invalid tenant response")
		}
		var items []Workspace
		if _, _, err = s.call(ctx, "GET", "/v1/tenants/"+tenant.ID+"/workspaces", nil, &items); err != nil {
			return nil, err
		}
		for _, item := range items {
			item.Tenant = tenant.ID
			result = append(result, item)
		}
	}
	return result, nil
}
