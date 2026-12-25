package main

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type in struct {
	Name string `json:"name" jsonschema:"who to greet"`
	N    int    `json:"n,omitempty"`
}

type out struct {
	Greeting string `json:"greeting"`
}

func greet(ctx context.Context, req *mcp.CallToolRequest, a in) (*mcp.CallToolResult, out, error) {
	return nil, out{Greeting: fmt.Sprintf("Hi %s x%d", a.Name, a.N)}, nil
}

func main() {
	ctx := context.Background()
	ct, st := mcp.NewInMemoryTransports()
	server := mcp.NewServer(&mcp.Implementation{Name: "greeter", Version: "v1"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "greet", Description: "say hi"}, greet)
	ss, err := server.Connect(ctx, st, nil)
	if err != nil {
		fmt.Println("server:", err)
		return
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "client", Version: "v1"}, nil)
	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		fmt.Println("client:", err)
		return
	}
	for tool, err := range cs.Tools(ctx, nil) {
		fmt.Println(tool.Name, tool.Description, err)
	}
	for _, args := range []map[string]any{{"name": "you", "n": 2}, {"n": 2}} {
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "greet", Arguments: args})
		if err != nil {
			fmt.Println("call:", err)
			continue
		}
		fmt.Println(res.IsError, res.StructuredContent, res.Content[0].(*mcp.TextContent).Text)
	}
	cs.Close()
	fmt.Println(ss.Wait())
}
