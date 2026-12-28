package client

import (
	"context"
	"encoding/json"
	"errors"
)

func (c *Client) SenderOperation(ctx context.Context, op, id string, body any) (json.RawMessage, error) {
	p, e := c.path()
	if e != nil {
		return nil, e
	}
	method := "GET"
	path := ""
	switch op {
	case "list":
		path = "/senders"
	case "add":
		method = "POST"
		path = "/senders"
	case "verify", "delete":
		if !uuid.MatchString(id) {
			return nil, errors.New("sender UUID required")
		}
		path = "/senders/" + id
		if op == "verify" {
			method = "POST"
			path += "/verify"
		} else {
			method = "DELETE"
		}
	case "policy":
		path = "/sender-policy"
	case "set-policy":
		method = "PUT"
		path = "/sender-policy"
	case "brand":
		path = "/brand"
	case "set-brand":
		method = "PUT"
		path = "/brand"
	default:
		return nil, errors.New("invalid sender operation")
	}
	return c.request(ctx, method, p+path, "", body, true)
}
