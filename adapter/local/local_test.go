//go:build unix

package local

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	ts "github.com/owulveryck/au-courant/tuplespace"
	"github.com/owulveryck/au-courant/tuplespace/spacetest"
)

func TestSpace(t *testing.T) {
	for name, slack := range map[string]int{"as is": slack, "rewritten all the time": 0} {
		t.Run(name, func(t *testing.T) {
			spacetest.Run(t, func(t *testing.T) func() ts.Space {
				path := filepath.Join(t.TempDir(), "d", "space.jsonl")
				return func() ts.Space {
					s, err := Open(path)
					if err != nil {
						t.Fatal(err)
					}
					s.slack = slack
					return s
				}
			})
		})
	}
}

// What is withdrawn ends up leaving the file, and a cursor does not notice.
func TestFileDoesNotGrowForever(t *testing.T) {
	path := filepath.Join(t.TempDir(), "space.jsonl")
	s, _ := Open(path)
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	other, _ := Open(link)
	if err := s.Out(t.Context(), ts.Tuple{"kept"}); err != nil {
		t.Fatal(err)
	}
	c := ts.Cursor("")
	for i := range 1000 {
		if err := other.Out(t.Context(), ts.Tuple{"passing", float64(i)}); err != nil {
			t.Fatal(err)
		}
		got, next, err := s.Since(t.Context(), ts.Pattern{"passing", ts.Number}, c)
		if err != nil || len(got) != 1 || got[0][1] != float64(i) {
			t.Fatalf("%d: %v %v", i, got, err)
		}
		c = next
		if _, err := other.In(t.Context(), ts.Pattern{"passing", ts.Number}); err != nil {
			t.Fatal(err)
		}
	}
	b, _ := os.ReadFile(path)
	if n := bytes.Count(b, []byte("\n")); n > 2*slack+10 {
		t.Errorf("%d lines for one tuple", n)
	}
	if got, _, err := s.Since(t.Context(), ts.Pattern{ts.String}, ""); err != nil || len(got) != 1 {
		t.Errorf("%v %v", got, err)
	}
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Error("the link was replaced by a file")
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), ".tmp-*")); len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}
}

// Whoever waits for the file while another rewrites it must not write in the old one.
func TestNothingIsLostInARewriting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "space.jsonl")
	const writers, each = 8, 25
	var wg sync.WaitGroup
	for w := range writers {
		wg.Go(func() {
			s, _ := Open(path)
			s.slack = -1 // rewritten at each withdrawal
			for i := range each {
				passing := ts.Tuple{"passing", float64(w)}
				err := errors.Join(s.Out(t.Context(), ts.Tuple{"kept", float64(w), float64(i)}), s.Out(t.Context(), passing))
				ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
				_, gone := s.In(ctx, ts.Pattern(passing))
				cancel()
				if err = errors.Join(err, gone); err != nil {
					t.Error(err)
					return
				}
			}
		})
	}
	wg.Wait()
	s, _ := Open(path)
	if got, _, err := s.Since(t.Context(), ts.Pattern{"kept", ts.Number, ts.Number}, ""); err != nil || len(got) != writers*each {
		t.Errorf("%d tuples out of %d, %v", len(got), writers*each, err)
	}
}

// One damaged line must not silence everybody, nor make a cursor miss what comes next.
func TestDamagedLineIsSkipped(t *testing.T) {
	path := filepath.Join(t.TempDir(), "space.jsonl")
	line := func(i int) string { return fmt.Sprintf(`{"seq":%d,"tuple":["n",%d]}`+"\n", i, i) }
	if err := os.WriteFile(path, []byte(line(1)+line(2)+line(3)), 0o600); err != nil {
		t.Fatal(err)
	}
	s, _ := Open(path)
	s.slack = 0
	_, c, err := s.Since(t.Context(), ts.Pattern{"n", ts.Number}, "") // up to 3
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(line(1)+"<<<<<<< HEAD\n"+"{\"seq\":3,\"tup\xff\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.Out(t.Context(), ts.Tuple{"n", 4.0}); err != nil {
		t.Fatal(err)
	}
	if got, _, err := s.Since(t.Context(), ts.Pattern{"n", ts.Number}, c); err != nil || len(got) != 1 {
		t.Fatalf("missed: %v %v", got, err)
	}
	for _, n := range []float64{1, 4} { // enough for the file to be rewritten
		if _, err := s.In(t.Context(), ts.Pattern{"n", n}); err != nil {
			t.Fatal(err)
		}
	}
	if n, err := s.Damaged(); err != nil || n != 2 {
		t.Errorf("%d damaged lines, %v", n, err)
	}
	if b, _ := os.ReadFile(path); !bytes.Contains(b, []byte("<<<<<<< HEAD\n")) || bytes.Contains(b, []byte(`["n",1]`)) {
		t.Errorf("a damaged line is for a person to look at: %s", b)
	}
}

// The lines around a damaged one are as good as before, even if it is one too many.
func TestDamagedLineSparesTheOthers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "space.jsonl")
	good := []string{`{"seq":1,"tuple":["n"]}`, `{"seq":2,"tuple":["n"]}`, `{"gone":1}`, `{"seq":3,"tuple":["n"]}`, `{"seq":4,"tuple":["n"]}`}
	for at := range len(good) + 1 {
		lines := slices.Insert(slices.Clone(good), at, "junk", "junk", "junk")
		if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		s, _ := Open(path)
		if got, _, err := s.Since(t.Context(), ts.Pattern{"n"}, ""); err != nil || len(got) != 3 {
			t.Errorf("junk at %d: %v %v", at, got, err)
		}
	}
}

// Whatever the file holds, what is published in it is found, by those who
// start from the beginning and by those who were up to date.
func FuzzDamagedFile(f *testing.F) {
	f.Add([]byte("{\"seq\":1,\"tuple\":[\"a\"]}\n{\"se"))
	f.Add([]byte("{\"seq\":1,\"tuple\":[\"modif\",\"s\"]}\n{\"gone\":1}\n"))
	f.Add([]byte("{\"gone\":1}\n"))
	f.Add([]byte("{\"seq\":9223372036854775807,\"tuple\":[\"a\"]}\n"))
	f.Add([]byte("{\"seq\":7}\n\n{\"seq\":-3,\"tuple\":[\"k\"]}\nnull\n"))
	f.Fuzz(func(t *testing.T, b []byte) {
		path := filepath.Join(t.TempDir(), "space")
		if err := os.WriteFile(path, b, 0o600); err != nil {
			t.Fatal(err)
		}
		s, _ := Open(path)
		s.slack = len(b) % 4 * 100 // rewriting waits for the disk: not every time
		_, c, err := s.Since(t.Context(), ts.Pattern{ts.Any}, "")
		if err != nil {
			t.Fatal(err)
		}
		p := ts.Pattern{"published here", ts.Number}
		for i := range 3 {
			if err := s.Out(t.Context(), ts.Tuple{"published here", float64(i)}); err != nil {
				t.Fatal(err)
			}
			got, next, err := s.Since(t.Context(), p, c)
			if err != nil || len(got) != 1 {
				t.Fatalf("up to date: %v %v", got, err)
			}
			c = next
			if got, err := s.In(t.Context(), p); err != nil || got[1] != float64(i) {
				t.Fatalf("withdrawn: %v %v", got, err)
			}
		}
	})
}

func TestTornLineIsOverwritten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "space.jsonl")
	if err := os.WriteFile(path, []byte("{\"seq\":1,\"tuple\":[\"a\"]}\n{\"seq\":2,\"tup"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, _ := Open(path)
	if err := s.Out(t.Context(), ts.Tuple{"b"}); err != nil {
		t.Fatal(err)
	}
	got, _, err := s.Since(t.Context(), ts.Pattern{ts.Any}, "")
	if err != nil || len(got) != 2 {
		t.Fatalf("%v %v", got, err)
	}
}
