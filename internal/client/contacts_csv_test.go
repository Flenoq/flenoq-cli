package client

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestContactImportProgress(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test" {
			t.Error("missing authorization")
		}
		if r.URL.Query().Get("validate_only") == "true" {
			fmt.Fprint(w, `{"total":1,"valid":1,"imported":0,"duplicates":0,"errors":[]}`)
			return
		}
		if r.URL.Query().Get("progress") != "true" {
			t.Error("missing progress option")
		}
		fmt.Fprintln(w, `{"type":"progress","processed":1,"total":1}`)
		fmt.Fprintln(w, `{"type":"result","report":{"total":1,"valid":1,"imported":1,"duplicates":0,"errors":[]}}`)
	}))
	defer srv.Close()
	id := "00000000-0000-0000-0000-000000000001"
	c, err := New(Config{URL: srv.URL, Tenant: id, Workspace: id, Token: "test"})
	if err != nil {
		t.Fatal(err)
	}
	data := []byte("email,profile_json\na@example.com,{}\n")
	if _, err = c.ImportContactsWithProgress(context.Background(), data, true, nil); err != nil {
		t.Fatal(err)
	}
	calls := 0
	report, err := c.ImportContactsWithProgress(context.Background(), data, false, func(done, total int) {
		calls++
		if done != 1 || total != 1 {
			t.Error(done, total)
		}
	})
	if err != nil || calls != 1 || len(report) == 0 {
		t.Fatal(string(report), calls, err)
	}
}

func TestContactImportIncompleteProgress(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, `{"type":"progress","processed":1,"total":2}`)
	}))
	defer srv.Close()
	id := "00000000-0000-0000-0000-000000000001"
	c, err := New(Config{URL: srv.URL, Tenant: id, Workspace: id})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.ImportContactsWithProgress(context.Background(), []byte("csv"), false, func(int, int) {}); err == nil {
		t.Fatal("accepted incomplete response")
	}
}
