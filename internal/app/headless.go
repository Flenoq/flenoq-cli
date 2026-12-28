package app

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/Flenoq/flenoq-cli/internal/render"
	"github.com/Flenoq/flenoq-cli/internal/session"
	"golang.org/x/term"
)

type prompts struct {
	in    io.Reader
	lines *bufio.Reader
	out   io.Writer
}

func newPrompts(in io.Reader, out io.Writer) *prompts { return &prompts{in, bufio.NewReader(in), out} }
func (p *prompts) secret(label string) (string, error) {
	fmt.Fprint(p.out, label+": ")
	if f, ok := p.in.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		b, e := term.ReadPassword(int(f.Fd()))
		fmt.Fprintln(p.out)
		return string(b), e
	}
	return p.line()
}
func (p *prompts) line() (string, error) {
	s, e := p.lines.ReadString('\n')
	if e != nil && !(e == io.EOF && s != "") {
		return "", e
	}
	return strings.TrimRight(s, "\r\n"), nil
}
func setupCommand(args []string, in io.Reader, out, errOut io.Writer, format string) int {
	f := flag.NewFlagSet("setup", flag.ContinueOnError)
	f.SetOutput(errOut)
	base := f.String("url", "", "Flenoq HTTPS origin")
	email := f.String("email", "", "owner email")
	tenant := f.String("tenant", "", "initial tenant name")
	workspace := f.String("workspace", "", "optional initial workspace name")
	if f.Parse(args) != nil || f.NArg() != 0 || *base == "" || *email == "" || *tenant == "" {
		return 2
	}
	p := newPrompts(in, errOut)
	token, e := p.secret("Bootstrap token")
	if e != nil {
		return fail(errOut, e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	_, e = session.Bootstrap(ctx, *base, token, *email, *tenant, *workspace, func() (string, error) {
		return p.secret("Owner password")
	})
	if e != nil {
		return fail(errOut, e)
	}
	return render.Value(out, map[string]string{"tenant": *tenant, "status": "initialized"}, format)
}

func localLogin(ctx context.Context, base, scopes, tenant, workspace string, approve bool, in io.Reader, errOut io.Writer) (session.Token, error) {
	p := newPrompts(in, errOut)
	fmt.Fprint(errOut, "Email: ")
	email, e := p.line()
	if e != nil {
		return session.Token{}, e
	}
	password, e := p.secret("Password")
	if e != nil {
		return session.Token{}, e
	}
	fmt.Fprint(errOut, "MFA code (empty if not enabled): ")
	code, e := p.line()
	if e != nil {
		return session.Token{}, e
	}
	return session.LocalLogin(ctx, base, email, password, code, scopes, tenant, workspace, func(scopes, name, tenant, workspace string) bool {
		fmt.Fprintf(errOut, "Workspace: %s\n", name)
		fmt.Fprintf(errOut, "Authorize scopes: %s\n", scopes)
		if approve {
			return true
		}
		fmt.Fprint(errOut, "Approve [y/N]: ")
		s, e := p.line()
		return e == nil && strings.EqualFold(s, "y")
	})
}

func scopeApproval(approve bool, in io.Reader, out io.Writer) func(string, string, string, string) bool {
	p := newPrompts(in, out)
	return func(scopes, name, tenant, workspace string) bool {
		fmt.Fprintf(out, "Workspace: %s\nAuthorize scopes: %s\n", name, scopes)
		if approve {
			return true
		}
		fmt.Fprint(out, "Approve [y/N]: ")
		s, err := p.line()
		return err == nil && strings.EqualFold(s, "y")
	}
}

func workspaceCreateCommand(args []string, in io.Reader, out, errOut io.Writer, format string) int {
	f := flag.NewFlagSet("workspace create", flag.ContinueOnError)
	f.SetOutput(errOut)
	base := f.String("url", "", "Flenoq HTTPS origin")
	tenant := f.String("tenant", "", "tenant name")
	email := f.String("email", "", "local administrator email")
	name := f.String("name", "", "workspace name")
	if f.Parse(args) != nil || f.NArg() != 0 || *base == "" || *tenant == "" || *email == "" || *name == "" {
		return 2
	}
	p := newPrompts(in, errOut)
	password, e := p.secret("Password")
	if e != nil {
		return fail(errOut, e)
	}
	fmt.Fprint(errOut, "MFA code (empty if not enabled): ")
	code, e := p.line()
	if e != nil {
		return fail(errOut, e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	_, e = session.CreateWorkspace(ctx, *base, *email, password, code, *tenant, *name)
	if e != nil {
		return fail(errOut, e)
	}
	return render.Value(out, map[string]string{"name": *name, "tenant": *tenant, "status": "provisioning"}, format)
}

func hasURLFlag(args []string) bool {
	for _, arg := range args {
		if arg == "--url" || arg == "-url" || strings.HasPrefix(arg, "--url=") || strings.HasPrefix(arg, "-url=") {
			return true
		}
	}
	return false
}

func identityWorkspaceCreate(args []string, profile, base, selectedTenant, defaultTenant string, out, errOut io.Writer, format string) int {
	f := flag.NewFlagSet("workspace create", flag.ContinueOnError)
	f.SetOutput(errOut)
	name := f.String("name", "", "workspace name")
	tenant := f.String("tenant", selectedTenant, "tenant name (optional for a single authorized tenant)")
	if f.Parse(args) != nil || f.NArg() != 0 || strings.TrimSpace(*name) == "" {
		return 2
	}
	t, err := session.GetIdentity(profile)
	if err != nil || t.Origin != base {
		return fail(errOut, fmt.Errorf("identity session unavailable; run login --headless"))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	items, e := session.IdentityTenants(ctx, t)
	if e != nil {
		return fail(errOut, e)
	}
	tenantName := *tenant
	if *tenant == "" && defaultTenant != "" {
		for _, item := range items {
			if item.ID == defaultTenant {
				*tenant = item.Name
				tenantName = item.Name
				break
			}
		}
	}
	if *tenant != "" {
		found := false
		for _, item := range items {
			if strings.EqualFold(strings.TrimSpace(item.Name), strings.TrimSpace(*tenant)) {
				*tenant = item.ID
				found = true
				break
			}
		}
		if !found {
			return fail(errOut, fmt.Errorf("tenant not found"))
		}
	} else {
		for _, item := range items {
			if item.Role == "owner" || item.Role == "admin" {
				if *tenant != "" {
					return fail(errOut, fmt.Errorf("multiple tenants; use --tenant (see flenoq tenant list)"))
				}
				*tenant = item.ID
				tenantName = item.Name
			}
		}
		if *tenant == "" {
			return fail(errOut, fmt.Errorf("no administrable tenant"))
		}
	}
	id, err := session.IdentityCreateWorkspace(ctx, t, *tenant, *name)
	if err != nil {
		return fail(errOut, err)
	}
	_ = id
	return render.Value(out, map[string]string{"name": *name, "tenant": tenantName, "status": "provisioning"}, format)
}
