package main

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/owulveryck/au-courant/core"
)

// An agent that uses several tools at once runs as many hooks at the same
// moment. Each piece of news is told by one of them, and by only one.
func TestHooksAtTheSameTime(t *testing.T) {
	t.Parallel()
	const hooks, rounds = 8, 10
	da, db := worktrees(t)
	a, b := actor{t, "session-a", da}, actor{t, "session-b", db}
	atOnce := func(event, tool string, input map[string]any) string {
		said := make([]string, hooks)
		var wg sync.WaitGroup
		for i := range hooks {
			wg.Go(func() { _, said[i] = b.event(event, tool, input) })
		}
		wg.Wait()
		return strings.Join(said, "\n")
	}
	decide := func(text string) {
		t.Helper()
		c, s := a.event("PostToolUse", "mcp__au-courant__"+core.ToolDecision, map[string]any{"sujet": "auth", "decision": text, "remplace": []any{}})
		want(t, "a decides", c, s, 0, "Décision publiée")
	}
	once := func(step, said, text string) {
		t.Helper()
		if n := strings.Count(said, `"`+text+`"`); n != 1 {
			t.Errorf("%s: %q told %d times", step, text, n)
		}
	}
	decide("before b comes")
	once("joining", atOnce("PostToolUse", "Read", edit(db, "auth/token.go")), "before b comes")
	for i := range rounds {
		text := fmt.Sprintf("decision %d", i)
		decide(text)
		event, tool := "PostToolUse", "Bash"
		if i%2 == 1 {
			event, tool = "PreToolUse", "Write"
		}
		once(event, atOnce(event, tool, edit(db, "README.md")), text)
	}
	w, err := openWorkspace(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	tuples, _, err := w.core.Space.Since(t.Context(), core.Everything, "")
	if err != nil {
		t.Fatal(err)
	}
	joined := 0
	for _, u := range tuples {
		if u[0] == "abonnement" && u[1] == b.id {
			joined++
		}
	}
	if joined != 1 {
		t.Errorf("b joined %d times", joined)
	}
}
