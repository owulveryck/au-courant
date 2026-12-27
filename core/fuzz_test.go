package core_test

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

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

var published = regexp.MustCompile(`publiée sous la référence ([0-9a-f]{6})`)

// Whatever sessions do, and in whatever order, each one has been shown every
// decision of the others that holds on its subjects. This is what au-courant
// promises. Three bytes make a step: who, about what, and what they do.
func FuzzNoDecisionIsLost(f *testing.F) {
	f.Add([]byte{0, 1, 1, 1, 0, 0, 0, 1, 2, 1, 0, 3})
	f.Add([]byte{0, 0, 1, 0, 0, 9, 1, 0, 5})          // many files changed since
	f.Add([]byte{1, 0, 0, 0, 0, 1, 0, 0, 9, 1, 0, 4}) // the same, for one who is there
	f.Fuzz(func(t *testing.T, steps []byte) {
		if len(steps) > 90 {
			return
		}
		ctx, dir := t.Context(), t.TempDir()
		space, err := local.Open(filepath.Join(dir, "space"))
		if err != nil {
			t.Fatal(err)
		}
		about := subjects{{Name: "x", Follows: []string{"y"}}, {Name: "y"}, {Name: "z", Follows: []string{"x"}}}
		judge := &scripted{}
		c := &core.Core{Space: space, Source: about, Classifier: judge, Memory: file.Memory(filepath.Join(dir, "sessions"))}

		type made struct {
			ref, who, subject string
			gone              bool
		}
		var decisions []*made
		people := []string{"a", "b", "c"}
		told := map[string]string{}
		var story []string
		for i := 0; i+2 < len(steps); i += 3 {
			who, subject := people[int(steps[i])%3], about[int(steps[i+1])%3].Name
			s := core.Session{ID: who}
			judge.next = core.Verdict{Subjects: []string{subject}, Impact: steps[i] > 127}
			var say string
			var err error
			what := int(steps[i+2]) % 10
			switch what {
			case 0:
				say, err = c.Declare(ctx, s, core.ToolIntent, map[string]any{"sujet": subject, "pourquoi": fmt.Sprint("plan ", i)})
			case 1, 2: // a decision, which may replace another
				replaces := []any{}
				for _, d := range decisions {
					if what == 2 && d.subject == subject && !d.gone {
						d.gone = true
						replaces = append(replaces, d.ref)
						break
					}
				}
				say, err = c.Declare(ctx, s, core.ToolDecision, map[string]any{"sujet": subject, "decision": fmt.Sprint("decision ", i), "remplace": replaces})
				ref := published.FindStringSubmatch(say)
				if ref == nil {
					t.Fatalf("not published: %q %v", say, err)
				}
				decisions = append(decisions, &made{ref: ref[1], who: who, subject: subject})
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
				for n := range 45 {
					if _, err := c.Edited(ctx, core.Session{ID: "d"}, subject, fmt.Sprint("file ", n)); err != nil {
						t.Fatal(err)
					}
				}
			}
			if err != nil { // held back, and told why
				say += err.Error()
			}
			told[who] += say
			story = append(story, fmt.Sprintf("%s, step %d on %s: %q", who, what, subject, say))
		}

		judge.next = core.Verdict{}
		for _, who := range people {
			say, err := c.Prompt(ctx, core.Session{ID: who}, "anything new?")
			if err != nil {
				t.Fatal(err)
			}
			told[who] += say
			mine, _, err := space.Since(ctx, ts.Pattern{ts.String, who, ts.String, ts.String, ts.String, ts.String}, "")
			if err != nil {
				t.Fatal(err)
			}
			follows := map[any]bool{}
			for _, u := range mine {
				if u[0] == "intention" || u[0] == "abonnement" {
					follows[u[3]] = true
				}
			}
			for _, d := range decisions {
				if d.who != who && !d.gone && follows[d.subject] && !strings.Contains(told[who], "DÉCISION "+d.ref) {
					t.Fatalf("%s was never shown %s, on %s:\n%s", who, d.ref, d.subject, strings.Join(story, "\n"))
				}
			}
		}
	})
}
