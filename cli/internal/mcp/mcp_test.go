package mcp

import (
	"bufio"
	"strings"
	"testing"

	"github.com/memetics19/anvil/cli/internal/app"
)

func init() {
	// A fake command for the tests. It is not in readOnly, so the MCP treats it as a command
	// that changes state. It echoes the first line of its stdin (the canned confirm answer) and
	// its args, so a test can see both.
	app.Register(app.Command{
		Name:    "faketest",
		Summary: "test only",
		Order:   999,
		Run: func(a *app.App, args []string) int {
			line, _ := a.Stdin.ReadString('\n')
			a.Stdout.Write([]byte("answer=" + strings.TrimSpace(line) + " args=" + strings.Join(args, ",")))
			return 0
		},
	})
}

// drive feeds the JSON-RPC request lines to the server and returns everything it wrote.
func drive(reqs ...string) string {
	var out strings.Builder
	a := &app.App{
		Stdout: &out,
		Stderr: &out,
		Stdin:  bufio.NewReader(strings.NewReader(strings.Join(reqs, "\n") + "\n")),
		Getenv: func(string) string { return "" },
	}
	cmdMCP(a, nil)
	return out.String()
}

func TestInitializeAndList(t *testing.T) {
	out := drive(
		`{"jsonrpc":"2.0","id":1,"method":"initialize"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
	)
	// Only app's own commands (version) and this test's faketest are registered in this binary;
	// the other command packages are not imported here.
	for _, want := range []string{`"serverInfo"`, `"name":"anvil"`, `"anvil_faketest"`, `"anvil_version"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}
	// A read command must not advertise the confirm note; a write one must.
	if !strings.Contains(out, "pass confirm=true") {
		t.Fatalf("write command should mention confirm:\n%s", out)
	}
}

func TestWritePreviewThenConfirm(t *testing.T) {
	// No confirm: a preview, and the command sees "n" on its stdin so its own prompt aborts.
	out := drive(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"anvil_faketest","arguments":{"args":["a","b"],"confirm":false}}}`)
	if !strings.Contains(out, "PREVIEW ONLY") {
		t.Fatalf("expected preview:\n%s", out)
	}
	if !strings.Contains(out, "answer=n") || !strings.Contains(out, "args=a,b") {
		t.Fatalf("command did not get the n answer or args:\n%s", out)
	}
	// With confirm: it runs, and sees "y".
	out = drive(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"anvil_faketest","arguments":{"args":["a"],"confirm":true}}}`)
	if strings.Contains(out, "PREVIEW ONLY") {
		t.Fatalf("should have run, not previewed:\n%s", out)
	}
	if !strings.Contains(out, "answer=y") {
		t.Fatalf("command did not get the y answer:\n%s", out)
	}
}

func TestReadRunsWithoutConfirm(t *testing.T) {
	// version is read-only: it runs with no confirm and never previews.
	out := drive(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"anvil_version","arguments":{}}}`)
	if strings.Contains(out, "PREVIEW ONLY") {
		t.Fatalf("read command should not preview:\n%s", out)
	}
	if !strings.Contains(out, `"content"`) {
		t.Fatalf("expected tool content:\n%s", out)
	}
}

func TestOnlyAllowList(t *testing.T) {
	allowed = parseOnly("version")
	defer func() { allowed = nil }()

	// The list shows only the allowed command.
	out := drive(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	if !strings.Contains(out, "anvil_version") || strings.Contains(out, "anvil_faketest") {
		t.Fatalf("only=version should list version and not faketest:\n%s", out)
	}
	// Calling a command that is not allowed is refused, nothing runs.
	out = drive(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"anvil_faketest","arguments":{"confirm":true}}}`)
	if !strings.Contains(out, "unavailable") {
		t.Fatalf("faketest should be unavailable:\n%s", out)
	}
}

func TestUnknownToolErrors(t *testing.T) {
	out := drive(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"anvil_nope","arguments":{}}}`)
	if !strings.Contains(out, "unknown or unavailable tool") {
		t.Fatalf("expected unknown tool error:\n%s", out)
	}
}
