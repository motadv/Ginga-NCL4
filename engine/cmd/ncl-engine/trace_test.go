package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTheTraceHandlerServesAnExecutionTrace(t *testing.T) {
	server := httptest.NewServer(traceHandler())
	defer server.Close()
	res, err := http.Get(server.URL + "/debug/pprof/trace?seconds=0.05")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK || !bytes.HasPrefix(body, []byte("go 1.")) {
		t.Fatalf("trace endpoint answered %d with %q…, want 200 and a Go execution trace", res.StatusCode, body[:min(len(body), 16)])
	}
}

func TestTheTraceHandlerServesNothingElse(t *testing.T) {
	server := httptest.NewServer(traceHandler())
	defer server.Close()
	res, err := http.Get(server.URL + "/debug/pprof/cmdline")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("/debug/pprof/cmdline answered %d, want 404", res.StatusCode)
	}
}
