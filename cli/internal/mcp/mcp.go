// Package mcp serves anvil's commands to an agent over the Model Context Protocol on stdio.
// Each registered command becomes one tool. A read command runs straight away. A command that
// changes state runs only when the tool call sets confirm=true. Without it the tool answers the
// command's own confirmation prompt with "no", so what comes back is that command's dry-run
// preview, and the agent can show the operator what would happen and ask before it runs.
//
// The transport is newline-delimited JSON-RPC 2.0, the MCP stdio framing: one message per line
// on stdin, one response per line on stdout. Standard library only, like the rest of anvil.
package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/memetics19/anvil/cli/internal/app"
)

func init() {
	app.Register(app.Command{
		Name:    "mcp",
		Summary: "serve anvil's commands to an agent over MCP (stdio)",
		Usage:   usage,
		Run:     cmdMCP,
		Order:   80,
	})
}

const usage = `usage: anvil mcp [--http <address>]

Serves anvil's commands over the Model Context Protocol, so an agent can run them as tools. One
tool per command, named anvil_<command>. A command that changes state runs only when the tool
call sets confirm=true. Without it the tool returns that command's dry-run preview instead of
running it.

By default it speaks on stdin and stdout, which an agent launches as a local server. With
--http it serves over HTTP instead (POST a JSON-RPC message, get one back), so it can run as a
separate service an agent reaches by URL. Tool calls are serialised: one runs at a time.

--only <a,b,c> exposes only those commands as tools and refuses the rest, so a deployment can
keep, say, hardware provisioning away from the agent.

  anvil mcp                                    # stdio, every command
  anvil mcp --http :8099                       # HTTP on all interfaces, port 8099
  anvil mcp --http :8099 --only media,status   # HTTP, only these two commands
`

// Read commands run with no confirmation. Everything else changes state and is confirm-gated.
var readOnly = map[string]bool{
	"status": true, "services": true, "doctor": true, "drift": true,
	"check": true, "test": true, "version": true,
}

// media is one command with read and write subcommands. These change state.
var mediaWrite = map[string]bool{"get": true, "delete": true, "unstick": true}

// Commands never exposed as tools.
var hidden = map[string]bool{"mcp": true, "help": true, "completion": true}

// allowed, when set by --only, is the allow-list of commands the server exposes. nil exposes
// every command. The deployment uses it to keep, say, hardware provisioning away from the
// agent: anvil mcp --only media,status,doctor,drift,reboot,upgrade,rotate.
var allowed map[string]bool

func toolAllowed(name string) bool {
	if hidden[name] {
		return false
	}
	return allowed == nil || allowed[name]
}

func parseOnly(s string) map[string]bool {
	m := map[string]bool{}
	for _, name := range strings.Split(s, ",") {
		if name = strings.TrimSpace(name); name != "" {
			m[name] = true
		}
	}
	return m
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func cmdMCP(a *app.App, args []string) int {
	var httpAddr string
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "-h" || args[i] == "--help":
			fmt.Fprint(a.Stdout, usage)
			return 0
		case args[i] == "--http":
			if i+1 >= len(args) {
				fmt.Fprint(a.Stderr, "anvil: mcp: --http needs an address, for example --http :8099\n")
				return 2
			}
			httpAddr = args[i+1]
			i++
		case strings.HasPrefix(args[i], "--http="):
			httpAddr = strings.TrimPrefix(args[i], "--http=")
		case args[i] == "--only":
			if i+1 >= len(args) {
				fmt.Fprint(a.Stderr, "anvil: mcp: --only needs a comma-separated list of commands\n")
				return 2
			}
			allowed = parseOnly(args[i+1])
			i++
		case strings.HasPrefix(args[i], "--only="):
			allowed = parseOnly(strings.TrimPrefix(args[i], "--only="))
		default:
			fmt.Fprintf(a.Stderr, "anvil: mcp: unknown option %q\n", args[i])
			return 2
		}
	}
	if httpAddr != "" {
		return serveHTTP(a, httpAddr)
	}
	sc := bufio.NewScanner(a.Stdin)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			writeResp(a.Stdout, rpcResponse{JSONRPC: "2.0", Error: &rpcError{Code: -32700, Message: "parse error"}})
			continue
		}
		resp, notify := handle(a, req)
		if notify {
			continue
		}
		writeResp(a.Stdout, resp)
	}
	return 0
}

func handle(a *app.App, req rpcRequest) (rpcResponse, bool) {
	switch req.Method {
	case "initialize":
		return ok(req.ID, map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "anvil", "version": app.Version},
		}), false
	case "notifications/initialized":
		return rpcResponse{}, true
	case "ping":
		return ok(req.ID, map[string]any{}), false
	case "tools/list":
		return ok(req.ID, map[string]any{"tools": toolList()}), false
	case "tools/call":
		return callTool(a, req)
	default:
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32601, Message: "method not found: " + req.Method}}, false
	}
}

func toolList() []map[string]any {
	var tools []map[string]any
	for _, c := range app.Commands() {
		if !toolAllowed(c.Name) {
			continue
		}
		desc := c.Summary
		if !readOnly[c.Name] {
			desc += ". Changes state: pass confirm=true to run it, otherwise a dry-run preview comes back."
		}
		tools = append(tools, map[string]any{
			"name":        "anvil_" + strings.ReplaceAll(c.Name, "-", "_"),
			"description": desc,
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"args": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "arguments and subcommand, e.g. media delete: [\"delete\",\"The Movie\"]",
					},
					"confirm": map[string]any{
						"type":        "boolean",
						"description": "true to actually run a command that changes state",
					},
				},
			},
		})
	}
	return tools
}

func callTool(a *app.App, req rpcRequest) (rpcResponse, bool) {
	var p struct {
		Name      string `json:"name"`
		Arguments struct {
			Args    []string `json:"args"`
			Confirm bool     `json:"confirm"`
		} `json:"arguments"`
	}
	if err := json.Unmarshal(req.Params, &p); err != nil {
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32602, Message: "bad params"}}, false
	}
	name := strings.ReplaceAll(strings.TrimPrefix(p.Name, "anvil_"), "_", "-")
	c, found := app.FindCommand(name)
	if !found || !toolAllowed(name) {
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32602, Message: "unknown or unavailable tool: " + p.Name}}, false
	}
	if isWrite(name, p.Arguments.Args) && !p.Arguments.Confirm {
		out := runCommand(a, c, p.Arguments.Args, "n\n")
		text := "PREVIEW ONLY: this command changes state and was NOT run. " +
			"To execute, call again with confirm=true.\n\n" + out
		return toolText(req.ID, text), false
	}
	answer := ""
	if isWrite(name, p.Arguments.Args) {
		answer = strings.Repeat("y\n", 12)
	}
	return toolText(req.ID, runCommand(a, c, p.Arguments.Args, answer)), false
}

func isWrite(name string, args []string) bool {
	if name == "media" {
		return len(args) > 0 && mediaWrite[args[0]]
	}
	return !readOnly[name]
}

// runCommand runs a command with its output captured and a canned answer on its stdin, so the
// agent gets the text back and any confirmation prompt is answered without a terminal.
func runCommand(parent *app.App, c app.Command, args []string, stdinAnswer string) string {
	var buf strings.Builder
	sub := &app.App{
		Stdout:  &buf,
		Stderr:  &buf,
		Stdin:   bufio.NewReader(strings.NewReader(stdinAnswer)),
		Getenv:  parent.Getenv,
		Cwd:     parent.Cwd,
		Env:     parent.Env,
		TTY:     false,
		NoColor: true,
	}
	code := c.Run(sub, args)
	if code != 0 {
		fmt.Fprintf(&buf, "\n(exit code %d)\n", code)
	}
	out := buf.String()
	if strings.TrimSpace(out) == "" {
		out = fmt.Sprintf("(no output, exit code %d)\n", code)
	}
	return out
}

func ok(id json.RawMessage, result any) rpcResponse {
	return rpcResponse{JSONRPC: "2.0", ID: id, Result: result}
}

func toolText(id json.RawMessage, text string) rpcResponse {
	return ok(id, map[string]any{
		"content": []map[string]any{{"type": "text", "text": text}},
		"isError": false,
	})
}

func writeResp(w io.Writer, r rpcResponse) {
	b, err := json.Marshal(r)
	if err != nil {
		return
	}
	w.Write(b)
	io.WriteString(w, "\n")
}
