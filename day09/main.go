package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

// Safe: the agent may do these on its own (they only look).
var safe = []string{"kubectl get", "kubectl describe", "kubectl logs"}

// Risky: a human must say yes first (they change things).
var risky = []string{"kubectl delete", "kubectl rollout restart", "kubectl scale"}

// check decides: "allow", "ask", or "block".
func check(action string) string {
	for _, s := range safe {
		if strings.HasPrefix(action, s) {
			return "allow"
		}
	}
	for _, r := range risky {
		if strings.HasPrefix(action, r) {
			return "ask"
		}
	}
	return "block" // not on any list? say no.
}

// humanSaysYes is the approval gate: it waits for you to type y or n.
func humanSaysYes(action string) bool {
	fmt.Print("✋ The AI wants to run: ", action, "\n   Allow it? (y/n): ")
	answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	return strings.TrimSpace(answer) == "y"
}

// askAI sends a prompt to Ollama (same as Day 3).
func askAI(prompt string) string {
	body, _ := json.Marshal(map[string]any{"model": "llama3.2:3b", "prompt": prompt, "stream": false})
	resp, err := http.Post("http://localhost:11434/api/generate", "application/json", bytes.NewReader(body))
	if err != nil {
		return "error: " + err.Error()
	}
	defer resp.Body.Close()
	var out struct {
		Response string `json:"response"`
	}
	json.NewDecoder(resp.Body).Decode(&out)
	return out.Response
}

func main() {
	// 1. The AI suggests an action.
	prompt := "You fix Kubernetes. Reply with ONE kubectl command and nothing else.\n" +
		"Problem: pod payments-7f9 is stuck and needs a fresh start."
	action := strings.Trim(askAI(prompt), "` \n")
	fmt.Println("🧠 AI suggests:", action)

	// 2. The guardrail checks it.
	switch check(action) {
	case "allow":
		fmt.Println("✅ Safe, running it.")
	case "ask":
		if humanSaysYes(action) {
			fmt.Println("✅ You said yes, running it.")
		} else {
			fmt.Println("🛑 You said no, skipped.")
		}
	default:
		fmt.Println("🛑 Blocked. Not on any list.")
	}
	// We only print "running". We never really run commands today.
}
