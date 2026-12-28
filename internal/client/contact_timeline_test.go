package client

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestContactTimelineCursor(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("cursor") != "opaque-token" || r.URL.Query().Get("limit") != "17" {
			t.Error("missing timeline filters")
		}
		w.Header().Set("X-Flenoq-Timeline-Next-Cursor", "next-token")
		fmt.Fprint(w, "[]")
	}))
	defer srv.Close()
	id := "00000000-0000-0000-0000-000000000001"
	c, err := New(Config{URL: srv.URL, Tenant: id, Workspace: id, Token: "test"})
	if err != nil {
		t.Fatal(err)
	}
	raw, next, err := c.ContactTimeline(context.Background(), id, "opaque-token", 17)
	if err != nil || string(raw) != "[]" || next != "next-token" {
		t.Fatal(string(raw), next, err)
	}
}
