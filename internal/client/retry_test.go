package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRetryMessagePath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/tenants/"+tenant+"/workspaces/"+workspace+"/messages/"+message+"/retry" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"` + message + `","status":"queued"}`))
	}))
	defer srv.Close()
	c, err := New(Config{URL: srv.URL, Tenant: tenant, Workspace: workspace, Token: "test-token"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.RetryMessage(context.Background(), message); err != nil {
		t.Fatal(err)
	}
}
