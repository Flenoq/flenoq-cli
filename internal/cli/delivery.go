package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/Flenoq/flenoq-cli/internal/client"
)

func deliveryCommand(ctx context.Context, c *client.Client, args []string, in io.Reader) (json.RawMessage, error) {
	if len(args) < 1 {
		return nil, errUsage
	}
	if args[0] == "web-version" {
		if len(args) != 2 || (args[1] != "get" && args[1] != "set") {
			return nil, errUsage
		}
		var body any
		if args[1] == "set" {
			raw, e := readObject(in)
			if e != nil {
				return nil, e
			}
			body = raw
		}
		op := "web-version"
		if args[1] == "set" {
			op = "set-web-version"
		}
		return c.DeliveryOperation(ctx, op, "", body)
	}
	op := args[0]
	id := ""
	bodyNeeded := false
	switch op {
	case "settings", "metrics", "domain", "verify-domain", "delete-domain":
		if len(args) != 1 {
			return nil, errUsage
		}
	case "set-settings", "set-domain":
		if len(args) != 1 {
			return nil, errUsage
		}
		bodyNeeded = true
	case "message":
		if len(args) != 2 {
			return nil, errUsage
		}
		id = args[1]
	case "consent", "set-ses":
		if len(args) != 2 {
			return nil, errUsage
		}
		id = args[1]
		bodyNeeded = true
	case "get-ses", "delete-ses", "check-ses-reputation":
		if len(args) != 2 {
			return nil, errUsage
		}
		id = args[1]
	default:
		return nil, errUsage
	}
	var body any
	if bodyNeeded {
		raw, e := io.ReadAll(io.LimitReader(in, (1<<20)+1))
		if e != nil || len(raw) > 1<<20 || !json.Valid(raw) {
			return nil, fmt.Errorf("%w: expected JSON on stdin", errUsage)
		}
		body = json.RawMessage(raw)
	}
	return c.DeliveryOperation(ctx, op, id, body)
}
