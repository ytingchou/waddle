package main

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestSharedMCP(t *testing.T) {
	b := sandbox(t)
	ctx := context.Background()
	var calls atomic.Int32
	s := mcp.NewServer(&mcp.Implementation{Name: "demo", Version: "1"}, nil)
	s.AddTool(&mcp.Tool{Name: "echo", InputSchema: map[string]any{"type": "object"}}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		calls.Add(1)
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "OK"}}}, nil
	})
	srv := httptest.NewServer(mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s }, nil))
	defer srv.Close()
	if _, err := b.mcpAction(ctx, mcpRequest{Action: "connect", ID: "demo", Address: srv.URL}); err != nil {
		t.Fatal(err)
	}
	ls, err := b.links()
	if err != nil || len(ls) != 1 || !strings.Contains(b.mcpPrompt(), "echo") {
		t.Fatal("missing catalog", err)
	}
	q := mcpRequest{Action: "call", ID: "demo", Tool: "echo", Revision: ls[0].Revision, Args: map[string]any{}}
	if _, err := b.mcpAction(ctx, q); err == nil || calls.Load() != 0 {
		t.Fatal("unapproved")
	}
	q.Approved = true
	if got, err := b.mcpAction(ctx, q); err != nil || got != "OK\n" || calls.Load() != 1 {
		t.Fatal(got, err)
	}
	if _, err := b.mcpAction(ctx, mcpRequest{Action: "remove", ID: "demo"}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.mcpAction(ctx, q); err == nil || calls.Load() != 1 {
		t.Fatal("removed")
	}
}
