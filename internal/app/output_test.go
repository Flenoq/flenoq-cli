package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStatusOutputSelection(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	t.Setenv("FLENOQ_API_URL", server.URL)
	t.Setenv("FLENOQ_API_KEY", "test")
	t.Setenv("FLENOQ_TENANT_ID", "")
	t.Setenv("FLENOQ_WORKSPACE_ID", "")
	t.Setenv("FLENOQ_CA_FILE", "")
	for _, tc := range []struct {
		args []string
		json bool
	}{
		{[]string{"status"}, false},
		{[]string{"-o", "json", "status"}, true},
	} {
		var out, errs bytes.Buffer
		if code := Run(tc.args, strings.NewReader(""), &out, &errs); code != 0 {
			t.Fatalf("code %d: %s", code, errs.String())
		}
		if tc.json != json.Valid(out.Bytes()) {
			t.Fatalf("unexpected output: %s", out.String())
		}
		if !tc.json && (!strings.Contains(out.String(), "LIVE") || !strings.Contains(out.String(), "READY")) {
			t.Fatal(out.String())
		}
	}
}
