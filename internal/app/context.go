package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/Flenoq/flenoq-cli/internal/session"
)

type selectors struct{ tenant, workspace, format string }

func parseSelectors(args []string, errOut io.Writer) (selectors, []string, error) {
	s := selectors{format: "table"}
	f := flag.NewFlagSet("flenoq", flag.ContinueOnError)
	f.SetOutput(errOut)
	f.StringVar(&s.tenant, "t", "", "tenant name")
	f.StringVar(&s.tenant, "tenant", "", "tenant name")
	f.StringVar(&s.workspace, "w", "", "workspace name")
	f.StringVar(&s.workspace, "workspace", "", "workspace name")
	f.StringVar(&s.format, "o", "table", "table or json")
	f.StringVar(&s.format, "output", "table", "table or json")
	// Only consume global selectors, leaving command-specific flags untouched.
	i := 0
	for i < len(args) {
		key := strings.SplitN(args[i], "=", 2)[0]
		if key != "-t" && key != "--tenant" && key != "-tenant" && key != "-w" && key != "--workspace" && key != "-workspace" && key != "-o" && key != "--output" && key != "-output" {
			break
		}
		if strings.Contains(args[i], "=") {
			i++
		} else {
			i += 2
		}
	}
	if i > len(args) {
		return s, nil, errors.New("missing global flag value")
	}
	if err := f.Parse(args[:i]); err != nil {
		return s, nil, err
	}
	if s.format != "table" && s.format != "json" {
		return s, nil, errors.New("output must be table or json")
	}
	return s, args[i:], nil
}

type catalog struct {
	tenants    []session.Tenant
	workspaces []session.Workspace
}

func loadCatalog(profile, origin string) (catalog, error) {
	var c catalog
	t, err := session.GetIdentity(profile)
	if err != nil || t.Origin != origin || !time.Now().Before(t.Expires) {
		return c, errors.New("identity session unavailable; run flenoq login --headless")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	c.tenants, err = session.IdentityTenants(ctx, t)
	if err != nil {
		return c, err
	}
	c.workspaces, err = session.IdentityWorkspaces(ctx, t)
	return c, err
}

func (c catalog) tenantName(id string) string {
	for _, t := range c.tenants {
		if t.ID == id {
			return t.Name
		}
	}
	return ""
}
func (c catalog) resolve(tenant, workspace string) (session.Workspace, error) {
	var found []session.Workspace
	for _, w := range c.workspaces {
		if w.State != "active" {
			continue
		}
		if workspace != "" && !strings.EqualFold(strings.TrimSpace(w.Name), strings.TrimSpace(workspace)) {
			continue
		}
		if tenant != "" && !strings.EqualFold(strings.TrimSpace(c.tenantName(w.Tenant)), strings.TrimSpace(tenant)) {
			continue
		}
		found = append(found, w)
	}
	if len(found) == 0 {
		return session.Workspace{}, errors.New("active workspace not found for the selected tenant/name")
	}
	if len(found) > 1 {
		return session.Workspace{}, errors.New("ambiguous workspace; specify both -t and -w")
	}
	return found[0], nil
}
func (c catalog) tenantID(name string) (string, error) {
	for _, t := range c.tenants {
		if strings.EqualFold(strings.TrimSpace(t.Name), strings.TrimSpace(name)) {
			return t.ID, nil
		}
	}
	return "", errors.New("tenant not found")
}
func cleanCell(s string) string { return strings.Join(strings.Fields(s), " ") }
func printTable(out io.Writer, header []string, rows [][]string) int {
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	for _, row := range append([][]string{header}, rows...) {
		cells := make([]string, len(row))
		for i, v := range row {
			cells[i] = cleanCell(v)
		}
		if _, err := fmt.Fprintln(w, strings.Join(cells, "\t")); err != nil {
			return 1
		}
	}
	if w.Flush() != nil {
		return 1
	}
	return 0
}
func tenantList(out io.Writer, c catalog, format, current string) int {
	rows := [][]string{}
	items := []map[string]string{}
	for _, t := range c.tenants {
		mark := ""
		if t.ID == current {
			mark = "*"
		}
		rows = append(rows, []string{mark, t.Name, t.Role})
		items = append(items, map[string]string{"name": t.Name, "role": t.Role})
	}
	if format == "json" {
		return output(out, items)
	}
	return printTable(out, []string{"CURRENT", "TENANT", "ROLE"}, rows)
}
func workspaceList(out io.Writer, c catalog, format, current, tenant string) int {
	rows := [][]string{}
	items := []map[string]string{}
	for _, w := range c.workspaces {
		name := c.tenantName(w.Tenant)
		if tenant != "" && !strings.EqualFold(name, tenant) {
			continue
		}
		mark := ""
		if w.ID == current {
			mark = "*"
		}
		rows = append(rows, []string{mark, w.Name, name, w.State})
		items = append(items, map[string]string{"name": w.Name, "tenant": name, "state": w.State})
	}
	if format == "json" {
		return output(out, items)
	}
	return printTable(out, []string{"CURRENT", "WORKSPACE", "TENANT", "STATE"}, rows)
}

// contextListFormat also accepts output flags after the list command.
func contextListFormat(args []string, fallback string, errOut io.Writer) (string, bool) {
	f := flag.NewFlagSet("list", flag.ContinueOnError)
	f.SetOutput(errOut)
	format := fallback
	f.StringVar(&format, "o", fallback, "table or json")
	f.StringVar(&format, "output", fallback, "table or json")
	if f.Parse(args) != nil || f.NArg() != 0 || (format != "table" && format != "json") {
		return "", false
	}
	return format, true
}

func jsonContext(out io.Writer, name, tenant, workspace string) int {
	return output(out, map[string]string{"profile": name, "tenant": tenant, "workspace": workspace})
}

func renderContext(out io.Writer, format, profile, tenant, workspace string) int {
	if format == "json" {
		return jsonContext(out, profile, tenant, workspace)
	}
	if tenant == "" {
		tenant = "-"
	}
	if workspace == "" {
		workspace = "-"
	}
	return printTable(out, []string{"PROFILE", "TENANT", "WORKSPACE"}, [][]string{{profile, tenant, workspace}})
}

func contextNames(c catalog, tenantID, workspaceID, current string, workspaces map[string]string) (string, string) {
	if workspaceID == "" {
		workspaceID = current
	}
	if tenantID == "" {
		tenantID = workspaces[workspaceID]
	}
	for _, w := range c.workspaces {
		if w.ID == workspaceID {
			return c.tenantName(w.Tenant), w.Name
		}
	}
	return c.tenantName(tenantID), ""
}

// selectContext changes only the local default, never OAuth grants.
func selectContext(c catalog, p *session.Profile, tenant, workspace string) error {
	tenantID, err := c.tenantID(tenant)
	if err != nil {
		return err
	}
	if workspace == "" {
		p.DefaultTenant, p.DefaultWorkspace, p.Current = tenantID, "", ""
		return nil
	}
	w, err := c.resolve(tenant, workspace)
	if err != nil {
		return err
	}
	p.DefaultTenant, p.DefaultWorkspace, p.Current = tenantID, w.ID, w.ID
	return nil
}
