package app

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/Flenoq/flenoq-cli/internal/buildinfo"
	"github.com/Flenoq/flenoq-cli/internal/cli"
	"github.com/Flenoq/flenoq-cli/internal/client"
	"github.com/Flenoq/flenoq-cli/internal/render"
	"github.com/Flenoq/flenoq-cli/internal/session"
)

func output(out io.Writer, v any) int {
	if json.NewEncoder(out).Encode(v) != nil {
		return 1
	}
	return 0
}
func fail(w io.Writer, e error) int { fmt.Fprintln(w, e); return 1 }
func usage(w io.Writer) int {
	fmt.Fprintln(w, "flenoq [-t TENANT] [-w WORKSPACE] [-o table|json] <command>\nCommands: setup, login, logout, profile, use-context TENANT [WORKSPACE], context view, tenant list, workspace <create|list>, status, config, templates, messages, delivery, events, segments")
	return 2
}
func lock(s *session.Store) (func(), error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.Lock(ctx)
}
func Run(args []string, in io.Reader, out, errOut io.Writer) int {
	selectors, remaining, err := parseSelectors(args, errOut)
	if err != nil {
		return 2
	}
	args = remaining
	if len(args) == 0 {
		return usage(errOut)
	}
	if (selectors.tenant != "" || selectors.workspace != "") &&
		(args[0] == "login" || args[0] == "logout" || args[0] == "setup" || args[0] == "profile" || args[0] == "use-context") {
		return fail(errOut, errors.New("global context selectors are not valid for this command"))
	}
	if len(args) >= 2 && ((args[0] == "workspace" && (args[1] == "list" || args[1] == "create") && selectors.workspace != "") ||
		(args[0] == "context" && args[1] == "view" && (selectors.tenant != "" || selectors.workspace != ""))) {
		return fail(errOut, errors.New("context selectors are not valid for this command"))
	}
	if (args[0] == "--help" || args[0] == "-h" || args[0] == "help") && len(args) == 1 {
		usage(out)
		return 0
	}
	if len(args) == 1 && (args[0] == "version" || args[0] == "--version") {
		return render.Value(out, map[string]string{"version": buildinfo.Version}, selectors.format)
	}
	if len(args) >= 2 && args[0] == "workspace" && args[1] == "create" && hasURLFlag(args[2:]) {
		return workspaceCreateCommand(args[2:], in, out, errOut, selectors.format)
	}
	if args[0] == "setup" {
		return setupCommand(args[1:], in, out, errOut, selectors.format)
	}
	if strings.HasPrefix(args[0], "--api-url") {
		return cli.RunWithConfigFormat(args, in, out, errOut, client.Env(), false, selectors.format)
	}
	// Environment credentials remain supported for non-interactive automation.
	if os.Getenv("FLENOQ_API_URL") != "" || os.Getenv("FLENOQ_API_KEY") != "" {
		if args[0] != "login" && args[0] != "logout" && args[0] != "profile" && args[0] != "workspace" {
			if selectors.tenant != "" || selectors.workspace != "" {
				return fail(errOut, errors.New("named contexts require an interactive profile; environment credentials are workspace-scoped"))
			}
			return cli.RunWithConfigFormat(args, in, out, errOut, client.Env(), false, selectors.format)
		}
	}
	store, e := session.New()
	if e != nil {
		return fail(errOut, e)
	}
	if args[0] == "login" {
		f := flag.NewFlagSet("login", flag.ContinueOnError)
		f.SetOutput(errOut)
		url := f.String("url", "", "Flenoq origin")
		profile := f.String("profile", "default", "profile name")
		scopes := f.String("scopes", session.DefaultScopes, "space-separated permissions")
		headless := f.Bool("headless", false, "use local credentials without a browser")
		tenant := f.String("tenant", "", "tenant UUID for headless authorization")
		workspace := f.String("workspace", "", "workspace UUID for headless authorization")
		approve := f.Bool("approve", false, "explicitly approve requested scopes in headless mode")
		if f.Parse(args[1:]) != nil || f.NArg() != 0 || !session.ValidName(*profile) || !session.ValidScopes(*scopes) {
			return usage(errOut)
		}
		unlock, e := lock(store)
		if e != nil {
			return fail(errOut, e)
		}
		cfg, e := store.Load()
		if e == nil {
			if p := cfg.Profiles[*profile]; p != nil {
				if *url == "" {
					*url = p.URL
				}
				if strings.TrimRight(*url, "/") != p.URL {
					e = errors.New("profile URL cannot be changed; create another profile")
				}
			}
		}
		unlock()
		if e != nil {
			return fail(errOut, e)
		}
		if *url == "" {
			return fail(errOut, errors.New("--url required for a new profile"))
		}
		*url = strings.TrimRight(*url, "/")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		var token session.Token
		if *headless {
			if p := cfg.Profiles[*profile]; p != nil && p.Identity && p.URL == *url {
				var identity session.Token
				identity, e = session.GetIdentity(*profile)
				if e == nil && identity.Origin == *url && time.Now().Before(identity.Expires) {
					token, e = session.AuthorizeIdentity(ctx, identity, *scopes, *tenant, *workspace, scopeApproval(*approve, in, errOut))
				} else {
					token, e = localLogin(ctx, *url, *scopes, *tenant, *workspace, *approve, in, errOut)
				}
			} else {
				token, e = localLogin(ctx, *url, *scopes, *tenant, *workspace, *approve, in, errOut)
			}
		} else {
			if *tenant != "" || *workspace != "" || *approve {
				return fail(errOut, errors.New("--tenant, --workspace and --approve require --headless"))
			}
			token, e = session.Login(ctx, *url, *scopes, errOut, session.OpenBrowser)
		}
		if e != nil {
			return fail(errOut, e)
		}
		unlock, e = lock(store)
		if e != nil {
			_ = session.Revoke(ctx, *url, token)
			return fail(errOut, e)
		}
		defer unlock()
		cfg, e = store.Load()
		if e != nil {
			_ = session.Revoke(ctx, *url, token)
			return fail(errOut, e)
		}
		p := cfg.Profiles[*profile]
		if p == nil {
			p = &session.Profile{URL: *url, Workspaces: map[string]string{}}
			cfg.Profiles[*profile] = p
		}
		if p.URL != *url {
			_ = session.Revoke(ctx, *url, token)
			return fail(errOut, errors.New("profile changed during login"))
		}
		if token.Identity {
			old, oldErr := session.GetIdentity(*profile)
			if e = session.Put(*profile, "identity", token); e != nil {
				_ = session.RevokeIdentity(ctx, token)
				return fail(errOut, e)
			}
			p.Identity = true
			p.Scopes = *scopes
			p.Current = ""
			cfg.Current = *profile
			if e = store.Save(cfg); e != nil {
				if oldErr == nil {
					_ = session.Put(*profile, "identity", old)
				} else {
					_ = session.Delete(*profile, "identity")
				}
				_ = session.RevokeIdentity(ctx, token)
				return fail(errOut, e)
			}
			if oldErr == nil && old.Session != token.Session {
				_ = session.RevokeIdentity(ctx, old)
			}
			return render.Value(out, map[string]string{"profile": *profile, "status": "authenticated", "workspace": ""}, selectors.format)
		}
		wasIdentity := p.Identity
		oldIdentity, oldIdentityErr := session.GetIdentity(*profile)
		newIdentity := token.Session != "" && token.CSRF != ""
		if newIdentity {
			identity := session.Token{Identity: true, Origin: *url, Session: token.Session, CSRF: token.CSRF, Expires: time.Now().Add(8 * time.Hour)}
			if e = session.Put(*profile, "identity", identity); e != nil {
				_ = session.RevokeIdentity(ctx, identity)
				_ = session.Revoke(ctx, *url, token)
				return fail(errOut, e)
			}
			token.Session, token.CSRF = "", ""
		}
		p.Identity = wasIdentity || newIdentity
		p.Scopes = *scopes
		old, oldErr := session.Get(*profile, token.Workspace)
		if e = session.Put(*profile, token.Workspace, token); e != nil {
			_ = session.Revoke(ctx, *url, token)
			return fail(errOut, e)
		}
		p.Workspaces[token.Workspace] = token.Tenant
		p.Current = token.Workspace
		p.DefaultTenant, p.DefaultWorkspace = token.Tenant, token.Workspace
		cfg.Current = *profile
		if e = store.Save(cfg); e != nil {
			if newIdentity {
				if oldIdentityErr == nil {
					_ = session.Put(*profile, "identity", oldIdentity)
				} else {
					_ = session.Delete(*profile, "identity")
				}
			}
			if oldErr == nil {
				_ = session.Put(*profile, token.Workspace, old)
			} else {
				_ = session.Delete(*profile, token.Workspace)
			}
			_ = session.Revoke(ctx, *url, token)
			return fail(errOut, e)
		}
		if oldErr == nil && old.Origin == *url {
			_ = session.Revoke(ctx, *url, old)
		}
		if newIdentity && oldIdentityErr == nil && oldIdentity.Origin == *url {
			_ = session.RevokeIdentity(ctx, oldIdentity)
		}
		return render.Value(out, map[string]string{"profile": *profile, "status": "authenticated"}, selectors.format)
	}
	unlock, e := lock(store)
	if e != nil {
		return fail(errOut, e)
	}
	cfg, e := store.Load()
	if e != nil {
		unlock()
		return fail(errOut, e)
	}
	if args[0] == "profile" {
		defer unlock()
		if len(args) == 2 && args[1] == "list" {
			if selectors.format == "json" {
				return output(out, cfg)
			}
			rows := []map[string]string{}
			for name, p := range cfg.Profiles {
				current := ""
				if name == cfg.Current {
					current = "*"
				}
				rows = append(rows, map[string]string{"current": current, "profile": name, "url": p.URL})
			}
			sort.Slice(rows, func(i, j int) bool { return rows[i]["profile"] < rows[j]["profile"] })
			return render.Value(out, rows, "table")
		}
		if len(args) == 3 && args[1] == "use" {
			if cfg.Profiles[args[2]] == nil {
				return fail(errOut, errors.New("unknown profile"))
			}
			cfg.Current = args[2]
		} else if len(args) == 3 && args[1] == "remove" {
			p := cfg.Profiles[args[2]]
			if p == nil || len(p.Workspaces) > 0 {
				return fail(errOut, errors.New("unknown profile or active credentials; logout first"))
			}
			delete(cfg.Profiles, args[2])
			if cfg.Current == args[2] {
				cfg.Current = ""
			}
		} else if len(args) == 5 && args[1] == "add" && args[3] == "--url" {
			name, url := args[2], strings.TrimRight(args[4], "/")
			if !session.ValidName(name) || cfg.Profiles[name] != nil {
				return fail(errOut, errors.New("invalid or existing profile"))
			}
			if _, e = client.New(client.Config{URL: url}); e != nil {
				return fail(errOut, e)
			}
			cfg.Profiles[name] = &session.Profile{URL: url, Workspaces: map[string]string{}}
			if cfg.Current == "" {
				cfg.Current = name
			}
		} else {
			return usage(errOut)
		}
		if e = store.Save(cfg); e != nil {
			return fail(errOut, e)
		}
		return render.Value(out, map[string]bool{"ok": true}, selectors.format)
	}
	p := cfg.Profiles[cfg.Current]
	if p == nil {
		unlock()
		return fail(errOut, errors.New("no active profile; run flenoq login --url https://your-instance"))
	}
	if args[0] == "use-context" {
		defer unlock()
		if (len(args) != 2 && len(args) != 3) || strings.TrimSpace(args[1]) == "" ||
			(len(args) == 3 && strings.TrimSpace(args[2]) == "") {
			return fail(errOut, errors.New("usage: flenoq use-context TENANT [WORKSPACE]"))
		}
		c, err := loadCatalog(cfg.Current, p.URL)
		if err != nil {
			return fail(errOut, err)
		}
		workspace := ""
		if len(args) == 3 {
			workspace = args[2]
		}
		if err = selectContext(c, p, args[1], workspace); err != nil {
			return fail(errOut, err)
		}
		if err = store.Save(cfg); err != nil {
			return fail(errOut, err)
		}
		tenantName, workspaceName := contextNames(c, p.DefaultTenant, p.DefaultWorkspace, p.Current, p.Workspaces)
		return renderContext(out, selectors.format, cfg.Current, tenantName, workspaceName)
	}
	if args[0] == "context" || (args[0] == "workspace" && len(args) >= 2 && args[1] == "use") {
		defer unlock()
		if len(args) < 2 {
			return usage(errOut)
		}
		c, err := loadCatalog(cfg.Current, p.URL)
		if err != nil {
			return fail(errOut, err)
		}
		if args[0] == "context" && args[1] == "view" {
			format, ok := contextListFormat(args[2:], selectors.format, errOut)
			if !ok {
				return 2
			}
			tenant, workspace := contextNames(c, p.DefaultTenant, p.DefaultWorkspace, p.Current, p.Workspaces)
			return renderContext(out, format, cfg.Current, tenant, workspace)
		}
		if args[1] != "use" {
			return usage(errOut)
		}
		if args[0] == "workspace" {
			if len(args) != 3 || selectors.workspace != "" {
				return usage(errOut)
			}
			selectors.workspace = args[2]
		} else if len(args) != 2 {
			return usage(errOut)
		}
		if selectors.workspace == "" {
			return fail(errOut, errors.New("workspace name required; use -t TENANT -w WORKSPACE context use"))
		}
		w, err := c.resolve(selectors.tenant, selectors.workspace)
		if err != nil {
			return fail(errOut, err)
		}
		p.DefaultTenant, p.DefaultWorkspace, p.Current = w.Tenant, w.ID, w.ID
		if err = store.Save(cfg); err != nil {
			return fail(errOut, err)
		}
		return renderContext(out, selectors.format, cfg.Current, c.tenantName(w.Tenant), w.Name)
	}
	if args[0] == "workspace" && len(args) >= 2 && args[1] == "create" && p.Identity {
		defer unlock()
		defaultTenant := p.DefaultTenant
		if defaultTenant == "" {
			defaultTenant = p.Workspaces[p.Current]
		}
		return identityWorkspaceCreate(args[2:], cfg.Current, p.URL, selectors.tenant, defaultTenant, out, errOut, selectors.format)
	}
	if args[0] == "tenant" && len(args) >= 2 && args[1] == "list" {
		defer unlock()
		format, ok := contextListFormat(args[2:], selectors.format, errOut)
		if !ok {
			return 2
		}
		c, err := loadCatalog(cfg.Current, p.URL)
		if err != nil {
			return fail(errOut, err)
		}
		current := p.DefaultTenant
		if current == "" {
			current = p.Workspaces[p.Current]
		}
		return tenantList(out, c, format, current)
	}
	if args[0] == "logout" && p.Identity && (p.Current == "" || p.Workspaces[p.Current] == "") {
		defer unlock()
		if len(args) != 1 {
			return usage(errOut)
		}
		t, err := session.GetIdentity(cfg.Current)
		if err != nil || t.Origin != p.URL {
			return fail(errOut, errors.New("identity session unavailable"))
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err = session.RevokeIdentity(ctx, t); err != nil {
			return fail(errOut, err)
		}
		if err = session.Delete(cfg.Current, "identity"); err != nil {
			return fail(errOut, err)
		}
		p.Identity = false
		p.Current, p.DefaultTenant, p.DefaultWorkspace = "", "", ""
		if err = store.Save(cfg); err != nil {
			return fail(errOut, err)
		}
		return render.Value(out, map[string]bool{"ok": true}, selectors.format)
	}
	if args[0] == "workspace" {
		defer unlock()
		if len(args) >= 2 && args[1] == "list" {
			format, ok := contextListFormat(args[2:], selectors.format, errOut)
			if !ok {
				return 2
			}
			c, err := loadCatalog(cfg.Current, p.URL)
			if err != nil {
				return fail(errOut, err)
			}
			if selectors.tenant != "" {
				if _, err = c.tenantID(selectors.tenant); err != nil {
					return fail(errOut, err)
				}
			}
			current := p.DefaultWorkspace
			if current == "" {
				current = p.Current
			}
			return workspaceList(out, c, format, current, selectors.tenant)
		}
		return usage(errOut)
	}
	workspaceID := p.DefaultWorkspace
	if workspaceID == "" {
		workspaceID = p.Current
	}
	if selectors.tenant != "" || selectors.workspace != "" {
		c, err := loadCatalog(cfg.Current, p.URL)
		if err != nil {
			unlock()
			return fail(errOut, err)
		}
		tenantName := selectors.tenant
		if tenantName == "" {
			tenantID := p.DefaultTenant
			if tenantID == "" {
				tenantID = p.Workspaces[p.Current]
			}
			tenantName = c.tenantName(tenantID)
		}
		wsName := selectors.workspace
		if wsName == "" {
			for _, w := range c.workspaces {
				if w.ID == workspaceID && (tenantName == "" || strings.EqualFold(c.tenantName(w.Tenant), tenantName)) {
					wsName = w.Name
					break
				}
			}
			if wsName == "" {
				unlock()
				return fail(errOut, errors.New("specify -w WORKSPACE for the selected tenant"))
			}
		}
		w, err := c.resolve(tenantName, wsName)
		if err != nil {
			unlock()
			return fail(errOut, err)
		}
		workspaceID = w.ID
	}
	if workspaceID != "" && args[0] != "logout" && p.Workspaces[workspaceID] == "" {
		c, err := loadCatalog(cfg.Current, p.URL)
		if err != nil {
			unlock()
			return fail(errOut, err)
		}
		var selected session.Workspace
		for _, w := range c.workspaces {
			if w.ID == workspaceID && w.State == "active" {
				selected = w
				break
			}
		}
		if selected.ID == "" {
			unlock()
			return fail(errOut, errors.New("active workspace not found"))
		}
		identity, err := session.GetIdentity(cfg.Current)
		if err != nil || identity.Origin != p.URL {
			unlock()
			return fail(errOut, errors.New("identity session unavailable; run login --headless"))
		}
		scopes := p.Scopes
		if scopes == "" {
			scopes = session.DefaultScopes
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		t, err := session.AuthorizeIdentity(ctx, identity, scopes, selected.Tenant, selected.ID, scopeApproval(false, in, errOut))
		cancel()
		if err != nil {
			unlock()
			return fail(errOut, err)
		}
		if t.Workspace != selected.ID || t.Tenant != selected.Tenant {
			unlock()
			return fail(errOut, errors.New("authorization context mismatch"))
		}
		if err = session.Put(cfg.Current, selected.ID, t); err != nil {
			unlock()
			return fail(errOut, err)
		}
		p.Workspaces[selected.ID] = selected.Tenant
		if err = store.Save(cfg); err != nil {
			unlock()
			return fail(errOut, err)
		}
	}

	if args[0] == "logout" {
		workspaceID = p.Current
	}
	if workspaceID == "" {
		unlock()
		return fail(errOut, errors.New("no authorized workspace; run flenoq login"))
	}
	token, e := session.Get(cfg.Current, workspaceID)
	if e != nil || token.Origin != p.URL || token.Workspace != workspaceID || token.Tenant != p.Workspaces[workspaceID] {
		unlock()
		return fail(errOut, errors.New("stored credentials do not match profile; run login"))
	}
	if args[0] == "logout" {
		defer unlock()
		if len(args) != 1 {
			return usage(errOut)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if e = session.Revoke(ctx, p.URL, token); e != nil {
			return fail(errOut, e)
		}
		if p.Identity {
			if identity, err := session.GetIdentity(cfg.Current); err == nil && identity.Origin == p.URL {
				if err = session.RevokeIdentity(ctx, identity); err != nil {
					fmt.Fprintln(errOut, "Identity session could not be revoked; it will expire on the server.")
				}
			}
			if e = session.Delete(cfg.Current, "identity"); e != nil {
				return fail(errOut, e)
			}
			p.Identity = false
		}
		if e = session.Delete(cfg.Current, p.Current); e != nil {
			return fail(errOut, e)
		}
		delete(p.Workspaces, p.Current)
		if p.DefaultWorkspace == p.Current {
			p.DefaultWorkspace, p.DefaultTenant = "", ""
		}
		p.Current = ""
		for id := range p.Workspaces {
			p.Current = id
			break
		}
		if e = store.Save(cfg); e != nil {
			return fail(errOut, e)
		}
		return render.Value(out, map[string]bool{"ok": true}, selectors.format)
	}
	if time.Until(token.Expires) < 30*time.Second {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		fresh, err := session.Refresh(ctx, p.URL, token)
		cancel()
		if err != nil || fresh.Tenant != token.Tenant || fresh.Workspace != token.Workspace {
			unlock()
			return fail(errOut, errors.New("token refresh failed; run login"))
		}
		if e = session.Put(cfg.Current, workspaceID, fresh); e != nil {
			unlock()
			return fail(errOut, e)
		}
		token = fresh
	}
	target := client.Config{URL: p.URL, Tenant: token.Tenant, Workspace: token.Workspace, Token: token.Access, CAFile: os.Getenv("FLENOQ_CA_FILE")}
	unlock()
	return cli.RunWithConfigFormat(args, in, out, errOut, target, true, selectors.format)
}
