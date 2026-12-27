package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/owulveryck/au-courant/core"
)

// machineOf is a clone of its own: it shares nothing with others but a remote.
type machineOf struct {
	t   *testing.T
	dir string
}

func (m machineOf) run(wantCode int, args ...string) string {
	m.t.Helper()
	self, err := os.Executable()
	if err != nil {
		m.t.Fatal(err)
	}
	cmd := exec.Command(self, args...)
	cmd.Dir = m.dir
	cmd.Env = append(os.Environ(), "AUCOURANT_TEST_COMMAND=1", "AUCOURANT_SPACE=", "AUCOURANT_SUBJECTS=", "AUCOURANT_CLASSIFIER=", "COPILOT_PROJECT_DIR=")
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	cmd.Run()
	if code := cmd.ProcessState.ExitCode(); code != wantCode {
		m.t.Fatalf("%v: code %d, want %d: %s", args, code, wantCode, out.String())
	}
	return out.String()
}

// hook runs one hook in a process of its own.
func (m machineOf) hook(session, event, tool string, input map[string]any) string {
	m.t.Helper()
	in, _ := json.Marshal(map[string]any{"hook_event_name": event, "session_id": session, "cwd": m.dir, "tool_name": tool, "tool_input": input})
	said, code := process(m.t, 0, nil, in)
	if code == 1 {
		m.t.Errorf("%s %s: %s", event, tool, said)
	}
	return said
}

func (m machineOf) decide(session, text string) {
	m.t.Helper()
	has(m.t, m.hook(session, "PostToolUse", "mcp__au-courant__"+core.ToolDecision, map[string]any{"sujet": "auth", "decision": text, "remplace": []any{}}), "Décision publiée")
}

// machines returns n clones of one new remote. The sharing is off.
func machines(t *testing.T, n int) (remote string, all []machineOf) {
	t.Helper()
	a, _ := worktrees(t)
	base := t.TempDir()
	remote = filepath.Join(base, "remote.git")
	git(t, base, "clone", "-q", "--bare", a, remote)
	for i := range n {
		dir := filepath.Join(base, fmt.Sprint("clone", i))
		git(t, base, "clone", "-q", remote, dir)
		if i == 0 { // an address may be relative
			git(t, dir, "remote", "set-url", "origin", "../remote.git")
		}
		all = append(all, machineOf{t, dir})
	}
	t.Cleanup(func() { // the background processes see it, and stop
		for _, m := range all {
			os.Remove(filepath.Join(m.dir, ".git", "au-courant", "share.json"))
			if lock, err := os.Open(filepath.Join(m.dir, ".git", "au-courant", "share-run.lock")); err == nil {
				syscall.Flock(int(lock.Fd()), syscall.LOCK_EX)
				lock.Close()
			}
		}
	})
	return remote, all
}

func eventually(t *testing.T, what string, f func() bool) {
	t.Helper()
	for start := time.Now(); time.Since(start) < 8*time.Second; time.Sleep(100 * time.Millisecond) {
		if f() {
			return
		}
	}
	t.Fatal("never happened: ", what)
}

// Nobody runs a command: hooks alone carry a decision to the other machine.
func TestSharedByHooksAlone(t *testing.T) {
	t.Parallel()
	_, m := machines(t, 2)
	a, b := m[0], m[1]
	has(t, a.run(0, "share", "on"), "Partage actif par origin")
	has(t, b.run(0, "share", "on"), "Partage actif par origin")
	b.hook("bob", "PostToolUse", "Read", edit(b.dir, "auth/x.go"))
	a.decide("alice", "tokens last an hour")

	eventually(t, "alice's decision leaves", func() bool {
		b.run(0, "share", "now")
		return strings.Contains(b.run(0, "ls"), "tokens last an hour")
	})
	said := b.hook("bob", "PreToolUse", "Write", edit(b.dir, "README.md"))
	has(t, said, "tokens last an hour", "Édition en attente")
	if again := b.hook("bob", "PreToolUse", "Write", edit(b.dir, "README.md")); again != "" {
		t.Errorf("told twice: %s", again)
	}
	has(t, b.run(0, "share"), "1 autre(s)", "Dernier échange réussi")

	// Someone who comes later knows from the first moment.
	a.decide("alice", "and refresh tokens a day")
	eventually(t, "the second one leaves", func() bool {
		return strings.Contains(b.hook("carol", "SessionStart", "", nil), "and refresh tokens a day")
	})
	// What ends there ends here.
	a.hook("alice", "PostToolUse", "mcp__au-courant__"+core.ToolIntent, map[string]any{"sujet": "auth", "pourquoi": "rotate the keys"})
	a.run(0, "share", "now")
	b.run(0, "share", "now")
	has(t, b.run(0, "ls"), "rotate the keys")
	a.hook("alice", "SessionEnd", "", nil)
	a.run(0, "share", "now")
	b.run(0, "share", "now")
	if left := b.run(0, "ls"); strings.Contains(left, "rotate the keys") || !strings.Contains(left, "tokens last an hour") {
		t.Errorf("left: %s", left)
	}
}

// Machines write and share all at once. Each session hears of every decision,
// once, and the remote keeps one ref per machine and no branch.
func TestMachinesAtTheSameTime(t *testing.T) {
	t.Parallel()
	refs := func(remote string) string {
		t.Helper()
		out, err := exec.Command("git", "--git-dir", remote, "for-each-ref").Output()
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}
	const n, rounds = 3, 4
	remote, m := machines(t, n)
	heard := make([]string, n)
	for i := range n {
		m[i].run(0, "share", "on")
		m[i].hook(fmt.Sprint("s", i), "PostToolUse", "Read", edit(m[i].dir, "auth/x.go"))
	}
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			for r := range rounds {
				m[i].decide(fmt.Sprint("other", i), fmt.Sprintf("decision %d-%d.", i, r))
				m[i].run(0, "share", "now")
				heard[i] += m[i].hook(fmt.Sprint("s", i), "PostToolUse", "Bash", nil)
			}
		})
	}
	wg.Wait()
	for i := range n {
		m[i].run(0, "share", "now")
		heard[i] += m[i].hook(fmt.Sprint("s", i), "PostToolUse", "Bash", nil)
	}
	for i := range n {
		for j := range n {
			for r := range rounds {
				if text := fmt.Sprintf("decision %d-%d.", j, r); strings.Count(heard[i], text) != 1 {
					t.Errorf("machine %d heard %q %d times", i, text, strings.Count(heard[i], text))
				}
			}
		}
	}
	out, err := exec.Command("git", "--git-dir", remote, "for-each-ref", "--format=%(refname) %(authorname) %(authoremail)").Output()
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(out), "refs/au-courant/v1/"); got != n {
		t.Errorf("%d refs: %s", got, out)
	}
	for line := range strings.Lines(string(out)) {
		if strings.HasPrefix(line, "refs/au-courant/") && !strings.Contains(line, "au-courant <au-courant@localhost>") {
			t.Errorf("says who it is: %s", line)
		}
	}
	// Nothing new, nothing sent.
	before := refs(remote)
	time.Sleep(1100 * time.Millisecond) // the time of a commit is in seconds
	for i := range n {
		m[i].run(0, "share", "now")
	}
	if after := refs(remote); after != before {
		t.Errorf("sent for nothing: %s then %s", before, after)
	}
	// The clones show nothing of it either.
	if out, _ := exec.Command("git", "-C", m[0].dir, "for-each-ref", "refs/au-courant").Output(); len(out) > 0 {
		t.Errorf("refs in the clone: %s", out)
	}
}

func TestShareOffTakesEverythingBack(t *testing.T) {
	t.Parallel()
	remote, m := machines(t, 2)
	a, b := m[0], m[1]
	has(t, a.run(0, "share"), "Partage inactif")
	has(t, a.run(2, "share", "off"), "pas actif")
	has(t, a.run(2, "share", "on", "nowhere"), "aucun dépôt distant")
	a.decide("alice", "from alice")
	b.decide("bob", "from bob")
	has(t, a.run(0, "share", "on"), "éléments déjà présents", "pas pu vérifier")
	has(t, a.run(2, "share", "on"), "déjà actif")
	b.run(0, "share", "on")
	a.run(0, "share", "now")
	has(t, a.run(0, "ls"), "from alice", "from bob")

	// The remote is away: nobody is prevented from working, and it is said.
	if err := os.Rename(remote, remote+".away"); err != nil {
		t.Fatal(err)
	}
	has(t, a.run(2, "share", "off"), "le partage reste actif")
	in, _ := json.Marshal(map[string]any{"hook_event_name": "SessionStart", "session_id": "carol", "cwd": a.dir})
	said, code := process(t, 0, nil, in)
	if code != 0 {
		t.Errorf("code %d", code)
	}
	has(t, said, "from bob", "partage :")
	a.decide("alice", "while it was away")
	has(t, a.run(0, "share"), "Le dernier a échoué")
	if err := os.Rename(remote+".away", remote); err != nil {
		t.Fatal(err)
	}
	a.run(0, "share", "now")
	b.run(0, "share", "now")
	has(t, b.run(0, "ls"), "while it was away")

	has(t, a.run(0, "share", "off"), "Partage arrêté")
	if left := a.run(0, "ls"); strings.Contains(left, "from bob") || !strings.Contains(left, "from alice") {
		t.Errorf("a keeps its own, and only that: %s", left)
	}
	b.run(0, "share", "now")
	if left := b.run(0, "ls"); strings.Contains(left, "alice") || !strings.Contains(left, "from bob") {
		t.Errorf("b keeps its own, and only that: %s", left)
	}
}

// A hook that checks what leaves the machine has the last word.
func TestPrePushHookIsObeyed(t *testing.T) {
	t.Parallel()
	remote, m := machines(t, 1)
	hooks := filepath.Join(m[0].dir, ".git", "hooks")
	if err := os.MkdirAll(hooks, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hooks, "pre-push"), []byte("#!/bin/sh\necho not allowed >&2\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	m[0].decide("alice", "a secret")
	has(t, m[0].run(2, "share", "on"), "pas activé", "not allowed")
	has(t, m[0].run(0, "share"), "Partage inactif")
	if out, err := exec.Command("git", "--git-dir", remote, "for-each-ref", "refs/au-courant").Output(); err != nil || len(out) > 0 {
		t.Errorf("%s %v", out, err)
	}
}

// A subject opened on another machine is closed there.
func TestSubjectFromElsewhere(t *testing.T) {
	t.Parallel()
	_, m := machines(t, 2)
	for _, x := range m {
		x.run(0, "share", "on")
	}
	m[0].run(0, "subject", "open", "launch", "going to market")
	m[0].run(0, "share", "now")
	m[1].run(0, "share", "now")
	has(t, m[1].run(0, "subject"), "launch : going to market")
	has(t, m[1].run(2, "subject", "close", "launch"), "autre machine")
	m[0].run(0, "subject", "close", "launch")
	m[0].run(0, "share", "now")
	m[1].run(0, "share", "now")
	if said := m[1].run(0, "subject"); strings.Contains(said, "launch") {
		t.Error(said)
	}
}

// Nothing is sent as long as nobody asked for it, nor from a space that several
// clones may use.
func TestSharingIsAskedFor(t *testing.T) {
	t.Parallel()
	remote, m := machines(t, 1)
	m[0].hook("alice", "SessionStart", "", nil)
	m[0].decide("alice", "a secret")
	has(t, m[0].run(2, "share", "now"), "pas actif")
	if out, err := exec.Command("git", "--git-dir", remote, "for-each-ref", "refs/au-courant").Output(); err != nil || len(out) > 0 {
		t.Errorf("%s %v", out, err)
	}
	if _, err := os.Stat(filepath.Join(m[0].dir, ".git", "au-courant", "share-run.lock")); err == nil {
		t.Error("something runs in the background")
	}
	run := commands(t, `{}`)
	has(t, run(2, "share", "on"), "dépôt Git")
	run = commands(t, `{}`, "AUCOURANT_SPACE="+filepath.Join(t.TempDir(), "space"))
	has(t, run(2, "share", "on"), "AUCOURANT_SPACE")
}

// It changes a variable, so it cannot run in parallel.
func TestPublicRepository(t *testing.T) {
	asked := ""
	code := 0
	gitHub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.Path
		w.WriteHeader(code)
	}))
	defer gitHub.Close()
	defer func(before string) { gitHubURL = before }(gitHubURL)
	gitHubURL = gitHub.URL + "/"
	for url, path := range map[string]string{
		"git@github.com:some/repo.git":              "/some/repo.git/info/refs",
		"https://github.com/some/repo":              "/some/repo.git/info/refs",
		"https://user:secret@github.com/some/re.po": "/some/re.po.git/info/refs",
		"ssh://git@github.com/some/repo.git":        "/some/repo.git/info/refs",
		"git@gitlab.com:some/repo.git":              "",
		"https://github.com.evil.example/some/repo": "",
		"/some/repo.git":                            "",
	} {
		for c, want := range map[int]visible{200: isPublic, 401: isPrivate, 404: isPrivate, 500: unknown} {
			asked, code = "", c
			if path == "" {
				want = unknown
			}
			if got := visibility(t.Context(), url); got != want || asked != path {
				t.Errorf("%s, %d: %v, asked %q", url, c, got, asked)
			}
		}
	}

	// A public one asks for a second thought.
	_, m := machines(t, 1)
	git(t, m[0].dir, "remote", "set-url", "origin", "git@github.com:some/repo.git")
	w, err := openWorkspace(t.Context(), m[0].dir)
	if err != nil {
		t.Fatal(err)
	}
	code = 200
	var out bytes.Buffer
	if err := shareOn(t.Context(), w.share, nil, &out); err == nil || !strings.Contains(err.Error(), "public") {
		t.Errorf("%v %s", err, out.String())
	}
	if c, err := w.share.Config(); c != nil || err != nil {
		t.Error("it is on: ", c, err)
	}
}
