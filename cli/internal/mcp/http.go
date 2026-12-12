package mcp

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/memetics19/anvil/cli/internal/app"
)

// serveHTTP serves the MCP over HTTP so the server can run as a separate service an agent
// reaches by URL. A client POSTs one JSON-RPC message and gets one back (the Streamable HTTP
// transport without the optional server-to-client stream). A bare GET is a liveness check.
func serveHTTP(a *app.App, addr string) int {
	mux := http.NewServeMux()
	mux.HandleFunc("/", httpHandler(a))
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	fmt.Fprintf(a.Stderr, "anvil mcp: serving HTTP on %s\n", addr)
	if err := srv.ListenAndServe(); err != nil {
		fmt.Fprintf(a.Stderr, "anvil mcp: %v\n", err)
		return 1
	}
	return 0
}

// httpHandler is the request handler, split out so it can be tested. Tool calls run one at a
// time: each may converge the lab, so they must not overlap.
func httpHandler(a *app.App) http.HandlerFunc {
	var mu sync.Mutex
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "text/plain")
			io.WriteString(w, "anvil mcp\n")
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "GET, POST")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 16*1024*1024))
		if err != nil {
			http.Error(w, "read error", http.StatusBadRequest)
			return
		}
		var req rpcRequest
		if err := json.Unmarshal(body, &req); err != nil {
			w.Header().Set("Content-Type", "application/json")
			writeResp(w, rpcResponse{JSONRPC: "2.0", Error: &rpcError{Code: -32700, Message: "parse error"}})
			return
		}
		mu.Lock()
		resp, notify := handle(a, req)
		mu.Unlock()
		if notify {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		writeResp(w, resp)
	}
}
