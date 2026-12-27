package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// BenchmarkHook is what an agent waits for at each action, without the start of
// the process: with more and more things said and done by forty other sessions.
//
//	go test -run '^$' -bench Hook .
func BenchmarkHook(b *testing.B) {
	for _, size := range []int{0, 200, 2000, 10000} {
		dir := b.TempDir()
		config := `{"subjects":[{"name":"auth","paths":["auth/"]},{"name":"cart","paths":["cart/"],"follows":["auth"]}]}`
		if err := os.WriteFile(filepath.Join(dir, configName), []byte(config), 0o600); err != nil {
			b.Fatal(err)
		}
		var log bytes.Buffer
		for i := range size {
			kind, text := "modif", fmt.Sprintf("auth/f%d.go", i)
			if i%5 == 0 {
				kind, text = "décision", fmt.Sprintf("decision %d, in a sentence about as long as a real one", i)
			}
			line, _ := json.Marshal(map[string]any{"seq": i + 1, "tuple": []any{kind, fmt.Sprint("s", i%40), "main", []string{"auth", "cart"}[i%2], text, time.Now().UTC().Format(time.RFC3339)}})
			log.Write(append(line, '\n'))
		}
		if err := os.MkdirAll(filepath.Join(dir, ".au-courant"), 0o700); err != nil {
			b.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, ".au-courant", "space.jsonl"), log.Bytes(), 0o600); err != nil {
			b.Fatal(err)
		}
		hook := func(b *testing.B, event, session, tool string) {
			input := map[string]any{"file_path": filepath.Join(dir, "auth", "x.go")}
			if tool != "Edit" {
				input = map[string]any{"sujet": "auth", "pourquoi": "x"}
			}
			in, _ := json.Marshal(map[string]any{"hook_event_name": event, "session_id": session, "cwd": dir, "tool_name": tool, "tool_input": input})
			var out, errs bytes.Buffer
			if code := runHook(b.Context(), bytes.NewReader(in), &out, &errs); code != 0 {
				b.Fatal(code, errs.String())
			}
		}
		hook(b, "PostToolUse", "me", "mcp__au-courant__declare_intent")
		for _, c := range []struct{ name, event, session, tool string }{
			{"nothing new", "PostToolUse", "me", "Bash"},
			{"before an edit", "PreToolUse", "me", "Edit"},
			{"after an edit", "PostToolUse", "me", "Edit"},
			{"start", "SessionStart", "new", ""},
		} {
			b.Run(fmt.Sprintf("%s/%d", c.name, size), func(b *testing.B) {
				for b.Loop() {
					hook(b, c.event, c.session, c.tool)
				}
			})
		}
	}
}
