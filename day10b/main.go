package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ---------- 🔌 The tool box (same as Part 1, plus get_logs) ----------

type PodsInput struct {
	Namespace string `json:"namespace" jsonschema:"which namespace to look in"`
}

func reply(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}
}

func getPods(ctx context.Context, req *mcp.CallToolRequest, in PodsInput) (*mcp.CallToolResult, any, error) {
	return reply("pods in " + in.Namespace + ": payments-7f9 (CrashLoopBackOff), web-1a2 (Running)"), nil, nil
}

func getLogs(ctx context.Context, req *mcp.CallToolRequest, in PodsInput) (*mcp.CallToolResult, any, error) {
	return reply("logs in " + in.Namespace + ": payments-7f9: out of memory"), nil, nil
}

// ---------- 🧠 The brain (same as Day 3) ----------

func askBrain(prompt string) string {
	body, _ := json.Marshal(map[string]any{"model": "llama3.2:3b", "prompt": prompt, "stream": false})
	resp, err := http.Post("http://localhost:11434/api/generate", "application/json", bytes.NewReader(body))
	if err != nil {
		log.Fatal("is Ollama running? try: ollama serve")
	}
	defer resp.Body.Close()
	var out struct {
		Response string `json:"response"`
	}
	json.NewDecoder(resp.Body).Decode(&out)
	return out.Response
}

func main() {
	ctx := context.Background()

	// Plug the tool box in (same as Part 1).
	server := mcp.NewServer(&mcp.Implementation{Name: "k8s-tools", Version: "v1"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "get_pods", Description: "List pods and whether they are running"}, getPods)
	mcp.AddTool(server, &mcp.Tool{Name: "get_logs", Description: "Show error messages from the pods' logs"}, getLogs)
	serverEnd, clientEnd := mcp.NewInMemoryTransports()
	if _, err := server.Connect(ctx, serverEnd, nil); err != nil {
		log.Fatal(err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "my-agent", Version: "v1"}, nil)
	session, err := client.Connect(ctx, clientEnd, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer session.Close()

	// Question 1 to the server: "What tools do you have?" Write them as a menu.
	list, err := session.ListTools(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}
	menu := ""
	for _, t := range list.Tools {
		menu += "- " + t.Name + ": " + t.Description + "\n"
	}

	// 🧠 THINK: show the AI the menu and let it pick.
	question := "Why is the payments pod crashing?"
	prompt := "You help fix Kubernetes problems. You have these tools:\n" + menu +
		"\nQuestion: " + question + "\nReply with ONLY the name of the one best tool."
	answer := askBrain(prompt)
	fmt.Println("❓ Question:", question)
	fmt.Println("🧠 AI said:", answer)

	// Find which tool name the AI said.
	picked := ""
	for _, t := range list.Tools {
		if strings.Contains(answer, t.Name) {
			picked = t.Name
			break
		}
	}
	if picked == "" {
		fmt.Println("🛑 The AI didn't name a tool I know.")
		return
	}
	fmt.Println("🧰 Picked:", picked)

	// ✋ DO: question 2 to the server, "please run the tool the AI picked."
	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      picked,
		Arguments: map[string]any{"namespace": "default"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("👀 Tool said:", result.Content[0].(*mcp.TextContent).Text)
}
