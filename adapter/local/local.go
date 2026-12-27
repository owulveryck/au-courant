//go:build unix

// Package local is a throwaway tuplespace.Space: a file shared by the processes
// of one machine. It exists to try the idea, not to serve a team.
package local

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"syscall"
	"time"

	ts "github.com/owulveryck/au-courant/tuplespace"
)

const poll = 50 * time.Millisecond

// Space is a log. A line adds a tuple or withdraws an earlier one. When too many
// lines say nothing any more, the file is rewritten without them.
type Space struct {
	path  string
	slack int // useless lines always tolerated; if negative, none ever is

	mu   sync.Mutex
	seen *content    // what has been read so far...
	of   os.FileInfo // ...of this file
}

const slack = 200

type entry struct {
	Seq   int      `json:"seq,omitempty"` // of the added tuple; alone, the last one given
	Tuple ts.Tuple `json:"tuple,omitempty"`
	Gone  int      `json:"gone,omitempty"` // seq of the withdrawn tuple
	From  string   `json:"from,omitempty"` // the machine that published it, if not this one
}

func Open(path string) (*Space, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	return &Space{path: path, slack: slack}, nil
}

// content is what the file holds.
type content struct {
	lines   [][]byte // all of them, as they are
	entries []entry  // of each line; a damaged one is empty
	gone    map[int]bool
	last    int   // the last seq that was read
	unsure  int   // damaged lines since then
	end     int64 // where the next line goes
	damaged int
}

func (c *content) present() []entry {
	var all []entry
	for _, e := range c.entries {
		if len(e.Tuple) > 0 && !c.gone[e.Seq] {
			all = append(all, e)
		}
	}
	return all
}

// given returns the last seq given. A damaged line may have given one, which
// must not be given twice: whoever has seen the first tuple would never see the
// second.
func (c *content) given() int { return c.last + c.unsure }

// load returns what the file holds. It is the same file nearly every time, with
// a few more lines: only those are read. The file must be locked.
func (s *Space) load(file *os.File) (*content, error) {
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if s.seen == nil || !os.SameFile(s.of, info) || !s.seen.begins(file) {
		s.seen, s.of = &content{gone: map[int]bool{}}, info
	}
	c := s.seen
	if err := c.read(io.NewSectionReader(file, c.end, math.MaxInt64-c.end)); err != nil {
		s.seen = nil
		return nil, err
	}
	return c, nil
}

// begins tells whether the last line read is still where it was.
func (c *content) begins(file io.ReaderAt) bool {
	if len(c.lines) == 0 {
		return true
	}
	last := c.lines[len(c.lines)-1]
	now := make([]byte, len(last))
	_, err := file.ReadAt(now, c.end-int64(len(last)))
	return (err == nil || errors.Is(err, io.EOF)) && bytes.Equal(now, last)
}

// read adds the lines that follow.
func (c *content) read(more io.Reader) error {
	for r := bufio.NewReader(more); ; {
		line, err := r.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			return nil // a line cut short by a crash is overwritten
		}
		if err != nil {
			return err
		}
		c.end += int64(len(line))
		var e entry
		err = json.Unmarshal(line, &e)
		const most = 1 << 53
		switch {
		case err == nil && e.Gone > 0 && e.Gone <= c.given():
			c.gone[e.Gone] = true
		case err == nil && e.Gone == 0 && e.Seq > c.last && e.Seq < most:
			c.last, c.unsure = e.Seq, 0
		case err == nil && e.Gone == 0 && e.Seq == c.last && e.Seq > 0 && len(e.Tuple) == 0:
			c.unsure = 0 // the last one given, after a rewriting
		default: // better to lose a line than to silence everybody
			e = entry{}
			c.damaged++
			c.unsure++
		}
		c.lines, c.entries = append(c.lines, line), append(c.entries, e)
	}
}

// open returns the file, under an exclusive lock until it is closed.
func (s *Space) open() (*os.File, error) {
	for {
		file, err := os.OpenFile(s.path, os.O_RDWR|os.O_CREATE, 0o600)
		if err != nil {
			return nil, err
		}
		for {
			if err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX); !errors.Is(err, syscall.EINTR) {
				break
			}
		}
		if err != nil {
			file.Close()
			return nil, fmt.Errorf("%s: %w", s.path, err)
		}
		// It may have been rewritten while we were waiting.
		mine, err := file.Stat()
		if err == nil {
			var now os.FileInfo
			if now, err = os.Stat(s.path); err == nil && os.SameFile(mine, now) {
				return file, nil
			}
		}
		file.Close()
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}
}

// update gives f the tuples present and the last seq, under an exclusive lock,
// and appends the entries it returns.
func (s *Space) update(f func(present []entry, last int) []entry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := s.open()
	if err != nil {
		return err
	}
	defer file.Close() // also releases the lock
	c, err := s.load(file)
	if err != nil {
		return err
	}
	present := c.present()
	more := f(present, c.given())
	if len(more) == 0 {
		return nil
	}
	var b bytes.Buffer
	left, withdrawn := len(present), false
	for _, e := range more {
		line, err := json.Marshal(e)
		if err != nil {
			return err
		}
		b.Write(append(line, '\n'))
		if e.Gone != 0 {
			left, withdrawn = left-1, true
		} else {
			left++
		}
	}
	if err := file.Truncate(c.end); err != nil {
		return err
	}
	if _, err = file.WriteAt(b.Bytes(), c.end); err != nil {
		return err
	}
	if withdrawn {
		// The next reading would do it, but the rewriting needs it now.
		if err := c.read(&b); err != nil {
			s.seen = nil
			return err
		}
		// The lines of a withdrawn tuple are two: its own, and the one that says so.
		if useless := len(c.lines) - c.damaged - left; useless > s.slack && (useless > len(c.lines)/2 || s.slack < 0) {
			s.rewrite(c) // if it fails, the file is only longer than it could be
		}
	}
	return nil
}

// rewrite replaces the file by one without what was withdrawn. The damaged
// lines are kept, for a person to look at.
func (s *Space) rewrite(c *content) error {
	path, err := filepath.EvalSymlinks(s.path)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*") // 0600
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // fails once renamed
	w := bufio.NewWriter(tmp)
	for i, e := range c.entries {
		if e.Seq == 0 && e.Gone == 0 || len(e.Tuple) > 0 && !c.gone[e.Seq] {
			w.Write(c.lines[i])
		}
	}
	fmt.Fprintf(w, "{\"seq\":%d}\n", c.given())
	if err := errors.Join(w.Flush(), tmp.Sync(), tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Damaged returns the number of lines that cannot be read, and are ignored.
func (s *Space) Damaged() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := s.open()
	if err != nil {
		return 0, err
	}
	defer file.Close()
	c, err := s.load(file)
	if err != nil {
		return 0, err
	}
	return c.damaged, nil
}

func (s *Space) Out(_ context.Context, t ts.Tuple) error {
	if len(t) == 0 {
		return errors.New("empty tuple")
	}
	return s.update(func(_ []entry, last int) []entry { return []entry{{Seq: last + 1, Tuple: t}} })
}

func (s *Space) Rd(ctx context.Context, p ts.Pattern) (ts.Tuple, error) { return s.wait(ctx, p, false) }
func (s *Space) In(ctx context.Context, p ts.Pattern) (ts.Tuple, error) { return s.wait(ctx, p, true) }

func (s *Space) wait(ctx context.Context, p ts.Pattern, withdraw bool) (ts.Tuple, error) {
	for {
		var found ts.Tuple
		elsewhere := false
		err := s.update(func(present []entry, _ int) []entry {
			for _, e := range present {
				if !p.Match(e.Tuple) {
					continue
				}
				if !withdraw {
					found = e.Tuple
					return nil
				}
				if e.From == "" {
					found = e.Tuple
					return []entry{{Gone: e.Seq}}
				}
				elsewhere = true
			}
			return nil
		})
		if err == nil && found == nil && elsewhere {
			err = ts.ErrElsewhere
		}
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
	err := s.update(func(present []entry, last int) []entry {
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

// Own returns what was published on this machine and still stands, oldest first.
func (s *Space) Own() ([]ts.Tuple, error) {
	var own []ts.Tuple
	err := s.update(func(present []entry, _ int) []entry {
		for _, e := range present {
			if e.From == "" {
				own = append(own, e.Tuple)
			}
		}
		return nil
	})
	return own, err
}

// Origins returns the other machines that tuples come from.
func (s *Space) Origins() ([]string, error) {
	var all []string
	err := s.update(func(present []entry, _ int) []entry {
		for _, e := range present {
			if e.From != "" && !slices.Contains(all, e.From) {
				all = append(all, e.From)
			}
		}
		return nil
	})
	return all, err
}

// Mirror makes the space hold exactly these tuples of another machine. What is
// already there stays as it is: only the rest is new to the sessions here.
func (s *Space) Mirror(origin string, tuples []ts.Tuple) error {
	if origin == "" {
		return errors.New("a mirror needs an origin")
	}
	return s.update(func(present []entry, last int) []entry {
		had := map[string][]int{}
		for _, e := range present {
			if e.From == origin {
				k := e.Tuple.String()
				had[k] = append(had[k], e.Seq)
			}
		}
		var more []entry
		for _, t := range tuples {
			if len(t) == 0 {
				continue
			}
			if k := t.String(); len(had[k]) > 0 {
				had[k] = had[k][1:]
				continue
			}
			last++
			more = append(more, entry{Seq: last, Tuple: t, From: origin})
		}
		for _, e := range present {
			if e.From == origin && slices.Contains(had[e.Tuple.String()], e.Seq) {
				more = append(more, entry{Gone: e.Seq})
			}
		}
		return more
	})
}
