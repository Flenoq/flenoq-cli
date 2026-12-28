package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/Flenoq/flenoq-cli/internal/client"
	"io"
)

func campaignCommand(ctx context.Context, c *client.Client, args []string, in io.Reader, out io.Writer) (json.RawMessage, error) {
	if len(args) < 2 {
		return nil, errUsage
	}
	op := args[1]
	rest := args[2:]
	id, cursor, key := "", "", ""
	switch op {
	case "list":
	case "create", "preview":
	case "get", "update", "report", "schedule", "pause", "resume", "cancel", "finalize", "retry", "test":
		if len(rest) < 1 {
			return nil, errUsage
		}
		id = rest[0]
		rest = rest[1:]
	default:
		return nil, errUsage
	}
	f := flag.NewFlagSet("campaigns", flag.ContinueOnError)
	f.SetOutput(out)
	if op == "list" {
		f.StringVar(&cursor, "cursor", "", "pagination cursor")
	}
	if op == "report" {
		f.StringVar(&cursor, "variant", "", "a, b or pending")
	}
	if op == "test" {
		f.StringVar(&key, "idempotency-key", "", "stable idempotency key")
	}
	if f.Parse(rest) != nil || f.NArg() != 0 || op == "test" && key == "" {
		return nil, errUsage
	}
	var body any
	switch op {
	case "create", "preview", "update", "test", "finalize":
		raw, e := io.ReadAll(io.LimitReader(in, (2<<20)+1))
		if e != nil || len(raw) > 2<<20 || !json.Valid(raw) {
			return nil, fmt.Errorf("%w: expected JSON on stdin", errUsage)
		}
		body = json.RawMessage(raw)
	}
	return c.CampaignOperation(ctx, op, id, cursor, key, body)
}
