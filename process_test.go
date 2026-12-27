package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/owulveryck/au-courant/adapter/local"
	"github.com/owulveryck/au-courant/core"
)

// speaking is the moment when a hook starts to say something.
const speaking = time.Duration(-1)

// process runs one hook as an agent does: in a process of its own. It is killed
// after a while, or when it starts speaking; 0 lets it live.
func process(t *testing.T, kill time.Duration, env []string, event []byte) (said string, code int) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Error(err)
		return "", 1
	}
	cmd := exec.Command(self, "hook")
	cmd.Env = append(os.Environ(), "AUCOURANT_TEST_COMMAND=1", "AUCOURANT_SPACE=", "AUCOURANT_SUBJECTS=", "AUCOURANT_CLASSIFIER=", "COPILOT_PROJECT_DIR=")
	cmd.Env = append(cmd.Env, env...)
	cmd.Stdin = bytes.NewReader(event)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if kill == speaking { // writing where nobody reads is fatal
		r, w, err := os.Pipe()
		if err != nil {
			t.Error(err)
			return "", 1
		}
		r.Close()
		defer w.Close()
		cmd.Stdout, cmd.Stderr = w, w
	}
	if err := cmd.Start(); err != nil {
		t.Error(err)
		return "", 1
	}
	if kill > 0 {
		timer := time.AfterFunc(kill, func() { cmd.Process.Kill() })
		defer timer.Stop()
	}
	cmd.Wait()
	return out.String(), cmd.ProcessState.ExitCode() // -1 if killed
}

// later makes as if the hooks of a session that were killed had been so long ago.
func later(t *testing.T, w *workspace, session string) {
	t.Helper()
	err := w.core.Memory.Update(session, func(st *core.State) error {
		for i := range st.Telling {
			st.Telling[i].At = time.Time{}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Several agents work at once, each with several hooks at once, and up to half
// of the hooks are killed, at any moment or when they start speaking. Whoever is left hears of every decision.
func TestProcessesKilledAtAnyMoment(t *testing.T) {
	t.Parallel()
	const agents, hooks, rounds = 4, 2, 12
	da, db := worktrees(t)
	event := func(who int, name, tool string, input map[string]any) []byte {
		in, _ := json.Marshal(map[string]any{"hook_event_name": name, "session_id": fmt.Sprint("agent-", who), "cwd": []string{da, db}[who%2], "tool_name": tool, "tool_input": input})
		return in
	}
	start := time.Now()
	for who := range agents {
		if said, code := process(t, 0, nil, event(who, "PostToolUse", "Read", edit([]string{da, db}[who%2], "auth/x.go"))); code != 0 {
			t.Fatal(code, said)
		}
	}
	usual := time.Since(start) / agents // how long a hook takes on this machine

	var mu sync.Mutex
	heard := make([]string, agents)
	killed := 0
	var wg sync.WaitGroup
	for who := range agents {
		for hook := range hooks {
			wg.Go(func() {
				for round := range rounds {
					in := event(who, "PostToolUse", "Bash", nil)
					switch round % 3 {
					case 0:
						in = event(who, "PostToolUse", "mcp__au-courant__"+core.ToolDecision, map[string]any{"sujet": "auth", "decision": fmt.Sprintf("decision %d-%d-%d.", who, hook, round), "remplace": []any{}})
					case 1:
						in = event(who, "PreToolUse", "Write", edit([]string{da, db}[who%2], "README.md"))
					}
					var kill time.Duration
					switch rand.IntN(6) {
					case 0, 1:
						kill = 1 + rand.N(2*usual)
					case 2:
						kill = speaking
					}
					said, code := process(t, kill, nil, in)
					mu.Lock()
					heard[who] += said
					if code == -1 {
						killed++
					} else if code == 1 {
						t.Errorf("a hook failed: %s", said)
					}
					mu.Unlock()
				}
			})
		}
	}
	wg.Wait()

	w, err := openWorkspace(t.Context(), da)
	if err != nil {
		t.Fatal(err)
	}
	for who := range agents {
		later(t, w, fmt.Sprint("agent-", who))
		said, code := process(t, 0, nil, event(who, "PostToolUse", "Bash", nil))
		if code != 0 {
			t.Fatal(code, said)
		}
		heard[who] += said
	}
	tuples, _, err := w.core.Space.Since(t.Context(), core.Everything, "")
	if err != nil {
		t.Fatal(err)
	}
	decisions := 0
	for _, u := range tuples {
		if u[0] != "décision" {
			continue
		}
		decisions++
		for who := range agents {
			if u[1] != fmt.Sprint("agent-", who) && !strings.Contains(heard[who], u[4].(string)) {
				t.Errorf("agent-%d never heard of %q", who, u[4])
			}
		}
	}
	// Those that were not killed must have published: some always do.
	if damaged, err := w.core.Space.(*local.Space).Damaged(); decisions == 0 || damaged != 0 || err != nil {
		t.Errorf("%d decisions, %d damaged lines, %v", decisions, damaged, err)
	}
	t.Logf("%d hooks killed out of %d, %d decisions", killed, agents*hooks*rounds, decisions)
}

type closed struct{}

func (closed) Write([]byte) (int, error) { return 0, errors.New("closed") }

// An agent that did not get the answer of a hook gets it again, and only once.
func TestUnheardNewsIsToldAgain(t *testing.T) {
	t.Parallel()
	da, db := worktrees(t)
	a, b := actor{t, "session-a", da}, actor{t, "session-b", db}
	b.event("PostToolUse", "Read", edit(db, "auth/x.go"))
	a.event("PostToolUse", "mcp__au-courant__"+core.ToolDecision, map[string]any{"sujet": "auth", "decision": "tokens last an hour", "remplace": []any{}})

	in, _ := json.Marshal(map[string]any{"hook_event_name": "PostToolUse", "session_id": b.id, "cwd": db, "tool_name": "Bash"})
	runHook(t.Context(), bytes.NewReader(in), closed{}, closed{})
	c, s := b.event("PostToolUse", "Bash", nil)
	want(t, "the first hook may still be speaking", c, s, 0)
	w, err := openWorkspace(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	later(t, w, b.id)
	c, s = b.event("PreToolUse", "Write", edit(db, "README.md"))
	want(t, "told again, before an edit", c, s, 2, "tokens last an hour")
	later(t, w, b.id)
	c, s = b.event("PreToolUse", "Write", edit(db, "README.md"))
	want(t, "and once", c, s, 0)
}

// The events in testdata were sent by the real tools (Claude Code, and Copilot
// 1.0.129) for the same small task. Only paths and identifiers were changed.
func TestRecordedEvents(t *testing.T) {
	t.Parallel()
	for _, tool := range []string{"claude", "copilot"} {
		t.Run(tool, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			git(t, dir, "init", "-q", "-b", "main")
			if err := os.MkdirAll(filepath.Join(dir, "auth"), 0o700); err != nil {
				t.Fatal(err)
			}
			asked := filepath.Join(t.TempDir(), "asked")
			classifier := filepath.Join(t.TempDir(), "classify.sh")
			for name, text := range map[string]string{
				filepath.Join(dir, configName): `{"subjects":[{"name":"auth","paths":["auth/"]}]}`,
				classifier:                     "#!/bin/sh\ncat >> '" + asked + "'\necho '{\"subjects\":[]}'\n",
			} {
				if err := os.WriteFile(name, []byte(text), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			transcript, err := filepath.Abs("testdata/events/copilot-transcript.jsonl")
			if err != nil {
				t.Fatal(err)
			}
			log, err := os.ReadFile("testdata/events/" + tool + ".jsonl")
			if err != nil {
				t.Fatal(err)
			}
			text := strings.NewReplacer("DIR", dir, "TRANSCRIPT", transcript).Replace(string(log))
			env := []string{"AUCOURANT_CLASSIFIER=" + classifier}
			if tool == "copilot" {
				env = append(env, "COPILOT_PROJECT_DIR="+dir)
			}
			w, err := openWorkspace(t.Context(), dir)
			if err != nil {
				t.Fatal(err)
			}
			a := actor{t, "alice", dir}
			a.event("PostToolUse", "mcp__au-courant__"+core.ToolDecision, map[string]any{"sujet": "auth", "decision": "tokens last an hour", "remplace": []any{}})

			said := map[string]string{}
			var left []string // what the session leaves just before it ends
			for line := range strings.Lines(text) {
				var e struct {
					Event string `json:"hook_event_name"`
					Tool  string `json:"tool_name"`
				}
				if err := json.Unmarshal([]byte(line), &e); err != nil {
					t.Fatal(err)
				}
				if e.Event == "SessionEnd" {
					tuples, _, err := w.core.Space.Since(t.Context(), core.Everything, "")
					if err != nil {
						t.Fatal(err)
					}
					for _, u := range tuples {
						if u[1] == "SESSION" {
							left = append(left, fmt.Sprint(u[0], " ", u[3], " ", u[4]))
						}
					}
				}
				out, code := process(t, 0, env, []byte(line))
				if code != 0 {
					t.Errorf("%s %s: code %d, %s", e.Event, e.Tool, code, out)
				}
				said[e.Event+" "+e.Tool] += out
			}
			has(t, said["SessionStart "], "tokens last an hour")
			has(t, said["PostToolUse Read"], "tokens last an hour") // it now follows auth
			for _, fact := range []string{"intention auth add a comment", "modif auth auth/token.go", "décision auth tokens are documented"} {
				has(t, strings.Join(left, "\n"), fact)
			}
			// Without a declaration in between, the whole exchange is judged.
			for line := range strings.Lines(text) {
				if strings.Contains(line, `"UserPromptSubmit"`) || strings.Contains(line, `"Stop"`) {
					process(t, 0, env, []byte(line))
				}
			}
			b, err := os.ReadFile(asked)
			if err != nil {
				t.Fatal(err)
			}
			has(t, strings.ToLower(string(b)), "do exactly these steps", `"done`) // the message, then the answer
		})
	}
}
