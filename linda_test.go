package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.invalid"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// worktrees returns two worktrees of one repository.
func worktrees(t *testing.T) (a, b string) {
	t.Helper()
	base := t.TempDir()
	a, b = filepath.Join(base, "a"), filepath.Join(base, "b")
	git(t, base, "init", "-q", "-b", "work-a", a)
	if err := os.WriteFile(filepath.Join(a, configName), []byte(`{"zones":[{"name":"auth","paths":["auth/"]},{"name":"db","paths":["db/*.sql"]}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, a, "add", ".")
	git(t, a, "commit", "-q", "-m", "init")
	git(t, a, "worktree", "add", "-q", "-b", "work-b", b)
	return a, b
}

type actor struct {
	t       *testing.T
	id, dir string
}

func (a actor) event(name, tool string, input map[string]any) (code int, said string) {
	a.t.Helper()
	in, _ := json.Marshal(map[string]any{"hook_event_name": name, "session_id": a.id, "cwd": a.dir, "tool_name": tool, "tool_input": input})
	var out, errb bytes.Buffer
	code = runHook(a.t.Context(), bytes.NewReader(in), &out, &errb)
	if code != 0 {
		return code, errb.String()
	}
	if out.Len() == 0 {
		return 0, ""
	}
	var msg struct {
		H struct {
			E string `json:"hookEventName"`
			C string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(out.Bytes(), &msg); err != nil || msg.H.E != name {
		a.t.Fatalf("%s: %v %s", name, err, out.String())
	}
	return 0, msg.H.C
}

// want checks an exit code and that every word was said; no word means silence.
func want(t *testing.T, step string, code int, said string, wantCode int, words ...string) {
	t.Helper()
	if code != wantCode || (len(words) == 0) != (said == "") {
		t.Fatalf("%s: code %d, said %q", step, code, said)
	}
	for _, w := range words {
		if !strings.Contains(said, w) {
			t.Fatalf("%s: %q not in %q", step, w, said)
		}
	}
}

func edit(dir, file string) map[string]any {
	return map[string]any{"file_path": filepath.Join(dir, file)}
}

func TestTwoSessionsKeepEachOtherInformed(t *testing.T) {
	t.Parallel()
	da, db := worktrees(t)
	a, b := actor{t, "session-a", da}, actor{t, "session-b", db}
	intent, decide := "mcp__linda__"+toolIntent, "mcp__linda__"+toolDecision

	c, s := a.event("SessionStart", "", nil)
	want(t, "a starts", c, s, 0, "auth, db", toolIntent)

	// No edit without an intention, and only in declared zones.
	c, s = a.event("PreToolUse", "Edit", edit(da, "auth/new/x.go"))
	want(t, "a is held back", c, s, 2, toolIntent, `"auth"`)
	c, s = a.event("PreToolUse", "Edit", edit(da, "README.md"))
	want(t, "outside any zone", c, s, 0)
	c, s = a.event("PostToolUse", intent, map[string]any{"zone": "auth", "pourquoi": "raccourcir\nles sessions"})
	want(t, "a declares, alone", c, s, 0)
	c, s = a.event("PreToolUse", "Edit", edit(da, "auth/new/x.go"))
	want(t, "a edits", c, s, 0)
	c, s = a.event("PreToolUse", "Edit", edit(da, "db/1.sql"))
	want(t, "another zone needs another intention", c, s, 2, `"db"`)

	// b learns about a when it starts, and when it declares.
	c, s = b.event("SessionStart", "", nil)
	want(t, "b starts", c, s, 0, "raccourcir les sessions", "work-a")
	c, s = b.event("PostToolUse", intent, map[string]any{"zone": "auth", "pourquoi": "page de connexion"})
	want(t, "b declares", c, s, 0, "raccourcir les sessions")

	// Facts and intentions reach a at its next action, once.
	c, s = b.event("PostToolUse", "Write", edit(db, "auth/login.go"))
	want(t, "b edited", c, s, 0)
	c, s = a.event("PostToolUse", "Bash", nil)
	want(t, "a hears", c, s, 0, "page de connexion", "auth/login.go", "work-b")
	c, s = a.event("UserPromptSubmit", "", nil)
	want(t, "a is not told twice", c, s, 0)

	// An unread decision holds the next edit back once.
	c, s = a.event("PostToolUse", decide, map[string]any{"zone": "auth", "decision": "le jeton est un JWT"})
	want(t, "a decides", c, s, 0)
	c, s = b.event("PreToolUse", "Edit", edit(db, "auth/login.go"))
	want(t, "b must read it", c, s, 2, "DÉCISION", "JWT")
	c, s = b.event("PreToolUse", "Edit", edit(db, "auth/login.go"))
	want(t, "b goes on", c, s, 0)

	// Leaving withdraws intentions, not decisions.
	c, s = a.event("SessionEnd", "", nil)
	want(t, "a leaves", c, s, 0)
	c, s = actor{t, "session-c", db}.event("SessionStart", "", nil)
	want(t, "c starts", c, s, 0, "JWT", "page de connexion")
	if strings.Contains(s, "raccourcir") {
		t.Fatalf("the intention of a is still there: %q", s)
	}
}

func TestInvalidFormIsNeverPublished(t *testing.T) {
	t.Parallel()
	da, _ := worktrees(t)
	for _, in := range []map[string]any{
		{"zone": "inconnue", "pourquoi": "x"},
		{"zone": "auth", "pourquoi": "  "},
		{"zone": "auth", "pourquoi": strings.Repeat("x", maxText+1)},
		{"zone": "auth", "pourquoi": "x", "session": "someone else"},
	} {
		if c, s := (actor{t, "s", da}).event("PostToolUse", "mcp__linda__"+toolIntent, in); c != 1 || s == "" {
			t.Errorf("%v: %d %q", in, c, s)
		}
	}
	r, err := openRepo(t.Context(), da)
	if err != nil {
		t.Fatal(err)
	}
	if got, _, _ := r.space.Since(t.Context(), everything, ""); len(got) != 0 {
		t.Fatalf("published: %v", got)
	}
}

func TestBrokenSpaceNeverStopsTheWork(t *testing.T) {
	t.Parallel()
	da, _ := worktrees(t)
	if err := os.MkdirAll(filepath.Join(da, ".git", "linda", "space.jsonl"), 0o755); err != nil {
		t.Fatal(err)
	}
	c, s := actor{t, "s", da}.event("PreToolUse", "Edit", edit(da, "auth/x.go"))
	if c != 1 || s == "" {
		t.Fatalf("%d %q", c, s)
	}
}

func TestMCP(t *testing.T) {
	t.Parallel()
	in := `{"jsonrpc":"2.0","id":0,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}
{"jsonrpc":"2.0","method":"notifications/initialized"}
{"jsonrpc":"2.0","id":1,"method":"tools/list"}
{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"declare_intent","arguments":{"zone":"auth","pourquoi":"x"}}}
{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"declare_intent","arguments":{"zone":"nope","pourquoi":"x"}}}
{"jsonrpc":"2.0","id":4,"method":"nope"}
`
	var out bytes.Buffer
	if err := serveMCP([]Zone{{Name: "auth"}}, strings.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	for i, w := range []string{`"protocolVersion":"2025-06-18"`, `"enum":["auth"]`, `"isError":false`, `"isError":true`, `-32601`} {
		if len(lines) != 5 || !strings.Contains(lines[i], w) {
			t.Fatalf("%d lines, line %d lacks %s:\n%s", len(lines), i, w, out.String())
		}
	}
}
