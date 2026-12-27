package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// clones returns n independent clones of one empty remote.
func clones(t *testing.T, n int) []*Space {
	t.Helper()
	base := t.TempDir()
	git(t, base, "init", "-q", "--bare", "space.git")
	var ss []*Space
	for i := range n {
		dir := filepath.Join(base, string(rune('a'+i)))
		git(t, base, "init", "-q", dir)
		git(t, dir, "remote", "add", "origin", filepath.Join(base, "space.git"))
		git(t, dir, "config", "user.name", "dev-"+string(rune('a'+i)))
		ss = append(ss, &Space{Dir: dir, Remote: "origin", Poll: 20 * time.Millisecond})
	}
	return ss
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestMatch(t *testing.T) {
	t.Parallel()
	tup := Tuple{"pr", 17.0, true}
	for _, c := range []struct {
		p    Tuple
		want bool
	}{
		{Tuple{"pr", 17.0, true}, true},
		{Tuple{"pr", Number, Bool}, true},
		{Tuple{Any, Any, Any}, true},
		{Tuple{"pr", String, true}, false},
		{Tuple{"pr", 18.0, true}, false},
		{Tuple{"pr", 17.0}, false},
	} {
		if got := Match(c.p, tup); got != c.want {
			t.Errorf("Match(%v, %v) = %v", c.p, tup, got)
		}
	}
}

func TestOutRejectsFormals(t *testing.T) {
	t.Parallel()
	if _, err := parseFields([]string{"pr", "?number"}, false); err == nil {
		t.Error("out accepted a formal")
	}
}

func TestRdKeepsInWithdraws(t *testing.T) {
	t.Parallel()
	ctx, ss := t.Context(), clones(t, 2)
	must(t, ss[0].Out(ctx, Tuple{"pr", 17.0}, 0))
	for range 2 {
		got, err := ss[1].Rdp(ctx, Tuple{"pr", Number})
		must(t, err)
		if got[1] != 17.0 {
			t.Fatalf("got %v", got)
		}
	}
	_, err := ss[1].Inp(ctx, Tuple{"pr", Number})
	must(t, err)
	if _, err := ss[0].Inp(ctx, Tuple{"pr", Number}); !errors.Is(err, ErrNoMatch) {
		t.Fatalf("second inp: %v", err)
	}
}

func TestInHasExactlyOneWinnerPerTuple(t *testing.T) {
	t.Parallel()
	const agents, tuples = 8, 5
	ctx, ss := t.Context(), clones(t, agents)
	for range tuples { // identical tuples must stay distinct
		must(t, ss[0].Out(ctx, Tuple{"tâche"}, 0))
	}
	var wins, misses int
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, s := range ss {
		wg.Go(func() {
			_, err := s.Inp(ctx, Tuple{"tâche"})
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				wins++
			case errors.Is(err, ErrNoMatch):
				misses++
			default:
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if wins != tuples || misses != agents-tuples {
		t.Fatalf("wins=%d misses=%d", wins, misses)
	}
}

func TestInWaits(t *testing.T) {
	t.Parallel()
	ctx, ss := t.Context(), clones(t, 2)
	done := make(chan error, 1)
	go func() { _, err := ss[0].In(ctx, Tuple{"go"}); done <- err }()
	time.Sleep(100 * time.Millisecond)
	select {
	case err := <-done:
		t.Fatalf("in returned early: %v", err)
	default:
	}
	must(t, ss[1].Out(ctx, Tuple{"go"}, 0))
	must(t, <-done)

	short, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()
	if _, err := ss[0].In(short, Tuple{"never"}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timeout: %v", err)
	}
}

func TestLockHasOneHolderAndOneToken(t *testing.T) {
	t.Parallel()
	ctx, ss := t.Context(), clones(t, 6)
	var mu sync.Mutex
	var wg sync.WaitGroup
	var winners []string
	for _, s := range ss {
		wg.Go(func() {
			err := s.Lock(ctx, "migration", s.Dir, "b", time.Hour)
			var he *HeldError
			if err == nil {
				mu.Lock()
				winners = append(winners, s.Dir)
				mu.Unlock()
			} else if !errors.As(err, &he) {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if len(winners) != 1 {
		t.Fatalf("winners: %v", winners)
	}
	if err := ss[0].Unlock(ctx, "migration", "someone else", "b"); !errors.Is(err, ErrNoMatch) {
		t.Fatalf("unlock by a stranger: %v", err)
	}
	must(t, ss[0].Unlock(ctx, "migration", winners[0], "b"))
	must(t, ss[1].initLock(ctx, "migration")) // must not mint a second token
	es, err := ss[0].Find(ctx, Tuple{free, "migration"})
	must(t, err)
	if len(es) != 1 {
		t.Fatalf("tokens: %d", len(es))
	}
}

func TestExpiredLockCanBeTakenOver(t *testing.T) {
	t.Parallel()
	ctx, ss := t.Context(), clones(t, 2)
	must(t, ss[0].Lock(ctx, "env", "crashed", "b", time.Millisecond))
	time.Sleep(5 * time.Millisecond)
	must(t, ss[1].Lock(ctx, "env", "next", "b", time.Millisecond))
	time.Sleep(5 * time.Millisecond)
	n, err := ss[0].Sweep(ctx)
	must(t, err)
	es, err := ss[0].Find(ctx, Tuple{free, "env"})
	must(t, err)
	if n != 1 || len(es) != 1 {
		t.Fatalf("swept=%d tokens=%d", n, len(es))
	}
}

func hook(t *testing.T, event, dir, id, file string) (int, string, string) {
	t.Helper()
	in, _ := json.Marshal(map[string]any{
		"session_id": id, "cwd": dir, "tool_input": map[string]string{"file_path": file},
	})
	var out, errb bytes.Buffer
	code := runHook(t.Context(), event, bytes.NewReader(in), &out, &errb)
	return code, out.String(), errb.String()
}

// ok runs a hook that must succeed and returns its output.
func ok(t *testing.T, event, dir, id, file string) string {
	t.Helper()
	code, out, e := hook(t, event, dir, id, file)
	if code != 0 {
		t.Fatalf("%s %s: %d %s", event, id, code, e)
	}
	return out
}

// team returns two clones with a main branch, each on its own branch.
func team(t *testing.T) (*Space, string, string) {
	t.Helper()
	ss := clones(t, 2)
	a, b := ss[0].Dir, ss[1].Dir
	for _, d := range []string{a, b} {
		git(t, d, "config", "user.email", "dev@example.invalid")
	}
	git(t, a, "checkout", "-q", "-b", "main")
	must(t, os.WriteFile(filepath.Join(a, configName), []byte(`{"refresh":"0s","zones":[{"name":"auth","paths":["auth/"]}]}`), 0o644))
	git(t, a, "add", ".")
	git(t, a, "commit", "-q", "-m", "init")
	git(t, a, "push", "-q", "origin", "main")
	git(t, filepath.Join(filepath.Dir(a), "space.git"), "symbolic-ref", "HEAD", "refs/heads/main")
	git(t, b, "fetch", "-q", "origin")
	git(t, b, "checkout", "-q", "-b", "b-work", "origin/main")
	git(t, a, "checkout", "-q", "-b", "a-work")
	return ss[0], a, b
}

func count(t *testing.T, s *Space, p Tuple) int {
	t.Helper()
	es, err := s.Find(t.Context(), p)
	must(t, err)
	return len(es)
}

func TestBranchStaysVisibleUntilItIsDone(t *testing.T) {
	t.Parallel()
	s, a, b := team(t)
	fa, fb := filepath.Join(a, "auth", "new", "x.go"), filepath.Join(b, "auth", "y.go")

	ok(t, "session-start", a, "sa", "")
	if out := ok(t, "pre-tool-use", a, "sa", fa); out != "" {
		t.Fatalf("a is alone: %q", out)
	}
	ok(t, "session-end", a, "sa", "")
	if n := count(t, s, anySession); n != 0 {
		t.Fatalf("sessions left: %d", n)
	}

	// Alice's session is over, her branch is not merged: b must hear about it.
	if out := ok(t, "session-start", b, "sb", ""); !strings.Contains(out, "a-work") {
		t.Fatalf("start b: %q", out)
	}
	out := ok(t, "pre-tool-use", b, "sb", fb)
	var msg struct {
		H struct {
			E string `json:"hookEventName"`
			C string `json:"additionalContext"`
			D string `json:"permissionDecision"`
		} `json:"hookSpecificOutput"`
	}
	must(t, json.Unmarshal([]byte(out), &msg))
	if msg.H.E != "PreToolUse" || !strings.Contains(msg.H.C, "a-work") || msg.H.D != "" {
		t.Fatalf("edit b: %+v", msg)
	}
	if out := ok(t, "pre-tool-use", b, "sb", fb); out != "" {
		t.Fatalf("told twice: %q", out)
	}
	if out := ok(t, "pre-tool-use", b, "sb", filepath.Join(b, "doc.md")); out != "" {
		t.Fatalf("outside any zone: %q", out)
	}

	// Never pushed: absence from the remote means nothing yet.
	must(t, s.Out(t.Context(), Tuple{depends, "b-work", "a-work"}, 0))
	_, err := s.Sweep(t.Context())
	must(t, err)
	if n := count(t, s, Tuple{touches, "auth", "a-work", String, false}); n != 1 {
		t.Fatalf("unpushed branch: %d", n)
	}
	git(t, a, "push", "-q", "origin", "a-work")
	_, err = s.Sweep(t.Context())
	must(t, err)
	if n := count(t, s, Tuple{touches, "auth", "a-work", String, true}); n != 1 {
		t.Fatalf("pushed branch: %d", n)
	}
	// Merged on the server and deleted: everything about it goes away.
	git(t, a, "push", "-q", "origin", "--delete", "a-work")
	n, err := s.Sweep(t.Context())
	must(t, err)
	if n != 2 || count(t, s, Tuple{touches, "auth", "a-work", String, Bool}) != 0 || count(t, s, anyDepends) != 0 {
		t.Fatalf("deleted branch still there (n=%d)", n)
	}
	if count(t, s, Tuple{touches, "auth", "b-work", String, Bool}) != 1 {
		t.Fatal("b-work must stay")
	}
	done, err := s.Done(t.Context(), "b-work")
	must(t, err)
	if done != 1 {
		t.Fatalf("done: %d", done)
	}
}

func TestTwoSessionsOnTheSameBranch(t *testing.T) {
	t.Parallel()
	s, a, _ := team(t)
	f := filepath.Join(a, "auth", "x.go")
	ok(t, "session-start", a, "s1", "")
	ok(t, "session-start", a, "s2", "")
	if out := ok(t, "pre-tool-use", a, "s1", f); !strings.Contains(out, "autre session") {
		t.Fatalf("s1: %q", out)
	}
	ok(t, "pre-tool-use", a, "s2", f)
	if n := count(t, s, anyTouch); n != 1 {
		t.Fatalf("one branch, one tuple: %d", n)
	}
	// Changing branch moves the session; the default branch is not recorded.
	git(t, a, "checkout", "-q", "main")
	ok(t, "pre-tool-use", a, "s1", f)
	if count(t, s, Tuple{session, "s1", String, "main"}) != 1 || count(t, s, anyTouch) != 1 {
		t.Fatal("switch to main")
	}
}

func TestUnreachableRemoteOnlyWarns(t *testing.T) {
	t.Parallel()
	_, a, _ := team(t)
	git(t, a, "remote", "set-url", "origin", filepath.Join(a, "nowhere"))
	if code, _, e := hook(t, "pre-tool-use", a, "s", filepath.Join(a, "auth", "x.go")); code != 1 || e == "" {
		t.Fatalf("%d %q", code, e)
	}
}
