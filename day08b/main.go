// Day 08 Part 2 (simple): find the right runbook by MEANING, not words.
// Each text becomes a list of numbers (an embedding). Close numbers = close meaning.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
)

var runbooks = map[string]string{
	"rb-oom":     "OOMKilled means the app used more memory than its limit. Raise the memory limit.",
	"rb-pending": "A pod stuck in Pending means no node has enough room. Check kubectl describe pod.",
	"rb-oncall":  "Never restart payments pods between 18:00 and 20:00. On-call is team Falcon.",
}

// embed turns a text into a list of numbers that captures its meaning.
func embed(text string) []float64 {
	body, _ := json.Marshal(map[string]any{"model": "nomic-embed-text", "input": text})
	resp, err := http.Post("http://localhost:11434/api/embed", "application/json", bytes.NewReader(body))
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		panic("embed failed: " + resp.Status + " (run: ollama pull nomic-embed-text)")
	}
	var out struct {
		Embeddings [][]float64 `json:"embeddings"`
	}
	json.NewDecoder(resp.Body).Decode(&out)
	return out.Embeddings[0]
}

// closeness: 1.0 = same meaning, near 0 = unrelated.
func closeness(a, b []float64) float64 {
	var dot, na, nb float64
	for i := range a {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

// ask sends a prompt to llama3.2:3b (same as Part 1).
func ask(prompt string) string {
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
	return strings.TrimSpace(out.Response)
}

func main() {
	// 0. Turn every runbook into numbers ONCE.
	vectors := map[string][]float64{}
	for id, text := range runbooks {
		vectors[id] = embed(text)
	}

	questions := []string{
		"My container ran out of RAM",
		"Kubernetes can't find a machine with space for my app",
		"How do I renew TLS certificates?",
	}

	for _, q := range questions {
		fmt.Println("Q:", q)

		// 1. FIND the closest runbook by meaning
		qv := embed(q)
		bestID, best := "", 0.0
		for id, v := range vectors {
			c := closeness(qv, v)
			fmt.Printf("   %-10s closeness %.2f\n", id, c)
			if c > best {
				bestID, best = id, c
			}
		}

		// Something is ALWAYS closest, so we need a "too far" line.
		if best < 0.6 {
			fmt.Println("A: I don't know.")
			fmt.Println()
			continue
		}
		fmt.Println("   picked:", bestID)

		// 2. PASTE + 3. ASK (exactly like Part 1)
		prompt := "Answer using only this note:\n" + runbooks[bestID] + "\n\nQuestion: " + q
		fmt.Println("A:", ask(prompt))
		fmt.Println()
	}
}
