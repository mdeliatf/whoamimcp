package main

import (
	"context"
	"fmt"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func setupTestServer(t *testing.T) *mcp.ClientSession {
	t.Helper()

	ts := httptest.NewServer(newMCPHandler())
	t.Cleanup(ts.Close)

	addr = ts.URL

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client"}, nil)
	session, err := client.Connect(context.Background(), &mcp.StreamableClientTransport{
		Endpoint: ts.URL,
	}, nil)
	if err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	t.Cleanup(func() { session.Close() })

	return session
}

func TestGreetTool(t *testing.T) {
	session := setupTestServer(t)
	ctx := context.Background()

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "greet",
		Arguments: HiArgs{Name: "World"},
	})
	if err != nil {
		t.Fatalf("CallTool failed: %v", err)
	}

	if len(result.Content) == 0 {
		t.Fatal("expected content in result")
	}

	text, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("expected TextContent, got %T", result.Content[0])
	}

	hostname, _ := os.Hostname()
	expected := "Hello, World from " + hostname + " " + addr + "!"
	if text.Text != expected {
		t.Errorf("got %q, want %q", text.Text, expected)
	}
}

func TestGreetPrompt(t *testing.T) {
	session := setupTestServer(t)
	ctx := context.Background()

	prompt, err := session.GetPrompt(ctx, &mcp.GetPromptParams{
		Name:      "greet",
		Arguments: map[string]string{"name": "World"},
	})
	if err != nil {
		t.Fatalf("GetPrompt failed: %v", err)
	}

	if prompt.Description != "Code review prompt" {
		t.Errorf("got description %q, want %q", prompt.Description, "Code review prompt")
	}

	if len(prompt.Messages) == 0 {
		t.Fatal("expected messages in prompt")
	}

	msg := prompt.Messages[0]
	if msg.Role != "user" {
		t.Errorf("got role %q, want %q", msg.Role, "user")
	}

	text, ok := msg.Content.(*mcp.TextContent)
	if !ok {
		t.Fatalf("expected TextContent, got %T", msg.Content)
	}

	expected := fmt.Sprintf("Say hi to %s from %s", "World", addr)
	if text.Text != expected {
		t.Errorf("got %q, want %q", text.Text, expected)
	}
}

func TestListTools(t *testing.T) {
	session := setupTestServer(t)
	ctx := context.Background()

	result, err := session.ListTools(ctx, &mcp.ListToolsParams{})
	if err != nil {
		t.Fatalf("ListTools failed: %v", err)
	}

	if len(result.Tools) != 1 {
		t.Fatalf("expected 1 tool, got %d", len(result.Tools))
	}

	if result.Tools[0].Name != "greet" {
		t.Errorf("got tool name %q, want %q", result.Tools[0].Name, "greet")
	}

	if result.Tools[0].Description != "say hi" {
		t.Errorf("got tool description %q, want %q", result.Tools[0].Description, "say hi")
	}
}

func TestListPrompts(t *testing.T) {
	session := setupTestServer(t)
	ctx := context.Background()

	result, err := session.ListPrompts(ctx, &mcp.ListPromptsParams{})
	if err != nil {
		t.Fatalf("ListPrompts failed: %v", err)
	}

	if len(result.Prompts) != 1 {
		t.Fatalf("expected 1 prompt, got %d", len(result.Prompts))
	}

	if result.Prompts[0].Name != "greet" {
		t.Errorf("got prompt name %q, want %q", result.Prompts[0].Name, "greet")
	}
}
