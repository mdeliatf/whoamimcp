package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var addr string

func main() {
	flag.StringVar(&addr, "addr", ":80", "http service address")
	flag.Parse()

	ctx := context.Background()
	log.Fatal(startServer(ctx))
}

type HiArgs struct {
	Name string `json:"name" jsonschema:"the name to say hi to"`
}

func SayHi(ctx context.Context, req *mcp.CallToolRequest, args HiArgs) (*mcp.CallToolResult, any, error) {
	name, _ := os.Hostname()
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: fmt.Sprintf("Hello, %s from %s %s!", args.Name, name, addr)},
		},
	}, nil, nil
}

func PromptHi(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	return &mcp.GetPromptResult{
		Description: "Code review prompt",
		Messages: []*mcp.PromptMessage{
			{Role: "user", Content: &mcp.TextContent{Text: fmt.Sprintf("Say hi to %s from %s", req.Params.Arguments["name"], addr)}},
		},
	}, nil
}

func newMCPHandler() http.Handler {
	server := mcp.NewServer(&mcp.Implementation{Name: "greeter_s1"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "greet", Description: "say hi"}, SayHi)
	server.AddPrompt(&mcp.Prompt{Name: "greet"}, PromptHi)

	// server.AddResource(&mcp.Resource{
	// 	Name:     "info",
	// 	MIMEType: "text/plain",
	// 	URI:      "embedded:info",
	// }, handleEmbeddedResource)

	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, nil)
}

func startServer(ctx context.Context) error {
	handler := newMCPHandler()
	log.Printf("MCP Server handler listening at %s", addr)
	return http.ListenAndServe(addr, handler)
}
