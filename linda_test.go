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
	if _, err := parseFields([]string{"pr", "?number"}, false); err == nil {
		t.Error("out accepted a formal")
	}
}

func TestRdKeepsInWithdraws(t *testing.T) {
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

func TestZoneHasOneHolderAndOneToken(t *testing.T) {
	ctx, ss := t.Context(), clones(t, 6)
	var wg sync.WaitGroup
	for _, s := range ss {
		wg.Go(func() {
			if err := s.InitZone(ctx, "auth"); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	var mu sync.Mutex
	var winners []string
	for _, s := range ss {
		wg.Go(func() {
			_, err := s.Acquire(ctx, "auth", s.Dir, "u", time.Hour)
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
	must(t, ss[0].InitZone(ctx, "auth")) // must not mint a second token
	must(t, ss[0].Leave(ctx, winners[0]))
	es, err := ss[0].Find(ctx, Tuple{free, "auth"})
	must(t, err)
	if len(es) != 1 {
		t.Fatalf("tokens: %d", len(es))
	}
}

func TestExpiredLeaseCanBeTakenOver(t *testing.T) {
	ctx, ss := t.Context(), clones(t, 2)
	must(t, ss[0].InitZone(ctx, "auth"))
	_, err := ss[0].Acquire(ctx, "auth", "crashed", "u", time.Millisecond)
	must(t, err)
	time.Sleep(5 * time.Millisecond)
	_, err = ss[1].Acquire(ctx, "auth", "next", "u", time.Millisecond)
	must(t, err)
	time.Sleep(5 * time.Millisecond)
	n, err := ss[0].Collect(ctx)
	must(t, err)
	es, err := ss[0].Find(ctx, Tuple{free, "auth"})
	must(t, err)
	if n != 1 || len(es) != 1 {
		t.Fatalf("collected=%d tokens=%d", n, len(es))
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

func TestHooks(t *testing.T) {
	ctx, ss := t.Context(), clones(t, 2)
	a, b := ss[0].Dir, ss[1].Dir
	for _, d := range []string{a, b} {
		must(t, os.WriteFile(filepath.Join(d, configName), []byte(`{"zones":[{"name":"auth","paths":["auth/"]}]}`), 0o644))
	}
	must(t, ss[0].InitZone(ctx, "auth"))

	if code, out, e := hook(t, "session-start", a, "sess-a", ""); code != 0 || out != "" {
		t.Fatalf("start a: %d %q %q", code, out, e)
	}
	if code, out, e := hook(t, "session-start", b, "sess-b", ""); code != 0 || !strings.Contains(out, "sess-a") || strings.Contains(out, "sess-b") {
		t.Fatalf("start b: %d %q %q", code, out, e)
	}
	target := func(d string) string { return filepath.Join(d, "auth", "new", "token.go") }
	for range 2 { // the second call is served by the cache
		if code, _, e := hook(t, "pre-tool-use", a, "sess-a", target(a)); code != exitOK {
			t.Fatalf("a: %d %s", code, e)
		}
	}
	if code, _, e := hook(t, "pre-tool-use", b, "sess-b", target(b)); code != exitBlock || !strings.Contains(e, "dev-a") {
		t.Fatalf("b must be refused: %d %s", code, e)
	}
	// A second session of the same developer is a different holder.
	if code, _, _ := hook(t, "pre-tool-use", a, "sess-a2", target(a)); code != exitBlock {
		t.Fatalf("a2 must be refused: %d", code)
	}
	if code, _, e := hook(t, "pre-tool-use", b, "sess-b", filepath.Join(b, "doc.md")); code != exitOK {
		t.Fatalf("outside any zone: %d %s", code, e)
	}
	if code, _, e := hook(t, "session-end", a, "sess-a", ""); code != exitOK {
		t.Fatalf("end: %d %s", code, e)
	}
	if code, _, e := hook(t, "pre-tool-use", b, "sess-b", target(b)); code != exitOK {
		t.Fatalf("b after release: %d %s", code, e)
	}
	git(t, a, "remote", "set-url", "origin", filepath.Join(a, "nowhere"))
	if code, _, _ := hook(t, "pre-tool-use", a, "sess-a", target(a)); code != exitWarn {
		t.Fatalf("an unreachable remote must not block: %d", code)
	}
}
