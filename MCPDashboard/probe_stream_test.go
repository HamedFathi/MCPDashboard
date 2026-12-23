package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProbeAcceptsInitializeResponseAfterServerPingWithSameID(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"ping\"}\n\n")
		fmt.Fprint(w, "data: {\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"protocolVersion\":\"2025-11-25\"}}\n\n")
	}))
	defer s.Close()
	if _, err := probe(t.Context(), Registration{Transport: "http", entry: object{"url": s.URL}}); err != nil {
		t.Fatalf("server ping was mistaken for the initialize response: %v", err)
	}
}
