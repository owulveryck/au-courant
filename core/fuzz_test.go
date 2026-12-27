package core_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/owulveryck/au-courant/adapter/file"
	"github.com/owulveryck/au-courant/adapter/local"
	"github.com/owulveryck/au-courant/core"
	ts "github.com/owulveryck/au-courant/tuplespace"
)

type subjects []core.Subject

func (s subjects) Subjects(context.Context) ([]core.Subject, error) { return s, nil }

// scripted answers what the scenario wants.
type scripted struct{ next core.Verdict }

func (s *scripted) Classify(context.Context, core.Exchange, []core.Subject) (core.Verdict, error) {
	return s.next, nil
}

// mortal is a space whose process can die: from then on, nothing works.
type mortal struct {
	ts.Space
	left int // operations before it dies; negative: never
}

func (m *mortal) dies() error {
	if m.left == 0 {
		return errors.New("killed")
	}
	m.left--
	return nil
}

func (m *mortal) Out(ctx context.Context, t ts.Tuple) error {
	if err := m.dies(); err != nil {
		return err
	}
	return m.Space.Out(ctx, t)
}

func (m *mortal) In(ctx context.Context, p ts.Pattern) (ts.Tuple, error) {
	if err := m.dies(); err != nil {
		return nil, err
	}
	return m.Space.In(ctx, p)
}

func (m *mortal) Since(ctx context.Context, p ts.Pattern, c ts.Cursor) ([]ts.Tuple, ts.Cursor, error) {
	if err := m.dies(); err != nil {
		return nil, c, err
	}
	return m.Space.Since(ctx, p, c)
}

var published = regexp.MustCompile(`publiée sous la référence ([0-9a-f]{6})`)

// Whatever sessions do, and in whatever order, each one has been shown every
// decision of the others that holds on its subjects. This is what au-courant
// promises. Three bytes make a step: who, about what, and what they do. A step
// may be cut short: the hook is killed after a few operations, or at the last
// moment, when it has everything to say but has not said it.
func FuzzNoDecisionIsLost(f *testing.F) {
	f.Add([]byte{0, 1, 1, 1, 0, 0, 0, 1, 2, 1, 0, 3})
	f.Add([]byte{0, 0, 1, 0, 0, 9, 1, 0, 5})           // many files changed since
	f.Add([]byte{1, 0, 0, 0, 0, 1, 0, 0, 9, 1, 0, 4})  // the same, for one who is there
	f.Add([]byte{1, 1, 7, 0, 0, 1, 1, 1, 3, 1, 0, 37}) // killed just after it joins, and it does not try again
	f.Add([]byte{1, 0, 7, 0, 0, 1, 1, 0, 93, 1, 0, 3}) // killed before it speaks
	f.Fuzz(func(t *testing.T, steps []byte) {
		if len(steps) > 90 {
			return
		}
		ctx, dir := t.Context(), t.TempDir()
		shared, err := local.Open(filepath.Join(dir, "space"))
		if err != nil {
			t.Fatal(err)
		}
		space := &mortal{shared, -1}
		about := subjects{{Name: "x", Follows: []string{"y"}}, {Name: "y"}, {Name: "z", Follows: []string{"x"}}}
		judge := &scripted{}
		memory := file.Memory(filepath.Join(dir, "sessions"))
		var refs []struct{ ref, subject string }
		people := []string{"a", "b", "c"}
		told := map[string]string{}
		var story []string
		for i := 0; i+2 < len(steps); i += 3 {
			who, subject := people[int(steps[i])%3], about[int(steps[i+1])%3].Name
			s := core.Session{ID: who}
			judge.next = core.Verdict{Subjects: []string{subject}, Impact: steps[i] > 127}
			var say string
			var err error
			what, cut := int(steps[i+2])%10, int(steps[i+2])/10 // 0: goes well
			if space.left = -1; cut > 0 {
				space.left = cut - 1
			}
			c := &core.Core{Space: space, Source: about, Classifier: judge, Memory: memory}
			switch what {
			case 0:
				say, err = c.Declare(ctx, s, core.ToolIntent, map[string]any{"sujet": subject, "pourquoi": fmt.Sprint("plan ", i)})
			case 1, 2: // a decision, which may replace another
				replaces := []any{}
				for n, d := range refs {
					if what == 2 && d.subject == subject {
						replaces = append(replaces, d.ref)
						refs = slices.Delete(refs, n, n+1)
						break
					}
				}
				say, err = c.Declare(ctx, s, core.ToolDecision, map[string]any{"sujet": subject, "decision": fmt.Sprintf("decision %d.", i), "remplace": replaces})
				if ref := published.FindStringSubmatch(say); ref != nil {
					refs = append(refs, struct{ ref, subject string }{ref[1], subject})
				} else if cut == 0 {
					t.Fatalf("not published: %q %v", say, err)
				}
			case 3:
				say, err = c.News(ctx, s)
			case 4:
				say, err = c.BeforeEdit(ctx, s, "")
			case 5:
				say, err = c.Prompt(ctx, s, "hello")
			case 6:
				say, err = c.Finish(ctx, s, "done")
			case 7:
				say, err = c.Consulted(ctx, s, subject)
			case 8:
				say, err = c.Start(ctx, s)
			case 9:
				space.left = -1
				for n := range 45 {
					if _, err := c.Edited(ctx, core.Session{ID: "d"}, subject, fmt.Sprint("file ", n)); err != nil {
						t.Fatal(err)
					}
				}
			}
			if err != nil { // held back, and told why
				say += err.Error()
			}
			space.left = -1
			if cut > 0 { // nobody heard it, and time goes by
				say = "(killed) " + say
				err = memory.Update(who, func(st *core.State) error {
					for n := range st.Telling {
						st.Telling[n].At = time.Time{}
					}
					return nil
				})
				if err != nil {
					t.Fatal(err)
				}
			} else {
				told[who] += say
				if err := c.Delivered(s); err != nil {
					t.Fatal(err)
				}
			}
			story = append(story, fmt.Sprintf("%s, step %d on %s: %q", who, what, subject, say))
		}

		judge.next = core.Verdict{}
		all, _, err := space.Since(ctx, core.Everything, "")
		if err != nil {
			t.Fatal(err)
		}
		inForce := core.InForce(slices.Clone(all))
		for _, who := range people {
			c := &core.Core{Space: space, Source: about, Classifier: judge, Memory: memory}
			say, err := c.Prompt(ctx, core.Session{ID: who}, "anything new?")
			if err != nil {
				t.Fatal(err)
			}
			told[who] += say
			follows := map[any]bool{}
			for _, u := range all {
				if u[1] == who && (u[0] == "intention" || u[0] == "abonnement") {
					follows[u[3]] = true
				}
			}
			for _, d := range inForce {
				if d[0] == "décision" && d[1] != who && follows[d[3]] && !strings.Contains(told[who], d[4].(string)) {
					t.Fatalf("%s was never told %q, on %s:\n%s", who, d[4], d[3], strings.Join(story, "\n"))
				}
			}
		}
	})
}
