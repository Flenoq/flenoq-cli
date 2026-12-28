package app

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Flenoq/flenoq-cli/internal/cli"
	"github.com/Flenoq/flenoq-cli/internal/client"
)

func TestProfiles(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("FLENOQ_API_URL", "")
	t.Setenv("FLENOQ_API_KEY", "")
	var out, errOut bytes.Buffer
	run := func(args ...string) int {
		out.Reset()
		errOut.Reset()
		return Run(args, strings.NewReader(""), &out, &errOut)
	}
	if run("profile", "add", "dev", "--url", "https://mail.example.test") != 0 {
		t.Fatal(errOut.String())
	}
	if run("profile", "list") != 0 || !strings.Contains(out.String(), "mail.example.test") {
		t.Fatal("missing profile")
	}
	if run("profile", "add", "bad", "--url", "http://example.test") == 0 {
		t.Fatal("insecure URL accepted")
	}
	if run("profile", "use", "missing") == 0 {
		t.Fatal("unknown profile accepted")
	}
	if run("profile", "remove", "dev") != 0 {
		t.Fatal(errOut.String())
	}
}
func TestProfileTargetCannotBeOverridden(t *testing.T) {
	var out, errOut bytes.Buffer
	cfg := client.Config{URL: "https://mail.example.test", Tenant: "11111111-1111-1111-1111-111111111111", Workspace: "22222222-2222-2222-2222-222222222222", Token: "secret"}
	code := cli.RunWithConfig([]string{"--api-url", "https://evil.example", "templates", "list"}, strings.NewReader(""), &out, &errOut, cfg, true)
	if code == 0 || strings.Contains(errOut.String(), "secret") {
		t.Fatal("profile target not pinned")
	}
}
