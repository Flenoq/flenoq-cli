package cli

import (
	"context"
	"encoding/json"
	"flag"
	"io"

	"github.com/Flenoq/flenoq-cli/internal/client"
)

func senderCommand(ctx context.Context, c *client.Client, args []string, errOut io.Writer) (json.RawMessage, error) {
	if len(args) == 0 {
		return nil, errUsage
	}
	op := args[0]
	switch op {
	case "list", "policy", "brand":
		if len(args) != 1 {
			return nil, errUsage
		}
		return c.SenderOperation(ctx, op, "", nil)
	case "verify", "delete":
		if len(args) != 2 {
			return nil, errUsage
		}
		return c.SenderOperation(ctx, op, args[1], nil)
	case "add", "set-policy", "set-brand":
		f := flag.NewFlagSet("senders "+op, flag.ContinueOnError)
		f.SetOutput(errOut)
		switch op {
		case "add":
			email := f.String("email", "", "sender email")
			selector := f.String("selector", "", "DKIM selector")
			if f.Parse(args[1:]) != nil || f.NArg() != 0 || *email == "" || *selector == "" {
				return nil, errUsage
			}
			return c.SenderOperation(ctx, op, "", map[string]string{"email": *email, "selector": *selector})
		case "set-policy":
			v := f.Bool("require-verified", true, "require verified senders")
			if f.Parse(args[1:]) != nil || f.NArg() != 0 {
				return nil, errUsage
			}
			return c.SenderOperation(ctx, op, "", map[string]bool{"require_verified": *v})
		case "set-brand":
			name := f.String("name", "", "brand name")
			logo := f.String("logo-url", "", "HTTPS logo URL")
			color := f.String("primary-color", "", "hex color")
			if f.Parse(args[1:]) != nil || f.NArg() != 0 {
				return nil, errUsage
			}
			return c.SenderOperation(ctx, op, "", map[string]string{"name": *name, "logo_url": *logo, "primary_color": *color})
		}
	}
	return nil, errUsage
}
