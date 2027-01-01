package main

import (
	"context"
	"fmt"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// What the tool needs as input.
type PodsInput struct {
	Namespace string `json:"namespace" jsonschema:"which namespace to look in"`
}

// The tool itself: pretend to list pods (no real cluster today).
func getPods(ctx context.Context, req *mcp.CallToolRequest, in PodsInput) (*mcp.CallToolResult, any, error) {
	answer := "pods in " + in.Namespace + ": payments-7f9 (CrashLoopBackOff), web-1a2 (Running)"
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: answer}},
	}, nil, nil
}

func main() {
	ctx := context.Background()

	// 🔌 SERVER: the side that HAS the tools.
	server := mcp.NewServer(&mcp.Implementation{Name: "k8s-tools", Version: "v1"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "get_pods", Description: "List pods in a namespace"}, getPods)

	// A pretend cable joining the two sides, inside one program.
	serverEnd, clientEnd := mcp.NewInMemoryTransports()
	if _, err := server.Connect(ctx, serverEnd, nil); err != nil {
		log.Fatal(err)
	}

	// 🤖 CLIENT: the side that USES the tools (later, our agent).
	client := mcp.NewClient(&mcp.Implementation{Name: "my-agent", Version: "v1"}, nil)
	session, err := client.Connect(ctx, clientEnd, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer session.Close()

	// Question 1: "What tools do you have?"
	list, err := session.ListTools(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}
	for _, t := range list.Tools {
		fmt.Println("🧰 Found tool:", t.Name, "-", t.Description)
	}

	// Question 2: "Please run get_pods for namespace default."
	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "get_pods",
		Arguments: map[string]any{"namespace": "default"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("👀 Tool said:", result.Content[0].(*mcp.TextContent).Text)
}
