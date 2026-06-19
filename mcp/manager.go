package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"

	"whatsapp-ai-bot/ai"
)

// ── Config ───────────────────────────────────────────────────────────────────

type serverConfig struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

type fileConfig struct {
	Servers map[string]serverConfig `json:"servers"`
}

// ── JSON-RPC types ───────────────────────────────────────────────────────────

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int64  `json:"id,omitempty"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type rpcMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int64           `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// ── MCP protocol param/result types ─────────────────────────────────────────

type initParams struct {
	ProtocolVersion string            `json:"protocolVersion"`
	Capabilities    map[string]any    `json:"capabilities"`
	ClientInfo      map[string]string `json:"clientInfo"`
}

type listToolsParams struct {
	Cursor string `json:"cursor,omitempty"`
}

type listToolsResult struct {
	Tools      []mcpTool `json:"tools"`
	NextCursor string    `json:"nextCursor"`
}

type mcpTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

type callToolParams struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

type callToolResult struct {
	Content []json.RawMessage `json:"content"`
	IsError bool              `json:"isError"`
}

type contentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// ── Server session ───────────────────────────────────────────────────────────

type serverSession struct {
	mu     sync.Mutex
	idSeq  atomic.Int64
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Scanner
}

func startSession(ctx context.Context, name string, cfg serverConfig) (*serverSession, error) {
	cmd := exec.CommandContext(ctx, cfg.Command, cfg.Args...)
	cmd.Stderr = os.Stderr

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("mcp %s: stdin pipe: %w", name, err)
	}
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("mcp %s: stdout pipe: %w", name, err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("mcp %s: start: %w", name, err)
	}

	s := &serverSession{
		cmd:    cmd,
		stdin:  stdin,
		stdout: bufio.NewScanner(stdoutPipe),
	}

	// MCP initialize handshake
	if _, err := s.call(ctx, "initialize", initParams{
		ProtocolVersion: "2024-11-05",
		Capabilities:    map[string]any{},
		ClientInfo:      map[string]string{"name": "wa-bot", "version": "1.0"},
	}); err != nil {
		_ = cmd.Process.Kill()
		return nil, fmt.Errorf("mcp %s: initialize: %w", name, err)
	}

	// Send initialized notification (no response expected)
	_ = s.notify("notifications/initialized", nil)

	return s, nil
}

// call sends a JSON-RPC request and waits for the matching response.
// Notifications (no id) that arrive before the response are silently skipped.
func (s *serverSession) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := s.idSeq.Add(1)
	req := rpcRequest{JSONRPC: "2.0", ID: id, Method: method, Params: params}

	data, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	data = append(data, '\n')
	if _, err := s.stdin.Write(data); err != nil {
		return nil, fmt.Errorf("write: %w", err)
	}

	for {
		if !s.stdout.Scan() {
			if err := s.stdout.Err(); err != nil {
				return nil, fmt.Errorf("read: %w", err)
			}
			return nil, fmt.Errorf("server closed connection")
		}
		line := s.stdout.Bytes()
		var msg rpcMessage
		if err := json.Unmarshal(line, &msg); err != nil {
			continue // skip malformed output
		}
		if msg.Method != "" {
			continue // notification, skip
		}
		if msg.ID != id {
			continue // response to a different request
		}
		if msg.Error != nil {
			return nil, fmt.Errorf("rpc error %d: %s", msg.Error.Code, msg.Error.Message)
		}
		return msg.Result, nil
	}
}

func (s *serverSession) notify(method string, params any) error {
	req := rpcRequest{JSONRPC: "2.0", Method: method, Params: params}
	data, err := json.Marshal(req)
	if err != nil {
		return err
	}
	_, err = s.stdin.Write(append(data, '\n'))
	return err
}

func (s *serverSession) close() {
	_ = s.stdin.Close()
	_ = s.cmd.Wait()
}

// ── Manager ──────────────────────────────────────────────────────────────────

// Manager starts one subprocess per configured MCP server and exposes
// their tools as ai.Tool values namespaced with "server__tool".
type Manager struct {
	sessions map[string]*serverSession
	tools    []ai.Tool
}

// NewManager reads configPath (mcp.json), starts each server process,
// and builds the unified tool registry. A missing config file is not an
// error — the caller receives nil and should treat MCP as disabled.
func NewManager(ctx context.Context, configPath string) (*Manager, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil // MCP silently disabled
		}
		return nil, fmt.Errorf("mcp config: %w", err)
	}

	var cfg fileConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("mcp config parse: %w", err)
	}

	m := &Manager{sessions: make(map[string]*serverSession)}

	for name, scfg := range cfg.Servers {
		sess, err := startSession(ctx, name, scfg)
		if err != nil {
			log.Printf("mcp: skipping server %q: %v", name, err)
			continue
		}
		m.sessions[name] = sess

		// Paginate tools/list
		cursor := ""
		for {
			var p listToolsParams
			if cursor != "" {
				p.Cursor = cursor
			}
			raw, err := sess.call(ctx, "tools/list", p)
			if err != nil {
				log.Printf("mcp: %s tools/list: %v", name, err)
				break
			}
			var result listToolsResult
			if err := json.Unmarshal(raw, &result); err != nil {
				log.Printf("mcp: %s tools/list parse: %v", name, err)
				break
			}
			for _, t := range result.Tools {
				m.tools = append(m.tools, ai.Tool{
					Name:        name + "__" + t.Name,
					Description: t.Description,
					InputSchema: t.InputSchema,
				})
			}
			if result.NextCursor == "" {
				break
			}
			cursor = result.NextCursor
		}
	}

	return m, nil
}

// Tools returns the flat list of all tools across all servers.
func (m *Manager) Tools() []ai.Tool {
	if m == nil {
		return nil
	}
	return m.tools
}

// CallTool routes a namespaced "server__tool" call to the right session.
func (m *Manager) CallTool(ctx context.Context, name string, args map[string]any) (string, error) {
	parts := strings.SplitN(name, "__", 2)
	if len(parts) != 2 {
		return "", fmt.Errorf("mcp: invalid tool name %q", name)
	}
	serverName, toolName := parts[0], parts[1]

	sess, ok := m.sessions[serverName]
	if !ok {
		return "", fmt.Errorf("mcp: unknown server %q", serverName)
	}

	raw, err := sess.call(ctx, "tools/call", callToolParams{Name: toolName, Arguments: args})
	if err != nil {
		return "", err
	}

	var result callToolResult
	if err := json.Unmarshal(raw, &result); err != nil {
		return "", fmt.Errorf("mcp: parse call result: %w", err)
	}

	var sb strings.Builder
	for _, c := range result.Content {
		var block contentBlock
		if err := json.Unmarshal(c, &block); err != nil {
			continue
		}
		if block.Type == "text" {
			sb.WriteString(block.Text)
		}
	}

	text := sb.String()
	if result.IsError {
		return "", fmt.Errorf("mcp tool error: %s", text)
	}
	return text, nil
}

// Close shuts down all server subprocesses.
func (m *Manager) Close() error {
	if m == nil {
		return nil
	}
	for _, sess := range m.sessions {
		sess.close()
	}
	return nil
}
