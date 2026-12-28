package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"github.com/Flenoq/flenoq-cli/internal/client"
)

func segmentCommand(ctx context.Context, c *client.Client, args []string, in io.Reader, errOut io.Writer) (json.RawMessage, error) {
	if len(args) < 2 {
		return nil, errUsage
	}
	var op, id, cursor string
	switch args[0] + " " + args[1] {
	case "events create":
		if len(args) != 2 {
			return nil, errUsage
		}
		op = "event-create"
	case "events list":
		if len(args) < 3 {
			return nil, errUsage
		}
		op = "contact-events"
		id = args[2]
		if err := parseSegmentCursor(args[3:], errOut, &cursor); err != nil {
			return nil, err
		}
	case "segments list":
		op = "segment-list"
		if err := parseSegmentCursor(args[2:], errOut, &cursor); err != nil {
			return nil, err
		}
	case "segments create":
		if len(args) != 2 {
			return nil, errUsage
		}
		op = "segment-create"
	case "segments preview":
		if len(args) != 2 {
			return nil, errUsage
		}
		op = "segment-preview"
	case "segments get", "segments update", "segments delete":
		if len(args) != 3 {
			return nil, errUsage
		}
		op = "segment-" + args[1]
		id = args[2]
	case "segments members":
		if len(args) < 3 {
			return nil, errUsage
		}
		op = "segment-members"
		id = args[2]
		f := flag.NewFlagSet("segments members", flag.ContinueOnError)
		f.SetOutput(errOut)
		f.StringVar(&cursor, "cursor", "", "pagination cursor")
		eligible := f.Bool("eligible-only", false, "only contacts eligible for marketing")
		if f.Parse(args[3:]) != nil || f.NArg() != 0 {
			return nil, errUsage
		}
		if *eligible {
			op = "segment-eligible-members"
		}
	default:
		return nil, errUsage
	}
	var body any
	if op == "event-create" || op == "segment-create" || op == "segment-update" || op == "segment-preview" {
		raw, e := io.ReadAll(io.LimitReader(in, (1<<20)+1))
		if e != nil || len(raw) > 1<<20 || !json.Valid(raw) {
			return nil, fmt.Errorf("%w: expected JSON on stdin", errUsage)
		}
		body = json.RawMessage(raw)
	}
	return c.SegmentOperation(ctx, op, id, cursor, body)
}

func parseSegmentCursor(args []string, out io.Writer, cursor *string) error {
	f := flag.NewFlagSet("pagination", flag.ContinueOnError)
	f.SetOutput(out)
	f.StringVar(cursor, "cursor", "", "pagination cursor")
	if f.Parse(args) != nil || f.NArg() != 0 {
		return errUsage
	}
	return nil
}
