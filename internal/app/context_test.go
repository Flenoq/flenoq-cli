package app

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Flenoq/flenoq-cli/internal/session"
)

func TestSelectors(t *testing.T) {
	var errOut bytes.Buffer
	s, args, err := parseSelectors([]string{"-t", "TenantTest", "-w=WorkspaceTest", "-o", "json", "messages", "list", "--limit", "5"}, &errOut)
	if err != nil || s.tenant != "TenantTest" || s.workspace != "WorkspaceTest" || s.format != "json" || strings.Join(args, " ") != "messages list --limit 5" {
		t.Fatalf("%+v %v %v", s, args, err)
	}
	for _, args := range [][]string{{"-t"}, {"-o", "yaml", "tenant", "list"}} {
		if _, _, err := parseSelectors(args, &errOut); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
}

func TestNamedContexts(t *testing.T) {
	c := catalog{
		tenants:    []session.Tenant{{ID: "a", Name: "Acme", Role: "owner"}, {ID: "b", Name: "Other", Role: "member"}},
		workspaces: []session.Workspace{{ID: "one", Name: "Prod", Tenant: "a", State: "active"}, {ID: "two", Name: "Prod", Tenant: "b", State: "active"}, {ID: "three", Name: "Pending", Tenant: "a", State: "provisioning"}},
	}
	w, err := c.resolve(" acme ", "PROD")
	if err != nil || w.ID != "one" {
		t.Fatalf("%+v %v", w, err)
	}
	for _, pair := range [][2]string{{"", "Prod"}, {"Acme", "Pending"}, {"Other", "missing"}} {
		if _, err = c.resolve(pair[0], pair[1]); err == nil {
			t.Fatalf("accepted %v", pair)
		}
	}
	var out bytes.Buffer
	if workspaceList(&out, c, "table", "one", "Acme") != 0 || strings.Contains(out.String(), "one") || !strings.Contains(out.String(), "Prod") || !strings.Contains(out.String(), "*") {
		t.Fatal(out.String())
	}
	out.Reset()
	if tenantList(&out, c, "json", "a") != 0 || strings.Contains(out.String(), `"id"`) || !strings.Contains(out.String(), "Acme") {
		t.Fatal(out.String())
	}
}

func TestSelectContext(t *testing.T) {
	c := catalog{
		tenants:    []session.Tenant{{ID: "a", Name: "Acme"}, {ID: "b", Name: "Other"}},
		workspaces: []session.Workspace{{ID: "one", Name: "Prod", Tenant: "a", State: "active"}, {ID: "two", Name: "Prod", Tenant: "b", State: "active"}},
	}
	p := &session.Profile{Workspaces: map[string]string{"one": "a"}}
	if err := selectContext(c, p, "Acme", "Prod"); err != nil || p.DefaultTenant != "a" || p.DefaultWorkspace != "one" {
		t.Fatalf("%+v %v", p, err)
	}
	if err := selectContext(c, p, "Other", "missing"); err == nil || p.DefaultWorkspace != "one" {
		t.Fatal("failed selection changed context")
	}
	if err := selectContext(c, p, "Other", ""); err != nil || p.DefaultTenant != "b" || p.DefaultWorkspace != "" || p.Current != "" {
		t.Fatalf("%+v %v", p, err)
	}
	if p.Workspaces["one"] != "a" {
		t.Fatal("selection changed credentials")
	}
}

func TestRenderContext(t *testing.T) {
	var out bytes.Buffer
	if renderContext(&out, "table", "default", "Acme", "") != 0 ||
		!strings.Contains(out.String(), "PROFILE") || !strings.Contains(out.String(), "WORKSPACE") ||
		!strings.Contains(out.String(), "-") || strings.Contains(out.String(), "{") {
		t.Fatal(out.String())
	}
	out.Reset()
	if renderContext(&out, "json", "default", "Acme", "Prod") != 0 ||
		strings.TrimSpace(out.String()) != `{"profile":"default","tenant":"Acme","workspace":"Prod"}` {
		t.Fatal(out.String())
	}
}
