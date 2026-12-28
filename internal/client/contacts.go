package client

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

func (c *Client) ContactTimeline(ctx context.Context, id, cursor string, limit int) (json.RawMessage, string, error) {
	p, err := c.path()
	if err != nil {
		return nil, "", err
	}
	if !uuid.MatchString(id) || len(cursor) > 2048 || limit < 1 || limit > 200 {
		return nil, "", errors.New("invalid timeline parameters")
	}
	q := url.Values{"limit": {strconv.Itoa(limit)}}
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	req, err := http.NewRequestWithContext(ctx, "GET", c.base+p+"/contacts/"+id+"/timeline?"+q.Encode(), nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	res, err := c.http.Do(req)
	if err != nil {
		return nil, "", errors.New("API connection failed")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, "", errors.New("timeline request failed")
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 4<<20+1))
	if err != nil || len(b) > 4<<20 || !json.Valid(b) {
		return nil, "", errors.New("invalid API response")
	}
	return b, res.Header.Get("X-Flenoq-Timeline-Next-Cursor"), nil
}

// ContactOperation only permits fixed API paths; identifiers cannot override the workspace.
func (c *Client) ContactOperation(ctx context.Context, op, id, list, cursor, search string, body any) (json.RawMessage, error) {
	p, e := c.path()
	if e != nil {
		return nil, e
	}
	if id != "" && !uuid.MatchString(id) || list != "" && !uuid.MatchString(list) {
		return nil, errors.New("invalid UUID")
	}
	method := "GET"
	switch op {
	case "list":
		p += "/contacts?" + url.Values{"cursor": {cursor}, "search": {search}}.Encode()
	case "get", "delete", "timeline", "subscriptions":
		if id == "" {
			return nil, errors.New("contact required")
		}
		p += "/contacts/" + id
		switch op {
		case "delete":
			method = "DELETE"
		case "timeline", "subscriptions":
			p += "/" + op
		}
	case "upsert":
		p += "/contacts"
		method = "POST"
	case "lists":
		p += "/lists"
	case "save-list":
		p += "/lists"
		method = "POST"
		if id != "" {
			p += "/" + id
			method = "PUT"
		}
	case "delete-list":
		if id == "" {
			return nil, errors.New("list required")
		}
		p += "/lists/" + id
		method = "DELETE"
	case "subscribe":
		if id == "" || list == "" {
			return nil, errors.New("contact and list required")
		}
		p += "/contacts/" + id + "/subscriptions/" + list
		method = "PUT"
	default:
		return nil, errors.New("invalid contact operation")
	}
	return c.request(ctx, method, p, "", body, true)
}
