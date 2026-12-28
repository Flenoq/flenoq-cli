package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"github.com/Flenoq/flenoq-cli/internal/client"
)

func contactCommand(ctx context.Context, c *client.Client, args []string, in io.Reader, errOut io.Writer) (json.RawMessage, error) {
	if len(args) == 0 {
		return nil, errUsage
	}
	var op, id, list, cursor, search string
	var body any
	switch args[0] {
	case "list":
		f := flag.NewFlagSet("contacts list", flag.ContinueOnError)
		f.SetOutput(errOut)
		f.StringVar(&cursor, "cursor", "", "pagination cursor")
		f.StringVar(&search, "search", "", "email search")
		if f.Parse(args[1:]) != nil || f.NArg() != 0 {
			return nil, errUsage
		}
		op = "list"
	case "timeline":
		if len(args) < 2 {
			return nil, errUsage
		}
		f := flag.NewFlagSet("contacts timeline", flag.ContinueOnError)
		f.SetOutput(errOut)
		cursor := f.String("cursor", "", "previous timeline cursor")
		limit := f.Int("limit", 200, "maximum entries (1-200)")
		if f.Parse(args[2:]) != nil || f.NArg() != 0 {
			return nil, errUsage
		}
		raw, next, err := c.ContactTimeline(ctx, args[1], *cursor, *limit)
		if next != "" {
			fmt.Fprintf(errOut, "Next cursor: %s\n", next)
		}
		return raw, err
	case "get", "delete", "subscriptions":
		if len(args) != 2 {
			return nil, errUsage
		}
		op = args[0]
		id = args[1]
	case "upsert":
		if len(args) != 1 {
			return nil, errUsage
		}
		op = "upsert"
	case "lists":
		if len(args) != 1 {
			return nil, errUsage
		}
		op = "lists"
	case "save-list":
		if len(args) > 2 {
			return nil, errUsage
		}
		op = "save-list"
		if len(args) == 2 {
			id = args[1]
		}
	case "delete-list":
		if len(args) != 2 {
			return nil, errUsage
		}
		op = "delete-list"
		id = args[1]
	case "subscribe":
		if len(args) != 3 {
			return nil, errUsage
		}
		op = "subscribe"
		id = args[1]
		list = args[2]
	default:
		return nil, errUsage
	}
	if op == "upsert" || op == "save-list" || op == "subscribe" {
		raw, e := io.ReadAll(io.LimitReader(in, (1<<20)+1))
		if e != nil || len(raw) > 1<<20 || !json.Valid(raw) {
			return nil, fmt.Errorf("%w: expected JSON on stdin", errUsage)
		}
		body = json.RawMessage(raw)
	}
	return c.ContactOperation(ctx, op, id, list, cursor, search, body)
}
