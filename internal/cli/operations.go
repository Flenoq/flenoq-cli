package cli

import (
	"context"
	"encoding/json"
	"flag"
	"io"
	"net/url"
	"strconv"

	"github.com/Flenoq/flenoq-cli/internal/client"
)

func diagnosticsCommand(ctx context.Context, c *client.Client, args []string, out io.Writer) (json.RawMessage, error) {
	if len(args) == 0 || args[0] != "list" {
		return nil, errUsage
	}
	f := flag.NewFlagSet("diagnostics list", flag.ContinueOnError)
	f.SetOutput(out)
	kind := f.String("type", "all", "all, messages, incoming or outgoing")
	status := f.String("status", "", "status filter")
	resource := f.String("resource", "", "resource UUID")
	since := f.String("since", "", "RFC3339 lower bound")
	until := f.String("until", "", "RFC3339 upper bound")
	cursor := f.String("cursor", "", "previous page cursor")
	limit := f.Int("limit", 50, "maximum results (1-200)")
	if f.Parse(args[1:]) != nil || f.NArg() != 0 || *limit < 1 || *limit > 200 || len(*cursor) > 512 {
		return nil, errUsage
	}
	q := url.Values{"type": {*kind}, "limit": {strconv.Itoa(*limit)}}
	for k, v := range map[string]string{"status": *status, "resource_id": *resource, "since": *since, "until": *until, "cursor": *cursor} {
		if v != "" {
			q.Set(k, v)
		}
	}
	return c.Diagnostics(ctx, q)
}

func auditCommand(ctx context.Context, c *client.Client, args []string, out io.Writer) (json.RawMessage, error) {
	if len(args) == 0 || args[0] != "list" {
		return nil, errUsage
	}
	f := flag.NewFlagSet("audit list", flag.ContinueOnError)
	f.SetOutput(out)
	limit := f.Int("limit", 50, "maximum results (1-200)")
	cursor := f.String("cursor", "", "previous page cursor")
	action := f.String("action", "", "action filter")
	actor := f.String("actor", "", "actor UUID filter")
	if f.Parse(args[1:]) != nil || f.NArg() != 0 {
		return nil, errUsage
	}
	return c.Audit(ctx, *limit, *cursor, *action, *actor)
}
func retentionCommand(ctx context.Context, c *client.Client, args []string, out io.Writer) (json.RawMessage, error) {
	if len(args) == 0 {
		return nil, errUsage
	}
	op := args[0]
	rest := args[1:]
	key := ""
	switch op {
	case "list", "jobs":
	case "policy", "preview", "confirm", "cancel", "execute":
		if len(rest) < 1 {
			return nil, errUsage
		}
		key = rest[0]
		rest = rest[1:]
	default:
		return nil, errUsage
	}
	f := flag.NewFlagSet("retention "+op, flag.ContinueOnError)
	f.SetOutput(out)
	var days int
	var inherit, disable bool
	if op == "policy" {
		f.IntVar(&days, "days", 0, "retention days")
		f.BoolVar(&inherit, "inherit", false, "inherit tenant policy")
		f.BoolVar(&disable, "disable", false, "disable automatic retention")
	}
	if f.Parse(rest) != nil || f.NArg() != 0 {
		return nil, errUsage
	}
	var value *int
	if op == "policy" {
		chosen := 0
		f.Visit(func(*flag.Flag) { chosen++ })
		if chosen != 1 || (!inherit && !disable && days == 0) || (!inherit && !disable && days < 1) {
			return nil, errUsage
		}
		// Boolean flags must be explicitly true, not --inherit=false / --disable=false.
		if days > 0 {
			value = &days
		} else if !inherit && !disable {
			return nil, errUsage
		}
		if disable && inherit {
			return nil, errUsage
		}
	}
	return c.Retention(ctx, op, key, value, inherit)
}
