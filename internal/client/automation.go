package client

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
)

// Automation uses only fixed public API paths; identifiers cannot escape the workspace.
func (c *Client) Automation(ctx context.Context, op, flow, run, cursor string, body json.RawMessage) (json.RawMessage, error) {
	p, e := c.path()
	if e != nil {
		return nil, e
	}
	p += "/automations"
	if flow != "" {
		if !uuid.MatchString(flow) {
			return nil, errors.New("invalid flow UUID")
		}
		p += "/" + flow
	}
	if run != "" && !uuid.MatchString(run) {
		return nil, errors.New("invalid run UUID")
	}
	method := "GET"
	switch op {
	case "list":
		if flow != "" || run != "" || body != nil {
			return nil, errors.New("invalid request")
		}
		if cursor != "" {
			p += "?" + url.Values{"cursor": {cursor}}.Encode()
		}
	case "get":
		if flow == "" || run != "" {
			return nil, errors.New("flow UUID required")
		}
	case "reply":
		if flow != "" || run != "" || body == nil {
			return nil, errors.New("reply required")
		}
		method = "POST"
		p += "/replies"
	case "create":
		if flow != "" || run != "" || body == nil {
			return nil, errors.New("definition required")
		}
		method = "POST"
	case "update":
		if flow == "" || run != "" || body == nil {
			return nil, errors.New("flow UUID and definition required")
		}
		method = "PUT"
	case "pause", "resume":
		if flow == "" || run != "" {
			return nil, errors.New("flow UUID required")
		}
		method = "POST"
		p += "/" + op
	case "runs":
		if flow == "" || run != "" {
			return nil, errors.New("flow UUID required")
		}
		p += "/runs"
	case "run":
		if flow == "" || run == "" {
			return nil, errors.New("flow and run UUIDs required")
		}
		p += "/runs/" + run
	case "cancel":
		if flow == "" || run == "" {
			return nil, errors.New("flow and run UUIDs required")
		}
		method = "POST"
		p += "/runs/" + run + "/cancel"
	default:
		return nil, errors.New("invalid automation operation")
	}
	var data any
	if body != nil {
		data = body
	}
	return c.request(ctx, method, p, "", data, true)
}
func (c *Client) WebAnalytics(ctx context.Context, op, id string, q url.Values, body json.RawMessage) (json.RawMessage, error) {
	p, e := c.path()
	if e != nil {
		return nil, e
	}
	p += "/web-analytics"
	method := "GET"
	switch op {
	case "settings", "annotations":
		p += "/" + op
	case "set-settings":
		method = "PUT"
		p += "/settings"
		if body == nil {
			return nil, errors.New("settings required")
		}
	case "report":
		p += "/report"
		allowed := url.Values{}
		for _, k := range []string{"from", "to", "group", "campaign"} {
			if v := q.Get(k); v != "" {
				allowed.Set(k, v)
			}
		}
		if len(allowed) > 0 {
			p += "?" + allowed.Encode()
		}
	case "add-annotation":
		method = "POST"
		p += "/annotations"
		if body == nil {
			return nil, errors.New("annotation required")
		}
	case "delete-annotation":
		if !uuid.MatchString(id) {
			return nil, errors.New("invalid annotation UUID")
		}
		method = "DELETE"
		p += "/annotations/" + id
	case "record":
		method = "POST"
		p += "/events"
		if body == nil {
			return nil, errors.New("event required")
		}
	case "identify":
		method = "POST"
		p += "/identify"
		if body == nil {
			return nil, errors.New("contact required")
		}
	default:
		return nil, errors.New("invalid analytics operation")
	}
	var data any
	if body != nil {
		data = body
	}
	return c.request(ctx, method, p, "", data, true)
}
