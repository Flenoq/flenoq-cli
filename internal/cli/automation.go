package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/url"

	"github.com/Flenoq/flenoq-cli/internal/client"
)

func readObject(in io.Reader) (json.RawMessage, error) {
	b, e := io.ReadAll(io.LimitReader(in, (1<<20)+1))
	var object map[string]json.RawMessage
	if e != nil || len(b) > 1<<20 || json.Unmarshal(b, &object) != nil || object == nil {
		return nil, fmt.Errorf("%w: expected JSON object on stdin", errUsage)
	}
	return json.RawMessage(b), nil
}
func automationCommand(ctx context.Context, c *client.Client, args []string, in io.Reader, out io.Writer) (json.RawMessage, error) {
	if len(args) == 0 {
		return nil, errUsage
	}
	op := args[0]
	rest := args[1:]
	flow, run, cursor := "", "", ""
	switch op {
	case "list", "create", "reply":
	case "get", "update", "pause", "resume", "runs":
		if len(rest) < 1 {
			return nil, errUsage
		}
		flow = rest[0]
		rest = rest[1:]
	case "run", "cancel":
		if len(rest) < 2 {
			return nil, errUsage
		}
		flow, run = rest[0], rest[1]
		rest = rest[2:]
	default:
		return nil, errUsage
	}
	f := flag.NewFlagSet("automations "+op, flag.ContinueOnError)
	f.SetOutput(out)
	if op == "list" {
		f.StringVar(&cursor, "cursor", "", "pagination cursor")
	}
	if f.Parse(rest) != nil || f.NArg() != 0 {
		return nil, errUsage
	}
	var body json.RawMessage
	if op == "create" || op == "update" || op == "reply" {
		var e error
		body, e = readObject(in)
		if e != nil {
			return nil, e
		}
	}
	return c.Automation(ctx, op, flow, run, cursor, body)
}
func webAnalyticsCommand(ctx context.Context, c *client.Client, args []string, in io.Reader, out io.Writer) (json.RawMessage, error) {
	if len(args) == 0 {
		return nil, errUsage
	}
	op := args[0]
	rest := args[1:]
	id := ""
	switch op {
	case "settings", "set-settings", "report", "annotations", "add-annotation", "identify", "record":
	case "delete-annotation":
		if len(rest) < 1 {
			return nil, errUsage
		}
		id = rest[0]
		rest = rest[1:]
	default:
		return nil, errUsage
	}
	f := flag.NewFlagSet("web-analytics "+op, flag.ContinueOnError)
	f.SetOutput(out)
	q := url.Values{}
	if op == "report" {
		for _, k := range []string{"from", "to", "group", "campaign"} {
			key := k
			f.Func(key, "report "+key, func(v string) error { q.Set(key, v); return nil })
		}
	}
	if f.Parse(rest) != nil || f.NArg() != 0 {
		return nil, errUsage
	}
	var body json.RawMessage
	if op == "set-settings" || op == "add-annotation" || op == "identify" || op == "record" {
		var e error
		body, e = readObject(in)
		if e != nil {
			return nil, e
		}
	}
	return c.WebAnalytics(ctx, op, id, q, body)
}
