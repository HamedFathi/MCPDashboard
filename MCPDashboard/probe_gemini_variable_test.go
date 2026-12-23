package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProbeDoesNotSendUnexpandedGeminiVariable(t *testing.T) {
	m := fixture(t)
	t.Setenv("PROBE_TOKEN", "my-secret")
	var sent string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer s.Close()
	target := getTarget(t, m, "gemini", "User")
	writeFixture(t, target.Path, []byte(`{"mcpServers":{"api":{"httpUrl":"`+s.URL+`","headers":{"Authorization":"Bearer $PROBE_TOKEN"}}}}`))
	// Expanding the variable or declining to test are both valid.
	_, err := probe(t.Context(), getRow(t, m, target, "api"))
	if sent == "Bearer $PROBE_TOKEN" {
		t.Fatalf("probe sent the variable reference instead of its value: %v", err)
	}
}

func TestProbeDollarSignsFollowClient(t *testing.T) {
	t.Setenv("PROBE_TOKEN", "my-secret")
	m := fixture(t)
	requests, sent, query := 0, "", ""
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		sent, query = r.Header.Get("X-Key"), r.URL.RawQuery
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer s.Close()
	// An empty want means the probe declines before sending.
	for _, test := range []struct{ id, query, value, want string }{
		{"gemini", "", "$PROBE_TOKEN", "my-secret"},
		{"gemini", "", "Bearer $PROBE_TOKEN", "Bearer my-secret"},
		{"gemini", "", "key-$PROBE_TOKEN", ""},
		{"gemini", "", "$PROBE_TOKEN-$PROBE_TOKEN", ""},
		{"gemini", "", "cost $ 5$", "cost $ 5$"},
		{"gemini", "key=$PROBE_TOKEN", "x", ""},
		{"gemini", "$filter=a", "x", ""},
		{"gemini", "price=5$", "x", "x"},
		{"claude", "$filter=a", "$PROBE_TOKEN", "$PROBE_TOKEN"},
		{"codex", "$filter=a", "$PROBE_TOKEN", "$PROBE_TOKEN"},
		{"vscode", "$filter=a", "$PROBE_TOKEN", "$PROBE_TOKEN"},
	} {
		t.Run(test.id+" "+test.query+" "+test.value, func(t *testing.T) {
			requests, sent, query = 0, "", ""
			key := "headers"
			if test.id == "codex" {
				key = "http_headers"
			}
			r := Registration{Target: getTarget(t, m, test.id, "User"), Transport: "http", entry: object{"url": s.URL + "/mcp?" + test.query, key: object{"X-Key": test.value}}}
			_, err := probe(t.Context(), r)
			if test.want == "" {
				if requests != 0 || err == nil || !strings.Contains(err.Error(), "client-specific variable; test in the client") {
					t.Fatalf("requests %d, error %v", requests, err)
				}
			} else if sent != test.want || query != test.query {
				t.Fatalf("sent %q with query %q, error %v", sent, query, err)
			}
		})
	}
}
