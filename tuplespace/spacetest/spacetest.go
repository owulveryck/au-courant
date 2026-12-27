// Package spacetest checks that a tuplespace.Space keeps its promises.
package spacetest

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	ts "github.com/owulveryck/au-courant/tuplespace"
)

// Run tests a backend. open returns a new empty space; each call to its result
// returns another handle on that same space, as another process would have.
func Run(t *testing.T, open func(t *testing.T) func() ts.Space) {
	must := func(t *testing.T, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	soon := func(t *testing.T) context.Context {
		ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
		t.Cleanup(cancel)
		return ctx
	}

	t.Run("RdKeepsInWithdraws", func(t *testing.T) {
		t.Parallel()
		h := open(t)
		a, b := h(), h()
		must(t, a.Out(t.Context(), ts.Tuple{"n", 17.0, true}))
		for range 2 {
			got, err := b.Rd(t.Context(), ts.Pattern{"n", ts.Number, ts.Bool})
			must(t, err)
			if got[1] != 17.0 {
				t.Fatalf("got %v", got)
			}
		}
		_, err := b.In(t.Context(), ts.Pattern{"n", ts.Any, ts.Any})
		must(t, err)
		if _, err := a.Rd(soon(t), ts.Pattern{"n", ts.Any, ts.Any}); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("withdrawn tuple: %v", err)
		}
	})

	t.Run("InWaits", func(t *testing.T) {
		t.Parallel()
		h := open(t)
		done := make(chan error, 1)
		go func() { _, err := h().In(t.Context(), ts.Pattern{"go"}); done <- err }()
		select {
		case err := <-done:
			t.Fatalf("returned early: %v", err)
		case <-time.After(100 * time.Millisecond):
		}
		must(t, h().Out(t.Context(), ts.Tuple{"go"}))
		must(t, <-done)
	})

	t.Run("InHasOneWinnerPerTuple", func(t *testing.T) {
		t.Parallel()
		h := open(t)
		for range 5 { // identical tuples stay distinct
			must(t, h().Out(t.Context(), ts.Tuple{"x"}))
		}
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		var mu sync.Mutex
		var wg sync.WaitGroup
		wins := 0
		for range 12 {
			wg.Go(func() {
				_, err := h().In(ctx, ts.Pattern{"x"})
				mu.Lock()
				defer mu.Unlock()
				if err == nil {
					wins++
				} else if !errors.Is(err, context.DeadlineExceeded) {
					t.Error(err)
				}
			})
		}
		wg.Wait()
		if wins != 5 {
			t.Fatalf("%d winners for 5 tuples", wins)
		}
	})

	t.Run("SinceMissesNothingAndRepeatsNothing", func(t *testing.T) {
		t.Parallel()
		h := open(t)
		const writers, each = 6, 10
		var wg sync.WaitGroup
		for w := range writers {
			wg.Go(func() {
				for i := range each {
					if err := h().Out(t.Context(), ts.Tuple{"e", float64(w), float64(i)}); err != nil {
						t.Error(err)
					}
				}
			})
		}
		writing := make(chan struct{})
		go func() { wg.Wait(); close(writing) }()
		next := map[float64]float64{}
		var c ts.Cursor
		for last, total := false, 0; ; {
			select {
			case <-writing:
				last = true
			default:
			}
			got, nc, err := h().Since(t.Context(), ts.Pattern{"e", ts.Number, ts.Number}, c)
			must(t, err)
			c = nc
			for _, tup := range got {
				w := tup[1].(float64)
				if tup[2] != next[w] {
					t.Fatalf("writer %v: got %v, want %v", w, tup[2], next[w])
				}
				next[w]++
				total++
			}
			if last {
				if total != writers*each {
					t.Fatalf("%d tuples", total)
				}
				return
			}
		}
	})

	t.Run("SinceIgnoresWithdrawnAndUnmatched", func(t *testing.T) {
		t.Parallel()
		s := open(t)()
		for _, k := range []string{"a", "b", "c"} {
			must(t, s.Out(t.Context(), ts.Tuple{k}))
		}
		_, err := s.In(t.Context(), ts.Pattern{"a"})
		must(t, err)
		got, c, err := s.Since(t.Context(), ts.Pattern{"a"}, "")
		must(t, err)
		if len(got) != 0 {
			t.Fatalf("withdrawn: %v", got)
		}
		got, _, err = s.Since(t.Context(), ts.Pattern{ts.String}, c)
		must(t, err)
		if len(got) != 0 {
			t.Fatalf("the cursor must also pass unmatched tuples: %v", got)
		}
	})
}
