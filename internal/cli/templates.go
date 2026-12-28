package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Flenoq/flenoq-cli/internal/client"
)

type variables map[string]string

func (v *variables) String() string { return "" }
func (v *variables) Set(s string) error {
	key, val, ok := strings.Cut(s, "=")
	if !ok || key == "" || strings.ContainsAny(key, " .{}\r\n") {
		return fmt.Errorf("expected KEY=VALUE")
	}
	if *v == nil {
		*v = variables{}
	}
	if _, exists := (*v)[key]; exists {
		return fmt.Errorf("duplicate variable")
	}
	(*v)[key] = val
	return nil
}
func templateCommand(ctx context.Context, c *client.Client, args []string, errOut io.Writer) (json.RawMessage, error) {
	if len(args) == 0 {
		return nil, errUsage
	}
	op := args[0]
	rest := args[1:]
	id := ""
	if op == "update" || op == "render" {
		if len(rest) == 0 {
			return nil, errUsage
		}
		id = rest[0]
		rest = rest[1:]
	}
	f := flag.NewFlagSet("templates "+op, flag.ContinueOnError)
	f.SetOutput(errOut)
	if op == "render" {
		var vars variables
		f.Var(&vars, "var", "template variable KEY=VALUE (repeatable)")
		locale := f.String("locale", "", "translation locale (e.g. es or en-us)")
		output := f.String("html-out", "", "write rendered HTML to file")
		if f.Parse(rest) != nil || f.NArg() != 0 {
			return nil, errUsage
		}
		raw, err := c.RenderTemplateLocale(ctx, id, vars, *locale)
		if err != nil {
			return nil, err
		}
		if *output != "" {
			var result struct {
				HTML string `json:"html"`
			}
			if json.Unmarshal(raw, &result) != nil || result.HTML == "" {
				return nil, fmt.Errorf("invalid render response")
			}
			if err = os.WriteFile(*output, []byte(result.HTML), 0600); err != nil {
				return nil, err
			}
		}
		return raw, nil
	}
	if op != "create" && op != "update" {
		return nil, errUsage
	}
	var b client.TemplateInput
	f.StringVar(&b.Name, "name", "", "template name")
	f.StringVar(&b.Subject, "subject", "", "subject template")
	translations := f.String("translations-file", "", "JSON translations file")
	mjml := f.String("mjml-file", "", "MJML source file")
	html := f.String("html-file", "", "legacy HTML source file")
	if f.Parse(rest) != nil || f.NArg() != 0 || b.Name == "" || b.Subject == "" || (*mjml == "") == (*html == "") {
		return nil, errUsage
	}
	path := *mjml
	if path == "" {
		path = *html
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	max := int64(1 << 20)
	if *mjml != "" {
		max = 256 << 10
	}
	data, err := io.ReadAll(io.LimitReader(file, max+1))
	if err != nil || int64(len(data)) > max || len(data) == 0 {
		return nil, fmt.Errorf("invalid template file")
	}
	if *mjml != "" {
		b.MJML = string(data)
	} else {
		b.HTML = string(data)
	}
	if *translations != "" {
		file, e := os.Open(*translations)
		if e != nil {
			return nil, e
		}
		defer file.Close()
		data, e := io.ReadAll(io.LimitReader(file, (1<<20)+1))
		if e != nil || len(data) > 1<<20 || json.Unmarshal(data, &b.Translations) != nil {
			return nil, fmt.Errorf("invalid translations file")
		}
	}
	return c.SaveTemplate(ctx, id, b)
}
