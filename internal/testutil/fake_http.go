// File: internal/testutil/fake_http.go
// Created: 2026-06-20
// Description: Helpers for spinning up an httptest.Server with a fixed handler.

// Package testutil provides reusable test fixtures and helpers.
package testutil

import (
	"net/http"
	"net/http/httptest"
)

type testContext interface {
	Helper()
	Cleanup(func())
}

// FakeServer starts an httptest.Server that responds to every request
// with the given status and body. The caller receives the server URL and
// is responsible for srv.Close() (or t.Cleanup(srv.Close)).
func FakeServer(t testContext, status int, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		if _, err := w.Write([]byte(body)); err != nil {
			// The client disconnected; there is no response left to send.
			return
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// FakeHandlerServer starts an httptest.Server with a caller-supplied
// handler. Useful when the test needs to inspect request headers, query
// params, or return different responses per path.
func FakeHandlerServer(t testContext, h http.Handler) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv
}
