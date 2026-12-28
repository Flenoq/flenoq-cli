package cli

import (
	"context"
	"encoding/json"
	"io"

	"github.com/Flenoq/flenoq-cli/internal/client"
)

func campaignDataSourceCommand(ctx context.Context, c *client.Client, args []string, in io.Reader) (json.RawMessage, error) {
	if len(args) == 0 {
		return nil, errUsage
	}
	op := args[0]
	id := ""
	switch op {
	case "list", "add":
		if len(args) != 1 {
			return nil, errUsage
		}
	case "update", "delete":
		if len(args) != 2 {
			return nil, errUsage
		}
		id = args[1]
	default:
		return nil, errUsage
	}
	var body json.RawMessage
	// The bearer token may only be supplied in JSON on stdin, not via argv.
	if op == "add" || op == "update" {
		var e error
		body, e = readObject(in)
		if e != nil {
			return nil, e
		}
	}
	return c.CampaignDataSource(ctx, op, id, body)
}
