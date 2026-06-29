//go:build integration

package mcp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeTempConfig(t *testing.T) string {
	t.Helper()
	cfg := fileConfig{
		Servers: map[string]serverConfig{
			"everything": {
				Command: "npx",
				Args:    []string{"-y", "@modelcontextprotocol/server-everything", "stdio"},
			},
		},
	}
	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("marshal config: %v", err)
	}
	path := filepath.Join(t.TempDir(), "mcp.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func TestIntegration_GetSum(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	m, err := NewManager(ctx, writeTempConfig(t))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	defer m.Close()

	got, err := m.CallTool(ctx, "everything__get-sum", map[string]any{"a": 3, "b": 4})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	const want = "The sum of 3 and 4 is 7."
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestIntegration_Echo(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	m, err := NewManager(ctx, writeTempConfig(t))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	defer m.Close()

	got, err := m.CallTool(ctx, "everything__echo", map[string]any{"message": "hello"})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	const want = "Echo: hello"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
