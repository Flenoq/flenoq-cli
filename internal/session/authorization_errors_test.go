package session

import (
	"context"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAuthorizeReportsTLSFailure(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer server.Close()
	t.Setenv("FLENOQ_CA_FILE", "")
	s, err := newLocalSession(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer s.http.CloseIdleConnections()
	_, err = s.authorize(context.Background(), "messages:read", "", "", nil)
	if err == nil || !strings.Contains(err.Error(), "FLENOQ_CA_FILE") {
		t.Fatalf("expected TLS guidance, got %v", err)
	}
}

func TestAuthorizeReportsStatusWithoutResponseBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "sensitive response", http.StatusBadRequest)
	}))
	defer server.Close()
	s := &localSession{base: server.URL, http: server.Client()}
	// call needs a cookie jar for CSRF handling.
	var err error
	s.jar, err = cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.authorize(context.Background(), "messages:read", "", "", nil)
	if err == nil || !strings.Contains(err.Error(), "HTTP 400") || strings.Contains(err.Error(), "sensitive") {
		t.Fatalf("unexpected error: %v", err)
	}
}
