package main

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type input struct {
	Name string   `json:"name" jsonschema:"the name of the person to greet"`
	Tags []string `json:"tags,omitempty"`
}

type output struct {
	Greeting string         `json:"greeting"`
	Count    map[string]int `json:"count"`
}

func sayHi(ctx context.Context, req *mcp.CallToolRequest, in input) (*mcp.CallToolResult, output, error) {
	return nil, output{Greeting: "Hi " + in.Name, Count: map[string]int{"tags": len(in.Tags)}}, nil
}

func main() {
	ctx := context.Background()
	server := mcp.NewServer(&mcp.Implementation{Name: "greeter", Version: "v1.0.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "greet", Description: "say hi"}, sayHi)
	client := mcp.NewClient(&mcp.Implementation{Name: "client", Version: "v1.0.0"}, nil)

	t1, t2 := mcp.NewInMemoryTransports()
	ss, err := server.Connect(ctx, t1, nil)
	if err != nil {
		fmt.Println("server", err)
		return
	}
	cs, err := client.Connect(ctx, t2, nil)
	if err != nil {
		fmt.Println("client", err)
		return
	}
	for tool, err := range cs.Tools(ctx, nil) {
		fmt.Println(tool.Name, tool.Description, tool.InputSchema, err)
	}
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "greet", Arguments: map[string]any{"name": "you", "tags": []string{"a", "b"}}})
	if err != nil {
		fmt.Println("call", err)
		return
	}
	for _, c := range res.Content {
		fmt.Println(c.(*mcp.TextContent).Text)
	}
	fmt.Println(res.StructuredContent, res.IsError)
	res, err = cs.CallTool(ctx, &mcp.CallToolParams{Name: "greet", Arguments: map[string]any{"name": 5}})
	fmt.Println(res != nil && res.IsError, err)
	fmt.Println(cs.Close(), ss.Wait())
}
