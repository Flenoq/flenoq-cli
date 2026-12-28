package cli

import (
	"context"
	"encoding/json"
	"io"

	"github.com/Flenoq/flenoq-cli/internal/client"
)

func integrationCommand(ctx context.Context, c *client.Client, args []string, in io.Reader) (json.RawMessage, error) {
	if len(args) != 2 || args[0] != "turnstile" {
		return nil, errUsage
	}
	op := args[1]
	var body json.RawMessage
	if op == "set" {
		var e error
		body, e = readObject(in)
		if e != nil {
			return nil, e
		}
	}
	if op != "get" && op != "set" && op != "delete" {
		return nil, errUsage
	}
	return c.Turnstile(ctx, op, body)
}
