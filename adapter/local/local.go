//go:build unix

// Package local is a throwaway tuplespace.Space: a file shared by the processes
// of one machine. It exists to try the idea, not to serve a team.
package local

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	ts "github.com/owulveryck/au-courant/tuplespace"
)

const poll = 50 * time.Millisecond

// Space is an append-only log. A line adds a tuple or withdraws an earlier one.
type Space struct{ path string }

type entry struct {
	Seq   int      `json:"seq,omitempty"` // of the added tuple
	Tuple ts.Tuple `json:"tuple,omitempty"`
	Gone  int      `json:"gone,omitempty"` // seq of the withdrawn tuple
}

func Open(path string) (*Space, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	return &Space{path}, nil
}

// update gives f the tuples present and the last seq, under an exclusive lock,
// and appends the entry it returns, if any.
func (s *Space) update(f func(present []entry, last int) *entry) error {
	file, err := os.OpenFile(s.path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	defer file.Close() // also releases the lock
	for {
		if err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX); !errors.Is(err, syscall.EINTR) {
			break
		}
	}
	if err != nil {
		return fmt.Errorf("%s: %w", s.path, err)
	}
	var all []entry
	gone := map[int]bool{}
	last, end := 0, int64(0)
	for r := bufio.NewReader(file); ; {
		line, err := r.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			break // a line cut short by a crash is overwritten
		}
		if err != nil {
			return err
		}
		end += int64(len(line))
		var e entry
		if err := json.Unmarshal(line, &e); err != nil {
			return fmt.Errorf("%s: %w", s.path, err)
		}
		if e.Gone != 0 {
			gone[e.Gone] = true
			continue
		}
		last = e.Seq
		all = append(all, e)
	}
	present := all[:0]
	for _, e := range all {
		if !gone[e.Seq] {
			present = append(present, e)
		}
	}
	e := f(present, last)
	if e == nil {
		return nil
	}
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	if err := file.Truncate(end); err != nil {
		return err
	}
	_, err = file.WriteAt(append(b, '\n'), end)
	return err
}

func (s *Space) Out(_ context.Context, t ts.Tuple) error {
	if len(t) == 0 {
		return errors.New("empty tuple")
	}
	return s.update(func(_ []entry, last int) *entry { return &entry{Seq: last + 1, Tuple: t} })
}

func (s *Space) Rd(ctx context.Context, p ts.Pattern) (ts.Tuple, error) { return s.wait(ctx, p, false) }
func (s *Space) In(ctx context.Context, p ts.Pattern) (ts.Tuple, error) { return s.wait(ctx, p, true) }

func (s *Space) wait(ctx context.Context, p ts.Pattern, withdraw bool) (ts.Tuple, error) {
	for {
		var found ts.Tuple
		err := s.update(func(present []entry, _ int) *entry {
			for _, e := range present {
				if p.Match(e.Tuple) {
					found = e.Tuple
					if withdraw {
						return &entry{Gone: e.Seq}
					}
					return nil
				}
			}
			return nil
		})
		if err != nil || found != nil {
			return found, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(poll):
		}
	}
}

func (s *Space) Since(_ context.Context, p ts.Pattern, c ts.Cursor) ([]ts.Tuple, ts.Cursor, error) {
	after := 0
	if c != "" {
		var err error
		if after, err = strconv.Atoi(string(c)); err != nil {
			return nil, c, fmt.Errorf("bad cursor %q", c)
		}
	}
	var found []ts.Tuple
	err := s.update(func(present []entry, last int) *entry {
		for _, e := range present {
			if e.Seq > after && p.Match(e.Tuple) {
				found = append(found, e.Tuple)
			}
		}
		after = last
		return nil
	})
	if err != nil {
		return nil, c, err
	}
	return found, ts.Cursor(strconv.Itoa(after)), nil
}
