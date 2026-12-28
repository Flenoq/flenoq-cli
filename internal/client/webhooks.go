package client

import (
	"context"
	"encoding/json"
	"errors"
)

func (c *Client) Webhook(ctx context.Context, op, id string, body json.RawMessage) (json.RawMessage, error) {
	p, e := c.path()
	if e != nil {
		return nil, e
	}
	p += "/webhooks"
	if id != "" {
		if !uuid.MatchString(id) {
			return nil, errors.New("invalid webhook UUID")
		}
		p += "/" + id
	}
	method := "GET"
	switch op {
	case "list":
		if id != "" || body != nil {
			return nil, errors.New("invalid request")
		}
	case "create":
		if id != "" || body == nil {
			return nil, errors.New("webhook definition required")
		}
		method = "POST"
	case "update":
		if id == "" || body == nil {
			return nil, errors.New("webhook UUID and definition required")
		}
		method = "PUT"
	case "delete":
		if id == "" || body != nil {
			return nil, errors.New("webhook UUID required")
		}
		method = "DELETE"
	case "rotate":
		if id == "" || body != nil {
			return nil, errors.New("webhook UUID required")
		}
		method = "POST"
		p += "/rotate"
	case "deliveries":
		if id == "" || body != nil {
			return nil, errors.New("webhook UUID required")
		}
		p += "/deliveries"
	default:
		return nil, errors.New("invalid webhook operation")
	}
	var data any
	if body != nil {
		data = body
	}
	return c.request(ctx, method, p, "", data, true)
}
