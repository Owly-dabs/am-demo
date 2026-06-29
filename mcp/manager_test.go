package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"testing"
)

// fakeMCPServer reads JSON-RPC requests from r and responds with result for
// every request that carries an id. Exits when r is closed.
func fakeMCPServer(r io.Reader, w io.WriteCloser, result callToolResult) {
	defer w.Close()
	resultJSON, _ := json.Marshal(result)
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		var req rpcRequest
		if err := json.Unmarshal(sc.Bytes(), &req); err != nil || req.ID == 0 {
			continue // skip malformed lines and notifications
		}
		resp, _ := json.Marshal(rpcMessage{JSONRPC: "2.0", ID: req.ID, Result: resultJSON})
		_, _ = w.Write(append(resp, '\n'))
	}
}

func textResult(text string) callToolResult {
	cb, _ := json.Marshal(contentBlock{Type: "text", Text: text})
	return callToolResult{Content: []json.RawMessage{cb}}
}

func errResult(text string) callToolResult {
	cb, _ := json.Marshal(contentBlock{Type: "text", Text: text})
	return callToolResult{Content: []json.RawMessage{cb}, IsError: true}
}

// newMockSession returns a serverSession backed by in-process pipes wired to
// fakeMCPServer, and a cleanup func that signals the server to stop.
func newMockSession(result callToolResult) (*serverSession, func()) {
	// csr/csw: client→server (session writes requests, fake server reads them)
	csr, csw := io.Pipe()
	// scr/scw: server→client (fake server writes responses, session reads them)
	scr, scw := io.Pipe()
	go fakeMCPServer(csr, scw, result)
	sess := &serverSession{
		stdin:  csw,
		stdout: bufio.NewScanner(scr),
	}
	return sess, func() { csw.Close() }
}

// ── Unit tests ───────────────────────────────────────────────────────────────

func TestCallTool_Sum(t *testing.T) {
	sess, cleanup := newMockSession(textResult("The sum of 3 and 4 is 7."))
	defer cleanup()

	m := &Manager{sessions: map[string]*serverSession{"mock": sess}}
	got, err := m.CallTool(context.Background(), "mock__get-sum", map[string]any{"a": 3, "b": 4})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	const want = "The sum of 3 and 4 is 7."
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCallTool_Echo(t *testing.T) {
	sess, cleanup := newMockSession(textResult("Echo: hello"))
	defer cleanup()

	m := &Manager{sessions: map[string]*serverSession{"mock": sess}}
	got, err := m.CallTool(context.Background(), "mock__echo", map[string]any{"message": "hello"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	const want = "Echo: hello"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCallTool_InvalidName(t *testing.T) {
	m := &Manager{sessions: map[string]*serverSession{}}
	_, err := m.CallTool(context.Background(), "no-separator", nil)
	if err == nil {
		t.Fatal("expected error for tool name without __")
	}
}

func TestCallTool_UnknownServer(t *testing.T) {
	m := &Manager{sessions: map[string]*serverSession{}}
	_, err := m.CallTool(context.Background(), "ghost__tool", nil)
	if err == nil {
		t.Fatal("expected error for unknown server")
	}
}

func TestCallTool_ToolError(t *testing.T) {
	sess, cleanup := newMockSession(errResult("something went wrong"))
	defer cleanup()

	m := &Manager{sessions: map[string]*serverSession{"mock": sess}}
	_, err := m.CallTool(context.Background(), "mock__boom", nil)
	if err == nil {
		t.Fatal("expected error when server returns isError:true")
	}
}
