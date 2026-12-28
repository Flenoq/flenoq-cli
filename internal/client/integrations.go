package client

import (
	"context"
	"encoding/json"
	"errors"
)

func (c *Client) Turnstile(ctx context.Context, op string, body json.RawMessage) (json.RawMessage, error) {
	p, e := c.path()
	if e != nil {
		return nil, e
	}
	p += "/integrations/turnstile"
	method := "GET"
	switch op {
	case "get":
		if body != nil {
			return nil, errors.New("invalid request")
		}
	case "set":
		if body == nil {
			return nil, errors.New("configuration required")
		}
		method = "PUT"
	case "delete":
		if body != nil {
			return nil, errors.New("invalid request")
		}
		method = "DELETE"
	default:
		return nil, errors.New("invalid integration operation")
	}
	var data any
	if body != nil {
		data = body
	}
	return c.request(ctx, method, p, "", data, true)
}
