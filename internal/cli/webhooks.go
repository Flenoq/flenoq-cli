package cli

import (
	"context"
	"encoding/json"
	"flag"
	"io"

	"github.com/Flenoq/flenoq-cli/internal/client"
)

func webhookCommand(ctx context.Context, c *client.Client, args []string, in io.Reader, out io.Writer) (json.RawMessage, error) {
	if len(args) == 0 {
		return nil, errUsage
	}
	op := args[0]
	rest := args[1:]
	id := ""
	switch op {
	case "list", "create":
	case "update", "delete", "rotate", "deliveries":
		if len(rest) < 1 {
			return nil, errUsage
		}
		id = rest[0]
		rest = rest[1:]
	default:
		return nil, errUsage
	}
	f := flag.NewFlagSet("webhooks "+op, flag.ContinueOnError)
	f.SetOutput(out)
	if f.Parse(rest) != nil || f.NArg() != 0 {
		return nil, errUsage
	}
	var body json.RawMessage
	if op == "create" || op == "update" {
		var e error
		body, e = readObject(in)
		if e != nil {
			return nil, e
		}
	}
	return c.Webhook(ctx, op, id, body)
}
