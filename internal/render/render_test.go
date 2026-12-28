package render

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestStatusFormats(t *testing.T) {
	raw := json.RawMessage(`{"live":{"http_status":200,"ok":true},"ready":{"http_status":503,"ok":false}}`)
	var out bytes.Buffer
	if Status(&out, raw, "table") != 0 || !strings.Contains(out.String(), "LIVE") ||
		!strings.Contains(out.String(), "READY") || !strings.Contains(out.String(), "FAILED") ||
		!strings.Contains(out.String(), "503") || strings.Contains(out.String(), "{") {
		t.Fatal(out.String())
	}
	out.Reset()
	if Status(&out, raw, "json") != 0 || !json.Valid(out.Bytes()) {
		t.Fatal(out.String())
	}
}

func TestValuesAndTerminalSafety(t *testing.T) {
	var out bytes.Buffer
	data := json.RawMessage(`[{"name":"Prod","state":"active"},{"name":"Test","state":"bad\u001b[31m"}]`)
	if Value(&out, data, "table") != 0 || !strings.Contains(out.String(), "NAME") ||
		!strings.Contains(out.String(), "Prod") || strings.Contains(out.String(), "\x1b") {
		t.Fatal(out.String())
	}
	out.Reset()
	if Value(&out, data, "json") != 0 || !json.Valid(out.Bytes()) {
		t.Fatal(out.String())
	}
	out.Reset()
	if Value(&out, json.RawMessage(`[]`), "table") != 0 || !strings.Contains(out.String(), "No results") {
		t.Fatal(out.String())
	}
}
