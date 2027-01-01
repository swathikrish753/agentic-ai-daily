package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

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
	return strings.TrimSpace(out.Response)
}

// ---------- 🤖 An agent = a name + a job + the same brain ----------

type Agent struct {
	Name string
	Job  string
}

func (a Agent) Work(input string) string {
	return askBrain(a.Job + "\n\n" + input)
}

func main() {
	// The clues, like the output of get_pods and get_logs from Day 10.
	clues := "pod payments-7f9 is in CrashLoopBackOff.\n" +
		"last log line: out of memory (memory limit is 128Mi)"

	looker := Agent{
		Name: "🔍 Looker",
		Job: "You are a Kubernetes detective. Read the clues and say in ONE short sentence what is wrong. " +
			"Do NOT suggest a fix.",
	}

	fixer := Agent{
		Name: "🔧 Fixer",
		Job: "You are a Kubernetes fixer. Read the problem and reply with ONLY one kubectl command " +
			"that would fix it. No explanation.",
	}

	fmt.Println("📋 Clues:", clues)

	note := looker.Work("Clues:\n" + clues)
	fmt.Println(looker.Name, "says:", note)

	// 👔 The boss hands the Looker's note to the Fixer.
	fix := fixer.Work("Problem: " + note)
	fmt.Println(fixer.Name, "says:", fix)

	fmt.Println("🛑 Not running it. A human must say yes first (Day 9).")
}
