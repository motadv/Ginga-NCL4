package main

import (
	"log/slog"
	"net/http"
	"net/http/pprof"
)

const traceAddr = ":6060"

// traceHandler uses its own mux, as importing net/http/pprof also fills http.DefaultServeMux.
func traceHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	return mux
}

func serveTrace() {
	go func() {
		if err := http.ListenAndServe(traceAddr, traceHandler()); err != nil {
			slog.Error("The trace endpoint stopped", "addr", traceAddr, "err", err)
		}
	}()
}
