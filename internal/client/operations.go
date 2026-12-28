package client

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
)

func (c *Client) Diagnostics(ctx context.Context, filters url.Values) (json.RawMessage, error) {
	p, err := c.path()
	if err != nil {
		return nil, err
	}
	if len(filters.Encode()) > 2048 {
		return nil, errors.New("invalid diagnostics filter")
	}
	return c.request(ctx, "GET", p+"/diagnostics?"+filters.Encode(), "", nil, true)
}

func (c *Client) Audit(ctx context.Context, limit int, cursor, action, actor string) (json.RawMessage, error) {
	p, e := c.path()
	if e != nil {
		return nil, e
	}
	if limit < 1 || limit > 200 || (cursor != "" && !uuid.MatchString(cursor)) || (actor != "" && !uuid.MatchString(actor)) || len(action) > 128 {
		return nil, errors.New("invalid audit filter")
	}
	q := url.Values{"limit": {strconv.Itoa(limit)}}
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	if action != "" {
		q.Set("action", action)
	}
	if actor != "" {
		q.Set("actor", actor)
	}
	return c.request(ctx, "GET", p+"/audit?"+q.Encode(), "", nil, true)
}
func (c *Client) Retention(ctx context.Context, op, key string, days *int, inherit bool) (json.RawMessage, error) {
	p, e := c.path()
	if e != nil {
		return nil, e
	}
	base := p
	p += "/retention"
	method := "GET"
	var body any
	category := func() bool { return key == "message-content" || key == "tracking" }
	switch op {
	case "list", "jobs":
		if key != "" || days != nil || inherit {
			return nil, errors.New("invalid retention request")
		}
		if op == "jobs" {
			p += "-jobs"
		}
	case "policy":
		if !category() || (days != nil && (*days < 1 || *days > 3650 || inherit)) {
			return nil, errors.New("invalid retention policy")
		}
		method = "PUT"
		p += "/" + key
		body = map[string]any{"days": days, "inherit": inherit}
	case "preview":
		if !category() || days != nil || inherit {
			return nil, errors.New("invalid retention category")
		}
		method = "POST"
		p += "/" + key + "/preview"
	case "confirm", "cancel", "execute":
		if !uuid.MatchString(key) || days != nil || inherit {
			return nil, errors.New("retention job UUID required")
		}
		method = "POST"
		p = base + "/retention-jobs/" + key + "/" + op
	default:
		return nil, errors.New("invalid retention operation")
	}
	return c.request(ctx, method, p, "", body, true)
}
