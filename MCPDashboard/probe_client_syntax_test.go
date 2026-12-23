package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProbeDoesNotExpandVariablesTheClientSendsLiterally(t *testing.T) {
	for _, test := range []struct{ id, format string }{
		{"codex", "[mcp_servers.api]\nurl = %q\nhttp_headers = { X-Key = \"${PROBE_TOKEN}\" }\n"},
		{"vscode", `{"servers":{"api":{"type":"http","url":%q,"headers":{"X-Key":"${PROBE_TOKEN}"}}}}`},
	} {
		t.Run(test.id, func(t *testing.T) {
			m := fixture(t)
			t.Setenv("PROBE_TOKEN", "my-secret")
			var sent string
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				sent = r.Header.Get("X-Key")
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, `{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2025-11-25"}}`)
			}))
			defer s.Close()
			target := getTarget(t, m, test.id, "User")
			writeFixture(t, target.Path, fmt.Appendf(nil, test.format, s.URL))
			_, err := probe(t.Context(), getRow(t, m, target, "api"))
			if sent == "my-secret" {
				t.Fatalf("probe expanded a reference that %s does not expand; probe error = %v", target.Label, err)
			}
		})
	}
}

func TestProbeHeadersFollowClientVariableSyntax(t *testing.T) {
	t.Setenv("PROBE_TOKEN", "my-secret")
	m := fixture(t)
	for _, test := range []struct {
		id, key, value string
		expands        bool
	}{
		{"codex", "env_http_headers", "PROBE_TOKEN", true},
		{"codex", "http_headers", "${PROBE_TOKEN}", false},
		{"codex", "http_headers", "${env:PROBE_TOKEN}", false},
		{"vscode", "headers", "${env:PROBE_TOKEN}", true},
		{"vscode", "headers", "${PROBE_TOKEN}", false},
		{"cursor", "headers", "${env:PROBE_TOKEN}", true},
		{"cursor", "headers", "${PROBE_TOKEN}", false},
		{"claude", "headers", "${PROBE_TOKEN}", true},
		{"claude", "headers", "${env:PROBE_TOKEN}", false},
		{"gemini", "headers", "${PROBE_TOKEN}", true},
		{"gemini", "headers", "${env:PROBE_TOKEN}", false},
	} {
		t.Run(test.id+" "+test.key+" "+test.value, func(t *testing.T) {
			r := Registration{Target: getTarget(t, m, test.id, "User"), entry: object{test.key: object{"X-Key": test.value}}}
			h, err := probeHeaders(r)
			if test.expands {
				if err != nil || h.Get("X-Key") != "my-secret" {
					t.Fatalf("headers %v, error %v", h, err)
				}
			} else if h != nil || err == nil || err.Error() != "this header uses a client-specific variable; test in the client" {
				t.Fatalf("headers %v, error %v", h, err)
			}
		})
	}
}
