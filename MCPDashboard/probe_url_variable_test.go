package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestProbeDoesNotSendUnexpandedURLVariable(t *testing.T) {
	m := fixture(t)
	t.Setenv("PROBE_KEY", "my-secret")
	var sent string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent = r.URL.Query().Get("key")
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer s.Close()
	target := getTarget(t, m, "claude", "Workspace")
	writeFixture(t, target.Path, []byte(`{"mcpServers":{"api":{"type":"http","url":"`+s.URL+`/mcp?key=${PROBE_KEY}"}}}`))
	// Expanding the variable or declining to test are both valid.
	_, err := probe(t.Context(), getRow(t, m, target, "api"))
	if sent == "${PROBE_KEY}" {
		t.Fatalf("probe sent the variable reference instead of its value: %v", err)
	}
}

func TestProbeDeclinesURLVariableWithoutContactingServer(t *testing.T) {
	t.Setenv("PROBE_KEY", "my-secret")
	var contacted atomic.Bool
	s := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		contacted.Store(true)
	}))
	defer s.Close()
	for _, entry := range []object{
		{"url": s.URL + "/${PROBE_KEY}/mcp"},
		{"url": s.URL + "/mcp?key=${env:PROBE_KEY}"},
		{"url": s.URL + "/mcp?key=${PROBE_KEY:-fallback}"},
		{"url": "https://${PROBE_KEY}/mcp"},
		{"httpUrl": s.URL + "/mcp?key=${PROBE_KEY}"},
	} {
		_, err := probe(t.Context(), Registration{Transport: "http", entry: entry})
		if err == nil || !strings.Contains(err.Error(), "client-specific variable; test in the client") {
			t.Errorf("%v: got %v", entry, err)
		}
	}
	if contacted.Load() {
		t.Error("a URL with a variable was sent to the server")
	}
}
