package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"
)

func (c *Client) ImportContacts(ctx context.Context, data []byte) (json.RawMessage, error) {
	return c.ImportContactsWithProgress(ctx, data, false, nil)
}

func (c *Client) ImportContactsWithProgress(ctx context.Context, data []byte, validate bool, progress func(int, int)) (json.RawMessage, error) {
	return c.ImportContactsWithKey(ctx, data, validate, "", progress)
}

func (c *Client) ImportContactsWithKey(ctx context.Context, data []byte, validate bool, key string, progress func(int, int)) (json.RawMessage, error) {
	p, e := c.path()
	if e != nil {
		return nil, e
	}
	if len(data) > 1<<20 {
		return nil, errors.New("CSV exceeds limit")
	}
	endpoint := c.base + p + "/contacts/import"
	if validate {
		endpoint += "?validate_only=true"
	} else if progress != nil {
		endpoint += "?progress=true"
	}
	req, e := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(data))
	if e != nil {
		return nil, e
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "text/csv")
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	// A bounded batch can take longer than a normal API request.
	h := *c.http
	h.Timeout = 5 * time.Minute
	res, e := h.Do(req)
	if e != nil {
		return nil, errors.New("API connection failed")
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusConflict {
		return nil, errors.New("CSV import key conflicts with a different payload")
	}
	if res.StatusCode != 200 {
		return nil, errors.New("CSV import failed")
	}
	if !validate && progress != nil {
		dec := json.NewDecoder(io.LimitReader(res.Body, 2<<20))
		for {
			var event struct {
				Type      string          `json:"type"`
				Processed int             `json:"processed"`
				Total     int             `json:"total"`
				Report    json.RawMessage `json:"report"`
			}
			if dec.Decode(&event) != nil {
				return nil, errors.New("incomplete CSV import response")
			}
			switch event.Type {
			case "progress":
				progress(event.Processed, event.Total)
			case "result":
				if !json.Valid(event.Report) {
					return nil, errors.New("invalid API response")
				}
				return event.Report, nil
			default:
				return nil, errors.New("invalid API response")
			}
		}
	}
	raw, e := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if e != nil || !json.Valid(raw) {
		return nil, errors.New("invalid API response")
	}
	return raw, nil
}
func (c *Client) ExportContacts(ctx context.Context, out io.Writer) error {
	p, e := c.path()
	if e != nil {
		return e
	}
	req, e := http.NewRequestWithContext(ctx, "GET", c.base+p+"/contacts/export", nil)
	if e != nil {
		return e
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	res, e := c.http.Do(req)
	if e != nil {
		return errors.New("API connection failed")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return errors.New("CSV export failed")
	}
	_, e = io.Copy(out, res.Body)
	return e
}
