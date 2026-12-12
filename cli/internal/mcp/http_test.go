package mcp

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/memetics19/anvil/cli/internal/app"
)

func post(t *testing.T, h http.HandlerFunc, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	w := httptest.NewRecorder()
	h(w, req)
	return w
}

func TestHTTPInitializeAndCall(t *testing.T) {
	a := &app.App{Stdout: io.Discard, Stderr: io.Discard, Getenv: func(string) string { return "" }}
	h := httpHandler(a)

	w := post(t, h, `{"jsonrpc":"2.0","id":1,"method":"initialize"}`)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"serverInfo"`) {
		t.Fatalf("initialize: code %d body %s", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("content-type = %q", ct)
	}

	// A read tool returns content, no confirm needed.
	w = post(t, h, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"anvil_version","arguments":{}}}`)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"content"`) {
		t.Fatalf("version call: code %d body %s", w.Code, w.Body.String())
	}

	// A notification gets 202 and no body.
	w = post(t, h, `{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	if w.Code != http.StatusAccepted {
		t.Errorf("notification: code %d, want 202", w.Code)
	}
}

func TestHTTPGetIsLiveness(t *testing.T) {
	a := &app.App{Stdout: io.Discard, Stderr: io.Discard, Getenv: func(string) string { return "" }}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	httpHandler(a)(w, req)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "anvil mcp") {
		t.Fatalf("GET liveness: code %d body %s", w.Code, w.Body.String())
	}
}

func TestHTTPBadJSON(t *testing.T) {
	a := &app.App{Stdout: io.Discard, Stderr: io.Discard, Getenv: func(string) string { return "" }}
	w := post(t, httpHandler(a), `not json`)
	if !strings.Contains(w.Body.String(), "parse error") {
		t.Fatalf("bad json: %s", w.Body.String())
	}
}
