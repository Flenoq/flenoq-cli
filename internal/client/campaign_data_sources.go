package client

import (
	"context"
	"encoding/json"
	"errors"
)

// CampaignDataSource never accepts a URL or token in the request path.
func (c *Client) CampaignDataSource(ctx context.Context, op, id string, body json.RawMessage) (json.RawMessage, error) {
	p, e := c.path()
	if e != nil {
		return nil, e
	}
	p += "/campaign-data-sources"
	if id != "" {
		if !uuid.MatchString(id) {
			return nil, errors.New("invalid data source UUID")
		}
		p += "/" + id
	}
	method := "GET"
	switch op {
	case "list":
		if id != "" || body != nil {
			return nil, errors.New("invalid request")
		}
	case "add":
		if id != "" || body == nil {
			return nil, errors.New("data source definition required")
		}
		method = "POST"
	case "update":
		if id == "" || body == nil {
			return nil, errors.New("data source UUID and definition required")
		}
		method = "PUT"
	case "delete":
		if id == "" || body != nil {
			return nil, errors.New("data source UUID required")
		}
		method = "DELETE"
	default:
		return nil, errors.New("invalid data source operation")
	}
	var data any
	if body != nil {
		data = body
	}
	return c.request(ctx, method, p, "", data, true)
}
