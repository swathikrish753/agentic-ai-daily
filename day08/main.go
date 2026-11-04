// Day 08 (Part 1): RAG with keyword retrieval.
// Retrieve the most relevant runbook snippets with TF-IDF,
// stuff them into the prompt, and let the LLM answer from them.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

const (
	ollamaURL = "http://localhost:11434/api/generate"
	model     = "llama3.2:3b"
	topK      = 2
)

// Doc is one chunk of our knowledge base.
type Doc struct {
	ID   string
	Text string
}

// Our tiny "knowledge base": team runbooks the LLM has never seen.
var docs = []Doc{
	{"rb-crashloop", "CrashLoopBackOff means the container keeps exiting. Check kubectl logs --previous for the last crash, then check the liveness probe and missing env vars."},
	{"rb-oom", "OOMKilled means the container used more memory than its limit. Check kubectl describe pod for the exit reason, then raise the memory limit or fix the leak."},
	{"rb-imagepull", "ImagePullBackOff means the node cannot pull the image. Check the image tag for typos and that the imagePullSecret exists in the namespace."},
	{"rb-pending", "A pod stuck in Pending usually means no node has enough CPU or memory. Check kubectl describe pod for FailedScheduling events."},
	{"rb-oncall", "Payments service on-call is team Falcon. Never restart payments pods during the 18:00 to 20:00 IST settlement window."},
}

// Words that carry no meaning for search.
var stopwords = map[string]bool{
	"a": true, "an": true, "the": true, "is": true, "are": true, "my": true,
	"to": true, "of": true, "and": true, "or": true, "for": true, "in": true,
	"it": true, "i": true, "what": true, "why": true, "how": true, "do": true,
	"does": true, "can": true, "then": true, "that": true, "this": true, "keeps": true,
}

// tokenize lowercases, strips punctuation, and drops stopwords.
func tokenize(s string) []string {
	clean := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			return r
		}
		if r >= 'A' && r <= 'Z' {
			return r + 32
		}
		return ' '
	}, s)
	var out []string
	for _, w := range strings.Fields(clean) {
		if !stopwords[w] {
			out = append(out, w)
		}
	}
	return out
}

// Index holds precomputed term counts and document frequencies.
type Index struct {
	docs []Doc
	tf   []map[string]int // per doc: term -> count
	df   map[string]int   // term -> how many docs contain it
}

func buildIndex(docs []Doc) *Index {
	idx := &Index{docs: docs, df: map[string]int{}}
	for _, d := range docs {
		counts := map[string]int{}
		for _, t := range tokenize(d.Text) {
			counts[t]++
		}
		for t := range counts {
			idx.df[t]++
		}
		idx.tf = append(idx.tf, counts)
	}
	return idx
}

// idf: rare words score high, common words score low.
func (idx *Index) idf(term string) float64 {
	n := float64(len(idx.docs))
	return math.Log(1 + n/float64(1+idx.df[term]))
}

// Hit is a scored search result.
type Hit struct {
	Doc   Doc
	Score float64
}

// Search scores every doc with TF-IDF and returns the top k with score > 0.
func (idx *Index) Search(query string, k int) []Hit {
	q := tokenize(query)
	var hits []Hit
	for i, d := range idx.docs {
		score := 0.0
		for _, t := range q {
			if c := idx.tf[i][t]; c > 0 {
				score += float64(c) * idx.idf(t)
			}
		}
		if score > 0 {
			hits = append(hits, Hit{d, score})
		}
	}
	sort.Slice(hits, func(a, b int) bool { return hits[a].Score > hits[b].Score })
	if len(hits) > k {
		hits = hits[:k]
	}
	return hits
}

// buildPrompt stuffs retrieved context into the prompt (the "A" in RAG).
func buildPrompt(question string, hits []Hit) string {
	var b strings.Builder
	b.WriteString("You are an SRE assistant. Answer ONLY using the context below.\n")
	b.WriteString("Cite the doc id in square brackets. If the context does not contain the answer, say \"I don't know\".\n\n")
	b.WriteString("Context:\n")
	for _, h := range hits {
		fmt.Fprintf(&b, "[%s] %s\n", h.Doc.ID, h.Doc.Text)
	}
	fmt.Fprintf(&b, "\nQuestion: %s\nAnswer:", question)
	return b.String()
}

func generate(prompt string) (string, error) {
	body, _ := json.Marshal(map[string]any{
		"model":   model,
		"prompt":  prompt,
		"stream":  false,
		"options": map[string]any{"temperature": 0},
	})
	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Post(ollamaURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ollama returned %s", resp.Status)
	}
	var out struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.Response), nil
}

func main() {
	idx := buildIndex(docs)

	questions := []string{
		"My pod is OOMKilled, what should I do?",
		"Can I restart the payments pods at 19:00?",
		"Why is my pod stuck in Pending?",
		"How do I rotate TLS certificates?", // not in the knowledge base
	}

	for _, q := range questions {
		fmt.Println("==================================================")
		fmt.Println("Q:", q)

		// 1. Retrieve
		hits := idx.Search(q, topK)
		fmt.Println("Retrieved:")
		if len(hits) == 0 {
			fmt.Println("  (nothing matched)")
		}
		for _, h := range hits {
			fmt.Printf("  %-13s score=%.2f\n", h.Doc.ID, h.Score)
		}

		// 2. Augment + 3. Generate
		answer, err := generate(buildPrompt(q, hits))
		if err != nil {
			fmt.Fprintln(os.Stderr, "LLM error:", err)
			os.Exit(1)
		}
		fmt.Println("A:", answer)
	}
}
