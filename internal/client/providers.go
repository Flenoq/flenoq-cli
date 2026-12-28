package client

import (
	"context"
	"encoding/json"
	"errors"
)

type ProviderConfig struct {
	ConfigurationSet string `json:"configuration_set,omitempty"`
	Type             string `json:"type,omitempty"`
	Region           string `json:"region,omitempty"`
	Domain           string `json:"domain,omitempty"`
	Host             string `json:"host"`
	Port             int    `json:"port"`
	Username         string `json:"username"`
	From             string `json:"from"`
	TLS              string `json:"tls"`
	RatePerSecond    int    `json:"rate_per_second"`
}
type ProviderInput struct {
	Name string `json:"name"`
	ProviderConfig
	Password string `json:"password,omitempty"`
}

func (c *Client) providerPath(id string) (string, error) {
	p, e := c.path()
	if e != nil {
		return "", e
	}
	if id != "" && !uuid.MatchString(id) {
		return "", errors.New("invalid provider UUID")
	}
	p += "/providers"
	if id != "" {
		p += "/" + id
	}
	return p, nil
}
func (c *Client) ListProviders(ctx context.Context) (json.RawMessage, error) {
	p, e := c.providerPath("")
	if e != nil {
		return nil, e
	}
	return c.request(ctx, "GET", p, "", nil, true)
}
func (c *Client) GetProvider(ctx context.Context, id string) (json.RawMessage, error) {
	if id == "" {
		return nil, errors.New("provider UUID required")
	}
	p, e := c.providerPath(id)
	if e != nil {
		return nil, e
	}
	return c.request(ctx, "GET", p, "", nil, true)
}
func (c *Client) SaveProvider(ctx context.Context, id string, b ProviderInput) (json.RawMessage, error) {
	p, e := c.providerPath(id)
	if e != nil {
		return nil, e
	}
	method := "POST"
	if id != "" {
		method = "PUT"
	}
	return c.request(ctx, method, p, "", b, true)
}
func (c *Client) ProviderAction(ctx context.Context, id, action string) (json.RawMessage, error) {
	if id == "" {
		return nil, errors.New("provider UUID required")
	}
	p, e := c.providerPath(id)
	if e != nil {
		return nil, e
	}
	switch action {
	case "delete":
		return c.request(ctx, "DELETE", p, "", nil, true)
	case "test", "default":
		return c.request(ctx, "POST", p+"/"+action, "", nil, true)
	default:
		return nil, errors.New("invalid provider action")
	}
}

func (c *Client) ProviderPurpose(ctx context.Context, purpose, id string) (json.RawMessage, error) {
	p, e := c.path()
	if e != nil {
		return nil, e
	}
	if purpose == "" && id == "" {
		return c.request(ctx, "GET", p+"/provider-purposes", "", nil, true)
	}
	if (purpose != "transactional" && purpose != "marketing") || !uuid.MatchString(id) {
		return nil, errors.New("invalid provider purpose")
	}
	return c.request(ctx, "PUT", p+"/provider-purposes/"+purpose, "", map[string]string{"provider_id": id}, true)
}
func (c *Client) NativeEvents(ctx context.Context, id, op, key string) (json.RawMessage, error) {
	if id == "" {
		return nil, errors.New("provider UUID required")
	}
	p, e := c.providerPath(id)
	if e != nil {
		return nil, e
	}
	p += "/native-events"
	switch op {
	case "get":
		return c.request(ctx, "GET", p, "", nil, true)
	case "set":
		if key == "" {
			return nil, errors.New("verification key required")
		}
		return c.request(ctx, "PUT", p, "", map[string]string{"verification_key": key}, true)
	case "delete":
		return c.request(ctx, "DELETE", p, "", nil, true)
	}
	return nil, errors.New("invalid native events operation")
}
