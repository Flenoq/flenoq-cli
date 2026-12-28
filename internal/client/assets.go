package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func (c *Client) Assets(ctx context.Context, op, id, name, folder string) (json.RawMessage, error) {
	p, e := c.path()
	if e != nil {
		return nil, e
	}
	p += "/assets"
	if id != "" {
		if !uuid.MatchString(id) {
			return nil, errors.New("invalid asset UUID")
		}
		p += "/" + id
	}
	switch op {
	case "list":
		if id != "" {
			return nil, errors.New("invalid request")
		}
		return c.request(ctx, "GET", p, "", nil, true)
	case "url":
		if id == "" {
			return nil, errors.New("asset UUID required")
		}
		return c.request(ctx, "GET", p+"/url", "", nil, true)
	case "move":
		if id == "" {
			return nil, errors.New("asset UUID required")
		}
		return c.request(ctx, "PATCH", p, "", map[string]string{"name": name, "folder": folder}, true)
	case "delete":
		if id == "" {
			return nil, errors.New("asset UUID required")
		}
		return c.request(ctx, "DELETE", p, "", nil, true)
	}
	return nil, errors.New("invalid asset operation")
}
func (c *Client) UploadAsset(ctx context.Context, name, folder string, data []byte) (json.RawMessage, error) {
	p, e := c.path()
	if e != nil {
		return nil, e
	}
	if len(data) == 0 || len(data) > 10<<20 {
		return nil, errors.New("invalid asset size")
	}
	q := url.Values{"name": {name}, "folder": {folder}}
	req, e := http.NewRequestWithContext(ctx, "POST", c.base+p+"/assets?"+q.Encode(), bytes.NewReader(data))
	if e != nil {
		return nil, e
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/octet-stream")
	res, e := c.http.Do(req)
	if e != nil {
		return nil, errors.New("API connection failed")
	}
	defer res.Body.Close()
	if res.StatusCode != 201 {
		return nil, fmt.Errorf("API returned HTTP %d", res.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, 65537))
	if e != nil || len(b) > 65536 || !json.Valid(b) {
		return nil, errors.New("invalid API response")
	}
	return b, nil
}
