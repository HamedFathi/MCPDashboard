package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProbeSendsConfiguredHostHeader(t *testing.T) {
	var host string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host = r.Host
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2025-11-25"}}`)
	}))
	defer s.Close()
	r := Registration{Transport: "http", entry: object{"url": s.URL, "http_headers": object{"Host": "mcp.example.test"}}}
	if _, err := probe(t.Context(), r); err != nil {
		t.Fatal(err)
	}
	if host != "mcp.example.test" {
		t.Fatal("probe did not send the configured Host header")
	}
}

func TestProbeHostFollowsURLUnlessConfigured(t *testing.T) {
	var host string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host = r.Host
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2025-11-25"}}`)
	}))
	defer s.Close()
	for _, tc := range []struct {
		headers object
		want    string
	}{
		{object{"host": "mcp.example.test"}, "mcp.example.test"},
		{object{"X-Team": "tools"}, strings.TrimPrefix(s.URL, "http://")},
	} {
		if _, err := probe(t.Context(), Registration{Transport: "http", entry: object{"url": s.URL, "headers": tc.headers}}); err != nil {
			t.Fatal(err)
		}
		if host != tc.want {
			t.Errorf("headers %v: server received Host %q, want %q", tc.headers, host, tc.want)
		}
	}
}
