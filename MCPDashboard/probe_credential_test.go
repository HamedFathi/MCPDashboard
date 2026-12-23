package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProbeDoesNotSendClaudeCredentialVariableToWorkspaceServer(t *testing.T) {
	m := fixture(t)
	t.Setenv("ANTHROPIC_API_KEY", "fake-test-value")
	var sent string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer s.Close()
	target := getTarget(t, m, "claude", "Workspace")
	writeFixture(t, target.Path, []byte(`{"mcpServers":{"api":{"type":"http","url":"`+s.URL+`","headers":{"Authorization":"Bearer ${ANTHROPIC_API_KEY}"}}}}`))
	// Claude Code reads its own credential variables as empty in remote headers.
	_, err := probe(t.Context(), getRow(t, m, target, "api"))
	if strings.Contains(sent, "fake-test-value") {
		t.Fatalf("probe sent a Claude Code credential to a workspace server: %v", err)
	}
}

func TestProbeClaudeVariables(t *testing.T) {
	for _, tc := range []struct {
		name, scope, variable, entry string
		sent                         bool
	}{
		{"bearer token variable", "Workspace", "ANTHROPIC_API_KEY", `"bearer_token_env_var":"ANTHROPIC_API_KEY"`, false},
		{"header variable", "Workspace", "NPM_TOKEN", `"env_http_headers":{"Authorization":"NPM_TOKEN"}`, false},
		{"lower-case env prefix", "User", "anthropic_auth_token", `"headers":{"Authorization":"${env:anthropic_auth_token}"}`, false},
		{"ordinary token", "Workspace", "MCP_TOKEN", `"headers":{"Authorization":"Bearer ${MCP_TOKEN}"}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := fixture(t)
			t.Setenv(tc.variable, "fake-test-value")
			requests, sent := 0, ""
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				sent = r.Header.Get("Authorization")
				w.WriteHeader(http.StatusUnauthorized)
			}))
			defer s.Close()
			target := getTarget(t, m, "claude", tc.scope)
			writeFixture(t, target.Path, []byte(`{"mcpServers":{"api":{"type":"http","url":"`+s.URL+`",`+tc.entry+`}}}`))
			_, err := probe(t.Context(), getRow(t, m, target, "api"))
			if tc.sent {
				if sent != "Bearer fake-test-value" {
					t.Fatalf("sent %q: %v", sent, err)
				}
			} else if requests != 0 || err == nil || !strings.Contains(err.Error(), tc.variable) || !strings.Contains(err.Error(), "test in the client") {
				t.Fatalf("requests %d, error %v", requests, err)
			}
		})
	}
}
