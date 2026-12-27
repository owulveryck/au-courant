//go:build unix

package local

import (
	"os"
	"path/filepath"
	"testing"

	ts "github.com/owulveryck/au-courant/tuplespace"
	"github.com/owulveryck/au-courant/tuplespace/spacetest"
)

func TestSpace(t *testing.T) {
	spacetest.Run(t, func(t *testing.T) func() ts.Space {
		path := filepath.Join(t.TempDir(), "d", "space.jsonl")
		return func() ts.Space {
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			return s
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
