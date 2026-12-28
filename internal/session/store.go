package session

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/Flenoq/flenoq-cli/internal/client"
	"github.com/gofrs/flock"
	"github.com/zalando/go-keyring"
)

var validName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$`)

type Profile struct {
	URL              string            `json:"url"`
	Identity         bool              `json:"identity_session,omitempty"`
	DefaultTenant    string            `json:"default_tenant,omitempty"`
	DefaultWorkspace string            `json:"default_workspace,omitempty"`
	Scopes           string            `json:"scopes,omitempty"`
	Current          string            `json:"current_workspace,omitempty"`
	Workspaces       map[string]string `json:"workspaces"` // workspace -> tenant
}
type Config struct {
	Current  string              `json:"current_profile"`
	Profiles map[string]*Profile `json:"profiles"`
}
type Token struct {
	Identity  bool      `json:"identity_session,omitempty"`
	Session   string    `json:"session_cookie,omitempty"`
	CSRF      string    `json:"csrf_cookie,omitempty"`
	Origin    string    `json:"origin"`
	ClientID  string    `json:"client_id"`
	Access    string    `json:"access_token"`
	Refresh   string    `json:"refresh_token"`
	Expires   time.Time `json:"expires_at"`
	Tenant    string    `json:"tenant_id"`
	Workspace string    `json:"workspace_id"`
}

func GetIdentity(profile string) (Token, error) {
	var t Token
	b, err := keyring.Get("flenoq-cli", key(profile, "identity"))
	if err != nil || json.Unmarshal([]byte(b), &t) != nil || !t.Identity || t.Session == "" || t.CSRF == "" {
		return Token{}, errors.New("identity session unavailable; run flenoq login --headless")
	}
	return t, nil
}

type Store struct{ Dir string }

func New() (*Store, error) {
	dir, e := os.UserConfigDir()
	if e != nil {
		return nil, e
	}
	dir = filepath.Join(dir, "flenoq")
	if e = os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	return &Store{Dir: dir}, nil
}
func ValidName(s string) bool { return validName.MatchString(s) }
func (s *Store) Lock(ctx context.Context) (func(), error) {
	l := flock.New(filepath.Join(s.Dir, "config.lock"))
	ok, e := l.TryLockContext(ctx, 50*time.Millisecond)
	if e != nil || !ok {
		return nil, errors.New("cannot lock profile store")
	}
	return func() { _ = l.Unlock() }, nil
}
func (s *Store) Load() (Config, error) {
	c := Config{Profiles: map[string]*Profile{}}
	b, e := os.ReadFile(filepath.Join(s.Dir, "config.json"))
	if errors.Is(e, os.ErrNotExist) {
		return c, nil
	}
	if e != nil || json.Unmarshal(b, &c) != nil || c.Profiles == nil {
		return c, errors.New("invalid profile configuration")
	}
	for name, p := range c.Profiles {
		if !ValidName(name) || p == nil || p.Workspaces == nil {
			return c, errors.New("invalid profile configuration")
		}
		if _, e = client.New(client.Config{URL: p.URL}); e != nil {
			return c, errors.New("invalid profile URL")
		}
	}
	return c, nil
}
func (s *Store) Save(c Config) error {
	b, e := json.MarshalIndent(c, "", "  ")
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(s.Dir, "config-*")
	if e != nil {
		return e
	}
	name := f.Name()
	defer os.Remove(name)
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(name, filepath.Join(s.Dir, "config.json"))
}
func key(profile, workspace string) string { return profile + ":" + workspace }
func Get(profile, workspace string) (Token, error) {
	var t Token
	b, e := keyring.Get("flenoq-cli", key(profile, workspace))
	if e != nil {
		return t, errors.New("credentials unavailable in system keyring; run flenoq login")
	}
	if json.Unmarshal([]byte(b), &t) != nil || t.Access == "" || t.Refresh == "" {
		return t, errors.New("invalid stored credentials")
	}
	return t, nil
}
func Put(profile, workspace string, t Token) error {
	b, e := json.Marshal(t)
	if e != nil {
		return e
	}
	if keyring.Set("flenoq-cli", key(profile, workspace), string(b)) != nil {
		return errors.New("cannot save credentials in system keyring")
	}
	return nil
}
func Delete(profile, workspace string) error {
	e := keyring.Delete("flenoq-cli", key(profile, workspace))
	if e != nil && !errors.Is(e, keyring.ErrNotFound) {
		return errors.New("cannot remove keyring credentials")
	}
	return nil
}
