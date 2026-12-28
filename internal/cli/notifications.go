package cli

import (
	"context"
	"encoding/json"
	"github.com/Flenoq/flenoq-cli/internal/client"
	"io"
)

func notificationCommand(ctx context.Context, c *client.Client, args []string, in io.Reader) (json.RawMessage, error) {
	if len(args) == 1 && args[0] == "list" {
		return c.Notifications(ctx, "", nil)
	}
	if len(args) == 2 && args[0] == "get" {
		return c.Notifications(ctx, args[1], nil)
	}
	if len(args) == 2 && args[0] == "put" {
		data, e := io.ReadAll(io.LimitReader(in, (64<<10)+1))
		if e != nil || len(data) > 64<<10 {
			return nil, errUsage
		}
		var body client.NotificationInput
		if json.Unmarshal(data, &body) != nil {
			return nil, errUsage
		}
		return c.Notifications(ctx, args[1], &body)
	}
	return nil, errUsage
}
