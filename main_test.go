package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/owulveryck/au-courant/core"
	ts "github.com/owulveryck/au-courant/tuplespace"
)

type fixed []core.Subject

func (f fixed) Subjects(context.Context) ([]core.Subject, error) { return f, nil }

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
	if err := os.WriteFile(filepath.Join(a, configName), []byte(`{"subjects":[{"name":"auth","paths":["auth/"]},{"name":"db","paths":["db/*.sql"]}]}`), 0o644); err != nil {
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
	return a.send(map[string]any{"hook_event_name": name, "session_id": a.id, "cwd": a.dir, "tool_name": tool, "tool_input": input})
}

func (a actor) send(event map[string]any) (code int, said string) {
	a.t.Helper()
	name := event["hook_event_name"]
	in, _ := json.Marshal(event)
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
			E any    `json:"hookEventName"`
			C string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
		Person string `json:"systemMessage"`
	}
	err := json.Unmarshal(out.Bytes(), &msg)
	if err == nil && name == "Stop" && msg.H.E == nil {
		return 0, msg.Person
	}
	if err != nil || msg.H.E != name {
		a.t.Fatalf("%v: %v %s", name, err, out.String())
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
	intent, decide := "mcp__au-courant__"+core.ToolIntent, "mcp__au-courant__"+core.ToolDecision

	c, s := a.event("SessionStart", "", nil)
	want(t, "a starts", c, s, 0, "auth, db", core.ToolIntent)

	// No edit without an intention, and only in declared subjects.
	c, s = a.event("PreToolUse", "Edit", edit(da, "auth/new/x.go"))
	want(t, "a is held back", c, s, 2, core.ToolIntent, `"auth"`)
	c, s = a.event("PreToolUse", "Edit", edit(da, "README.md"))
	want(t, "outside any subject", c, s, 0)
	c, s = a.event("PostToolUse", intent, map[string]any{"sujet": "auth", "pourquoi": "raccourcir\nles sessions"})
	want(t, "a declares, alone", c, s, 0, "Intention publiée")
	c, s = a.event("PreToolUse", "Edit", edit(da, "auth/new/x.go"))
	want(t, "a edits", c, s, 0)
	c, s = a.event("PreToolUse", "Edit", edit(da, "db/1.sql"))
	want(t, "another subject needs another intention", c, s, 2, `"db"`)

	// b learns about a when it starts, and when it declares.
	c, s = b.event("SessionStart", "", nil)
	want(t, "b starts", c, s, 0, "raccourcir les sessions", "work-a")
	c, s = b.event("PostToolUse", intent, map[string]any{"sujet": "auth", "pourquoi": "page de connexion"})
	want(t, "b declares", c, s, 0, "raccourcir les sessions")

	// Facts and intentions reach a at its next action, once.
	c, s = b.event("PostToolUse", "Write", edit(db, "auth/login.go"))
	want(t, "b edited", c, s, 0)
	c, s = a.event("PostToolUse", "Bash", nil)
	want(t, "a hears", c, s, 0, "page de connexion", "auth/login.go", "work-b")
	c, s = a.event("UserPromptSubmit", "", nil)
	want(t, "a is not told twice", c, s, 0)

	// An unread decision holds the next edit back once.
	c, s = a.event("PostToolUse", decide, map[string]any{"sujet": "auth", "decision": "le jeton est un JWT"})
	want(t, "a decides", c, s, 0, "référence")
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

// Whoever works on a subject hears about those it follows, and only those.
func TestFollowedSubjects(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	config := `{"subjects":[{"name":"cart","follows":["catalog","later"]},{"name":"catalog","follows":["tax"]},{"name":"tax"}]}`
	if err := os.WriteFile(filepath.Join(dir, configName), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	a, b := actor{t, "session-a", dir}, actor{t, "session-b", dir}
	declare := func(who actor, tool, subject, field, text string) (int, string) {
		return who.event("PostToolUse", "mcp__au-courant__"+tool, map[string]any{"sujet": subject, field: text})
	}
	declare(a, core.ToolDecision, "catalog", "decision", "prix en centimes")
	declare(a, core.ToolDecision, "tax", "decision", "TVA à part")
	c, s := declare(b, core.ToolIntent, "cart", "pourquoi", "calculer le total")
	want(t, "b hears about the catalog", c, s, 0, "prix en centimes", "Intention publiée")
	if strings.Contains(s, "TVA") {
		t.Fatalf("the subjects followed in turn are too far: %q", s)
	}
	declare(a, core.ToolDecision, "catalog", "decision", "Price disparaît")
	c, s = b.event("PreToolUse", "Write", edit(dir, "cart.go"))
	want(t, "b must read what comes next", c, s, 2, "Price disparaît")

	// The other way round, nothing: the catalog does not depend on the cart.
	d := actor{t, "session-d", dir}
	c, s = declare(d, core.ToolIntent, "catalog", "pourquoi", "renommer")
	want(t, "d works on the catalog", c, s, 0, "Price disparaît")
	if strings.Contains(s, "calculer le total") {
		t.Fatalf("d does not follow the cart: %q", s)
	}
}

// Code that reads a file may depend on it: the session hears about its subject.
func TestReadingAFileSubscribes(t *testing.T) {
	t.Parallel()
	da, db := worktrees(t)
	a, b := actor{t, "session-a", da}, actor{t, "session-b", db}
	decide := func(text string) {
		t.Helper()
		c, s := a.event("PostToolUse", "mcp__au-courant__"+core.ToolDecision, map[string]any{"sujet": "auth", "decision": text, "remplace": []any{}})
		want(t, "a decides", c, s, 0, "Décision publiée")
	}
	decide("le jeton est un JWT")
	c, s := b.event("PostToolUse", "Read", edit(db, "README.md"))
	want(t, "a file without subject", c, s, 0)
	c, s = b.event("PostToolUse", "Read", edit(t.TempDir(), "auth/x.go"))
	want(t, "a file from elsewhere", c, s, 0)
	c, s = b.event("PostToolUse", "Read", map[string]any{"file_path": "auth/token.go"})
	want(t, "b reads, and hears what was decided", c, s, 0, "le jeton est un JWT")
	c, s = b.event("PostToolUse", "Read", edit(db, "auth/other.go"))
	want(t, "only once", c, s, 0)
	decide("Lookup disparaît")
	c, s = b.event("PreToolUse", "Write", edit(db, "cart/cart.go"))
	want(t, "b must read what comes next", c, s, 2, "Lookup disparaît")
	c, s = b.event("PreToolUse", "Edit", edit(db, "auth/token.go"))
	want(t, "reading is not declaring", c, s, 2, core.ToolIntent)
}

// The branch is read without asking Git: it must say the same.
func TestBranch(t *testing.T) {
	t.Parallel()
	da, db := worktrees(t)
	is := func(dir, branch string) {
		t.Helper()
		w, err := openWorkspace(t.Context(), dir)
		if err != nil {
			t.Fatal(err)
		}
		if w.branch != branch {
			t.Errorf("%q, want %q", w.branch, branch)
		}
	}
	is(da, "work-a")
	is(db, "work-b")
	git(t, db, "switch", "-q", "-c", "feat/été")
	is(db, "feat/été")
	git(t, db, "switch", "-q", "--detach")
	is(db, "")
	empty := t.TempDir()
	git(t, empty, "init", "-q", "-b", "unborn")
	is(empty, "unborn")
	if other := t.TempDir(); exec.Command("git", "init", "-q", "-b", "elsewhere", "--ref-format=reftable", other).Run() == nil {
		is(other, "elsewhere")
	}
}

// A file edited again and again is one fact: the space does not grow, and others
// hear about it again only if it changed since.
func TestSameFileAgain(t *testing.T) {
	t.Parallel()
	da, db := worktrees(t)
	a, b := actor{t, "session-a", da}, actor{t, "session-b", db}
	b.event("PostToolUse", "Read", edit(db, "auth/x.go"))
	for range 2 {
		for range 5 {
			a.event("PostToolUse", "Edit", edit(da, "auth/token.go"))
		}
		c, s := b.event("PostToolUse", "Bash", nil)
		want(t, "b hears", c, s, 0, "auth/token.go")
		if n := strings.Count(s, "a modifié"); n != 1 {
			t.Errorf("told %d times: %q", n, s)
		}
	}
	w, err := openWorkspace(t.Context(), da)
	if err != nil {
		t.Fatal(err)
	}
	found, _, err := w.core.Space.Since(t.Context(), ts.Pattern{"modif", ts.Any, ts.Any, ts.Any, ts.Any, ts.Any}, "")
	if err != nil || len(found) != 1 {
		t.Errorf("%v %v", found, err)
	}
}

// Many modified files are cut short, but never hide what sessions say.
func TestModifsDoNotHideADecision(t *testing.T) {
	t.Parallel()
	da, db := worktrees(t)
	a, b, late := actor{t, "session-a", da}, actor{t, "session-b", db}, actor{t, "session-c", db}
	declare := func(who actor, why string) (int, string) {
		return who.event("PostToolUse", "mcp__au-courant__"+core.ToolIntent, map[string]any{"sujet": "auth", "pourquoi": why})
	}
	declare(b, "page de connexion")
	declare(a, "changer les jetons")
	a.event("PostToolUse", "mcp__au-courant__"+core.ToolDecision, map[string]any{"sujet": "auth", "decision": "plus de mot de passe", "remplace": []any{}})
	for i := range 45 {
		a.event("PostToolUse", "Write", edit(da, fmt.Sprintf("auth/f%d.go", i)))
	}
	check := func(step, said string) {
		t.Helper()
		if n := strings.Count(said, "a modifié"); n != 40 {
			t.Errorf("%s: %d files told", step, n)
		}
		if strings.Contains(said, "auth/f4.go") || !strings.Contains(said, "auth/f5.go") {
			t.Errorf("%s: the latest files are not the ones told: %q", step, said)
		}
	}
	c, s := b.event("PreToolUse", "Edit", edit(db, "auth/login.go"))
	want(t, "b is held back, and told why", c, s, 2, "plus de mot de passe", "changer les jetons", "au-courant ls")
	check("b", s)
	c, s = declare(late, "affiche")
	want(t, "a newcomer", c, s, 0, "plus de mot de passe", "changer les jetons", "au-courant ls")
	check("newcomer", s)
}

// What no longer holds is not passed on as if it did.
func TestStaleInformation(t *testing.T) {
	t.Parallel()
	da, db := worktrees(t)
	w, err := openWorkspace(t.Context(), da)
	if err != nil {
		t.Fatal(err)
	}
	decide := func(who actor, text string, replaces ...any) (int, string) {
		return who.event("PostToolUse", "mcp__au-courant__"+core.ToolDecision, map[string]any{"sujet": "auth", "decision": text, "remplace": replaces})
	}
	named := regexp.MustCompile(`référence ([0-9a-f]{6})`)
	absent := func(step, said, word string) {
		t.Helper()
		if strings.Contains(said, word) {
			t.Fatalf("%s: %q in %q", step, word, said)
		}
	}
	a, b := actor{t, "session-a", da}, actor{t, "session-b", db}
	c, s := decide(a, "sortie en mars")
	want(t, "a decides", c, s, 0, "référence")
	march := named.FindStringSubmatch(s)[1]
	intent := "mcp__au-courant__" + core.ToolIntent
	c, s = b.event("PostToolUse", intent, map[string]any{"sujet": "auth", "pourquoi": "planning"})
	want(t, "b sees the reference", c, s, 0, march, "sortie en mars")

	// b replaces the decision of a: a hears both the new one and the end of its own.
	c, s = decide(b, "sortie en avril", march)
	want(t, "b replaces", c, s, 0, "référence")
	absent("nothing else holds", s, "Restent en vigueur")
	april := named.FindStringSubmatch(s)[1]
	c, s = a.event("PreToolUse", "Edit", edit(da, "README.md"))
	want(t, "a must read it", c, s, 2, "sortie en avril", march+" ne vaut plus")

	// A newcomer only hears what holds.
	c, s = actor{t, "session-c", db}.event("SessionStart", "", nil)
	want(t, "c starts", c, s, 0, "sortie en avril")
	absent("c starts", s, "mars")
	c, s = actor{t, "session-d", db}.event("PostToolUse", intent, map[string]any{"sujet": "auth", "pourquoi": "affiche"})
	want(t, "d joins", c, s, 0, "sortie en avril")
	absent("d joins", s, march)

	// A wrong reference does not lose the decision.
	c, s = decide(a, "sortie à Lille", march, "ffffff")
	want(t, "a mistakes", c, s, 0, "référence", march, "ffffff", "Restent en vigueur", "sortie en avril")
	for _, bad := range []any{"mars", []any{3.0}} {
		if c, s := a.event("PostToolUse", "mcp__au-courant__"+core.ToolDecision, map[string]any{"sujet": "auth", "decision": "x", "remplace": bad}); c != 0 || !strings.Contains(s, "NON PUBLIÉ") {
			t.Errorf("%v: %d %q", bad, c, s)
		}
	}
	c, s = decide(a, "sortie à Lyon", april)
	want(t, "only april goes", c, s, 0, "sortie à Lille")
	absent("only april goes", s, "avril")

	// A session that crashed three days ago is shown as such, until it is back.
	old := time.Now().Add(-73 * time.Hour).UTC().Format(time.RFC3339)
	if err := w.core.Space.Out(t.Context(), ts.Tuple{"intention", "ghost", "", "auth", "tout refaire", old}); err != nil {
		t.Fatal(err)
	}
	c, s = actor{t, "session-e", db}.event("SessionStart", "", nil)
	want(t, "a ghost", c, s, 0, "ghost, inactive depuis 3 jours", "planning")
	c, s = actor{t, "ghost", da}.event("PostToolUse", "Bash", nil)
	want(t, "it is back", c, s, 0, "sortie à Lille")
	c, s = actor{t, "session-f", db}.event("SessionStart", "", nil)
	want(t, "no longer a ghost", c, s, 0, "tout refaire")
	absent("no longer a ghost", s, "inactive")

	// Signs of life go away with the session, and are not repeated at each event.
	signs := func() int {
		found, _, err := w.core.Space.Since(t.Context(), ts.Pattern{"présence", "ghost", ts.String}, "")
		if err != nil {
			t.Fatal(err)
		}
		return len(found)
	}
	actor{t, "ghost", da}.event("PostToolUse", "Bash", nil)
	if n := signs(); n != 1 {
		t.Fatalf("%d signs of life", n)
	}
	actor{t, "ghost", da}.event("SessionEnd", "", nil)
	if n := signs(); n != 0 {
		t.Fatalf("%d signs of life after the end", n)
	}
}

func TestInvalidFormIsNeverPublished(t *testing.T) {
	t.Parallel()
	da, _ := worktrees(t)
	for _, in := range []map[string]any{
		{"sujet": "inconnue", "pourquoi": "x"},
		{"sujet": "auth", "pourquoi": "  "},
		{"sujet": "auth", "pourquoi": strings.Repeat("x", 301)},
		{"sujet": "auth", "pourquoi": "x", "session": "someone else"},
	} {
		if c, s := (actor{t, "s", da}).event("PostToolUse", "mcp__au-courant__"+core.ToolIntent, in); c != 0 || !strings.Contains(s, "NON PUBLIÉ") || strings.Contains(s, "Intention publiée") {
			t.Errorf("%v: %d %q", in, c, s)
		}
	}
	r, err := openWorkspace(t.Context(), da)
	if err != nil {
		t.Fatal(err)
	}
	if got, _, _ := r.core.Space.Since(t.Context(), core.Everything, ""); len(got) != 0 {
		t.Fatalf("published: %v", got)
	}
}

func TestBrokenSpaceNeverStopsTheWork(t *testing.T) {
	t.Parallel()
	da, _ := worktrees(t)
	if err := os.MkdirAll(filepath.Join(da, ".git", "au-courant", "space.jsonl"), 0o755); err != nil {
		t.Fatal(err)
	}
	c, s := actor{t, "s", da}.event("PreToolUse", "Edit", edit(da, "auth/x.go"))
	if c != 1 || s == "" {
		t.Fatalf("%d %q", c, s)
	}
	// But the model must not believe that it was heard.
	for tool, field := range map[string]string{core.ToolIntent: "pourquoi", core.ToolDecision: "decision"} {
		c, s = actor{t, "s", da}.event("PostToolUse", "mcp__au-courant__"+tool, map[string]any{"sujet": "auth", field: "x"})
		want(t, tool, c, s, 0, "NON PUBLIÉ", "space.jsonl")
	}
}

// noReplacement is a space that fails between a decision and what it replaces.
type noReplacement struct{ ts.Space }

func (s noReplacement) Out(ctx context.Context, t ts.Tuple) error {
	if t[0] == "remplacement" {
		return errors.New("disque plein")
	}
	return s.Space.Out(ctx, t)
}

func TestHalfPublishedDecisionIsNotSaidTwice(t *testing.T) {
	t.Parallel()
	da, _ := worktrees(t)
	w, err := openWorkspace(t.Context(), da)
	if err != nil {
		t.Fatal(err)
	}
	s := core.Session{ID: "s"}
	decide := func(text string, replaces ...any) (string, error) {
		return w.core.Declare(t.Context(), s, core.ToolDecision, map[string]any{"sujet": "auth", "decision": text, "remplace": replaces})
	}
	said, err := decide("mars")
	if err != nil {
		t.Fatal(err)
	}
	march := regexp.MustCompile(`[0-9a-f]{6}`).FindString(said)
	forget := func(st *core.State) error { *st = core.State{}; return nil }
	if err := w.core.Memory.Update(s.ID, forget); err != nil { // another turn
		t.Fatal(err)
	}
	w.core.Space = noReplacement{w.core.Space}
	said, err = decide("avril", march)
	if err == nil || !strings.Contains(said, "Décision publiée") {
		t.Fatalf("%q %v", said, err)
	}
	if told := core.NotDeclared(err); strings.Contains(told, "NON PUBLIÉ") || !strings.Contains(told, "ne la refais pas") || !strings.Contains(told, "disque plein") {
		t.Fatal(told)
	}
	announced := false
	if err := w.core.Memory.Update(s.ID, func(st *core.State) error { announced = st.Announced; return nil }); err != nil || !announced {
		t.Fatalf("it would be asked to announce it again: %v", err)
	}
}

func TestMCP(t *testing.T) {
	t.Parallel()
	in := `{"jsonrpc":"2.0","id":0,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}
{"jsonrpc":"2.0","method":"notifications/initialized"}
{"jsonrpc":"2.0","id":1,"method":"tools/list"}
{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"declare_intent","arguments":{"sujet":"auth","pourquoi":"x"}}}
{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"declare_intent","arguments":{"sujet":"nope","pourquoi":"x"}}}
{"jsonrpc":"2.0","id":4,"method":"nope"}
`
	var out bytes.Buffer
	if err := serveMCP(t.Context(), fixed{{Name: "auth"}}, time.Hour, strings.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	for i, w := range []string{`"protocolVersion":"2025-06-18"`, `"enum":["auth"]`, `pas encore publié`, `"isError":true`, `-32601`} {
		if len(lines) != 5 || !strings.Contains(lines[i], w) {
			t.Fatalf("%d lines, line %d lacks %s:\n%s", len(lines), i, w, out.String())
		}
	}
}

// Away from code: no Git, no files, external subjects and an external
// classifier. It uses the environment, so it cannot run in parallel.
func TestConversationsAboutTheSameSubject(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(configName, `{"subjects":[{"name":"budget"}]}`)
	// Talks about "lancement" if the word is there; "tranché" has an impact.
	write("classer.sh", `#!/bin/sh
in=$(cat)
case "$in" in *panne*) echo "en panne" >&2; exit 3;; *invente*) echo '{"subjects":["autre"]}'; exit;; esac
s=; i=false
case "${in%%subjects*}" in *lancement*) s='"lancement"';; esac
case "$in" in *tranch*) i=true;; esac
printf '{"subjects":[%s],"impact":%s}' "$s" "$i"
`)
	t.Setenv("AUCOURANT_CLASSIFIER", filepath.Join(dir, "classer.sh"))
	t.Setenv("AUCOURANT_SUBJECTS", `echo '[{"name":"lancement","description":"mise sur le marché"}]'`)
	a, b := actor{t, "alice", dir}, actor{t, "bob", dir}
	say := func(who actor, text string) (int, string) {
		return who.send(map[string]any{"hook_event_name": "UserPromptSubmit", "session_id": who.id, "cwd": dir, "prompt": text})
	}
	stop := func(who actor, again bool) (int, string) {
		return who.send(map[string]any{"hook_event_name": "Stop", "session_id": who.id, "cwd": dir, "last_assistant_message": "Entendu.", "stop_hook_active": again})
	}

	c, s := b.event("SessionStart", "", nil)
	want(t, "bob starts", c, s, 0, "budget, lancement")
	c, s = say(b, "prépare le planning du lancement")
	want(t, "bob is alone", c, s, 0)
	c, s = stop(b, false)
	want(t, "nothing to announce", c, s, 0)

	c, s = say(a, "on a tranché : lancement en mars")
	want(t, "alice meets bob", c, s, 0, "lancement", "bob", "travaille aussi")
	c, s = stop(a, false)
	want(t, "alice should tell", c, s, 2, core.ToolDecision, "lancement")
	c, s = stop(a, true)
	want(t, "but only once", c, s, 0)
	c, s = a.event("PostToolUse", "mcp__au-courant__"+core.ToolDecision, map[string]any{"sujet": "lancement", "decision": "le lancement est en mars"})
	want(t, "alice tells", c, s, 0, "référence")

	c, s = b.event("PreToolUse", "Write", edit(dir, "planning.md"))
	want(t, "bob must read before writing", c, s, 2, "le lancement est en mars")
	c, s = b.event("PreToolUse", "Write", edit(dir, "planning.md"))
	want(t, "bob writes", c, s, 0)

	// Someone on another subject is left alone, then catches up.
	d := actor{t, "dan", dir}
	c, s = say(d, "bonjour")
	want(t, "dan hears nothing", c, s, 0)
	c, s = say(d, "et le lancement ?")
	want(t, "dan catches up", c, s, 0, "le lancement est en mars")

	// "yes, do it" says nothing alone: the answer tells what it is about.
	answered := func(who actor, answer string) (int, string) {
		return who.send(map[string]any{"hook_event_name": "Stop", "session_id": who.id, "cwd": dir, "last_assistant_message": answer})
	}
	e := actor{t, "eve", dir}
	c, s = say(e, "oui, fais-le")
	want(t, "eve is too brief", c, s, 0)
	c, s = answered(e, "Je prépare le lancement.")
	want(t, "eve is told before she ends", c, s, 2, "le lancement est en mars")
	c, s = say(e, "merci")
	want(t, "eve is told once", c, s, 0)

	// A decision made during a long answer is read before it ends, and the
	// reminder comes in the same stop.
	c, s = a.event("PostToolUse", "mcp__au-courant__"+core.ToolDecision, map[string]any{"sujet": "lancement", "decision": "finalement en avril"})
	want(t, "alice changes the date", c, s, 0, "Restent en vigueur", "le lancement est en mars")
	c, s = answered(e, "C'est tranché pour le lancement.")
	want(t, "one stop for both", c, s, 2, "finalement en avril", "semble établir")
	c, s = answered(e, "C'est tranché pour le lancement.")
	want(t, "and only one", c, s, 0)

	// The rest does not hold anyone back: it waits for the next message.
	c, s = say(e, "encore un mot")
	want(t, "nothing new", c, s, 0)
	f := actor{t, "fay", dir}
	c, s = say(f, "le lancement ?")
	want(t, "fay arrives", c, s, 0, "finalement en avril")
	c, s = f.event("PostToolUse", "mcp__au-courant__"+core.ToolIntent, map[string]any{"sujet": "lancement", "pourquoi": "écrire l'annonce"})
	want(t, "fay has a plan", c, s, 0, "Intention publiée")
	c, s = answered(e, "Voilà.")
	want(t, "eve is not held back for a plan", c, s, 0)
	if strings.Contains(s, "écrire l'annonce") {
		t.Fatal("a plan is for the model, not the person: ", s)
	}
	c, s = say(e, "continue")
	want(t, "but hears about it", c, s, 0, "écrire l'annonce")

	// Outside the list, the person is told, and the model is not disturbed.
	c, s = say(e, "c'est tranché, on déménage")
	want(t, "no subject", c, s, 0)
	c, s = answered(e, "Entendu.")
	want(t, "the person may open one", c, s, 0, "subject open")

	// A classifier that fails or invents is reported, and stops nothing.
	c, s = say(d, "quoi de neuf ?")
	want(t, "dan is up to date", c, s, 0, "finalement en avril")
	c, s = say(d, "panne")
	want(t, "broken classifier", c, s, 1, "en panne")
	c, s = say(d, "invente")
	want(t, "inventive classifier", c, s, 1, `sujet inconnu "autre"`)
	t.Setenv("AUCOURANT_NESTED", "1")
	c, s = say(d, "panne")
	want(t, "a classifier's own hooks do nothing", c, s, 0)
}

// Alice is in Claude Code, Bob in Copilot, on the same space. It uses the
// environment, so it cannot run in parallel.
func TestCopilotSharesTheSpace(t *testing.T) {
	da, db := worktrees(t)
	a := actor{t, "alice", da}
	a.event("PostToolUse", "mcp__au-courant__"+core.ToolDecision, map[string]any{"sujet": "auth", "decision": "compte GitHub"})

	transcript := filepath.Join(t.TempDir(), "events.jsonl")
	lines := `{"type":"assistant.message","data":{"content":"ancien"}}
{"type":"user.message","data":{"content":"oui"}}
{"type":"assistant.message","data":{"content":"Je regarde.","toolRequests":[]}}
`
	classifier := filepath.Join(t.TempDir(), "classer.sh")
	for name, text := range map[string]string{transcript: lines, classifier: `#!/bin/sh
in=$(cat)
case "${in%%subjects*}" in *ancien*) exit 3;; *"de auth, tranch"*) echo '{"subjects":["auth"],"impact":true}';; *) echo '{"subjects":[]}';; esac
`} {
		if err := os.WriteFile(name, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("AUCOURANT_CLASSIFIER", classifier)
	t.Setenv("COPILOT_PROJECT_DIR", db)
	bob := func(event map[string]any) map[string]any {
		t.Helper()
		event["session_id"], event["cwd"] = "bob", db
		in, _ := json.Marshal(event)
		var out, errs bytes.Buffer
		if code := runHook(t.Context(), bytes.NewReader(in), &out, &errs); code != 0 {
			t.Fatalf("%v: code %d, %s", event, code, errs.String())
		}
		said := map[string]any{}
		if out.Len() > 0 {
			if err := json.Unmarshal(out.Bytes(), &said); err != nil {
				t.Fatal(err)
			}
		}
		return said
	}
	has := func(said map[string]any, field, word string) {
		t.Helper()
		if text, _ := said[field].(string); !strings.Contains(text, word) {
			t.Fatalf("%q not in %s of %v", word, field, said)
		}
	}
	file := map[string]any{"path": filepath.Join(db, "auth", "x.go")}
	said := bob(map[string]any{"hook_event_name": "PreToolUse", "tool_name": "Edit", "tool_input": file})
	has(said, "permissionDecision", "deny")
	has(said, "permissionDecisionReason", core.ToolIntent)

	// "yes" says nothing: the end of the answer, read in the transcript, does.
	if said = bob(map[string]any{"hook_event_name": "UserPromptSubmit", "prompt": "oui"}); len(said) != 0 {
		t.Fatal(said)
	}
	go func() { // Copilot writes the end a little late
		time.Sleep(100 * time.Millisecond)
		f, err := os.OpenFile(transcript, os.O_APPEND|os.O_WRONLY, 0)
		if err == nil {
			f.WriteString(`{"type":"assistant.message","data":{"content":"Je parle de auth, tranché."}}` + "\n" + `{"type":"hook.start","data":{"hookType":"agentStop"}}` + "\n")
			f.Close()
		}
	}()
	said = bob(map[string]any{"hook_event_name": "Stop", "transcript_path": transcript})
	has(said, "decision", "block")
	has(said, "reason", "compte GitHub")
	if again := bob(map[string]any{"hook_event_name": "UserPromptSubmit", "prompt": said["reason"]}); len(again) != 0 {
		t.Fatal("the hook answers itself: ", again)
	}

	plan := map[string]any{"hook_event_name": "PostToolUse", "tool_name": "au-courant-" + core.ToolIntent, "tool_input": map[string]any{"sujet": "auth", "pourquoi": "accueil"}}
	has(bob(plan), "additionalContext", "Intention publiée")
	if said = bob(map[string]any{"hook_event_name": "PreToolUse", "tool_name": "Edit", "tool_input": file}); len(said) != 0 {
		t.Fatal(said)
	}
	bob(map[string]any{"hook_event_name": "PostToolUse", "tool_name": "Edit", "tool_input": file})
	t.Setenv("COPILOT_PROJECT_DIR", "")
	c, s := a.event("UserPromptSubmit", "", nil)
	want(t, "alice hears bob", c, s, 0, "accueil", "auth/x.go")

	// Out of order, au-courant must not forbid the edit.
	t.Setenv("COPILOT_PROJECT_DIR", db)
	t.Setenv("AUCOURANT_SPACE", t.TempDir())
	if said = bob(map[string]any{"hook_event_name": "PreToolUse", "tool_name": "Edit", "tool_input": file}); len(said) != 0 {
		t.Fatal(said)
	}
	plan["tool_name"] = "au-courant-" + core.ToolIntent
	has(bob(plan), "additionalContext", "NON PUBLIÉ")
}

func TestSubjectsOpenAndClose(t *testing.T) {
	t.Parallel()
	da, _ := worktrees(t)
	w, err := openWorkspace(t.Context(), da)
	if err != nil {
		t.Fatal(err)
	}
	names := func() string {
		s, err := w.core.Source.Subjects(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(core.Names(s), " ")
	}
	in, client := io.Pipe()
	server, out := io.Pipe()
	defer client.Close()
	go serveMCP(t.Context(), w.core.Source, 10*time.Millisecond, in, out)
	time.Sleep(50 * time.Millisecond) // let it see the first list
	if err := w.opened.Open(t.Context(), "salon", "salon de juin"); err != nil || names() != "auth db salon" {
		t.Fatal(err, names())
	}
	if line, err := bufio.NewReader(server).ReadString('\n'); err != nil || !strings.Contains(line, "tools/list_changed") {
		t.Fatal(err, line)
	}
	if err := w.opened.Close(t.Context(), "salon"); err != nil || names() != "auth db" {
		t.Fatal(err, names())
	}
	if err := w.opened.Close(t.Context(), "auth"); err == nil {
		t.Fatal("auth comes from the file")
	}
}
