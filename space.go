package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	mrand "math/rand/v2"
	"os"
	"os/exec"
	"strings"
	"time"
)

const refPrefix = "refs/linda/"

var (
	// ErrNoMatch means that no live tuple matches the pattern.
	ErrNoMatch = errors.New("aucun tuple ne correspond")
	// ErrConflict means that another process changed a tuple first.
	ErrConflict = errors.New("tuple modifié par un autre processus")
)

// Space is a tuple space kept in the refs of a Git remote: one ref per tuple,
// pointing at a blob. The remote's compare-and-swap on refs makes In atomic.
type Space struct {
	Dir    string // any directory of a local clone
	Remote string
	Poll   time.Duration
}

// Entry is a tuple as it currently stands in the space.
type Entry struct {
	record
	ref, sha string
}

// change is one compare-and-swap on a ref. An empty old means "must not
// exist", an empty new means "delete".
type change struct{ ref, old, new string }

func (s *Space) git(ctx context.Context, stdin []byte, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = s.Dir
	cmd.Env = append(os.Environ(), "LC_ALL=C", "GIT_TERMINAL_PROMPT=0")
	cmd.Stdin = bytes.NewReader(stdin)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(errb.String()+out.String()))
	}
	return out.Bytes(), nil
}

// List returns every tuple in the space, expired ones included.
func (s *Space) List(ctx context.Context) ([]Entry, error) {
	var err error
	for range 5 {
		var es []Entry
		if es, err = s.list(ctx); err == nil {
			return es, nil
		}
		// A ref may vanish between ls-remote and fetch: look again.
		if !strings.Contains(err.Error(), "couldn't find remote ref") {
			break
		}
	}
	return nil, err
}

func (s *Space) list(ctx context.Context) ([]Entry, error) {
	out, err := s.git(ctx, nil, "ls-remote", s.Remote, refPrefix+"*")
	if err != nil {
		return nil, err
	}
	var es []Entry
	var query bytes.Buffer
	for line := range strings.Lines(string(out)) {
		sha, ref, ok := strings.Cut(strings.TrimSpace(line), "\t")
		if ok {
			es = append(es, Entry{ref: ref, sha: sha})
			fmt.Fprintln(&query, sha)
		}
	}
	if len(es) == 0 {
		return nil, nil
	}
	have, err := s.git(ctx, query.Bytes(), "cat-file", "--batch-check=%(objectname)")
	if err != nil {
		return nil, err
	}
	var missing []string
	for i, line := range strings.Split(strings.TrimSpace(string(have)), "\n") {
		if strings.HasSuffix(line, " missing") {
			missing = append(missing, es[i].ref)
		}
	}
	if len(missing) > 0 {
		args := append([]string{"fetch", "--quiet", "--no-tags", "--no-write-fetch-head", s.Remote}, missing...)
		if _, err := s.git(ctx, nil, args...); err != nil {
			return nil, err
		}
	}
	blobs, err := s.git(ctx, query.Bytes(), "cat-file", "--batch=%(objectsize)")
	if err != nil {
		return nil, err
	}
	valid := es[:0]
	for _, e := range es {
		head, rest, ok := bytes.Cut(blobs, []byte("\n"))
		var size int
		if _, err := fmt.Sscanf(string(head), "%d", &size); !ok || err != nil || len(rest) < size+1 {
			return nil, fmt.Errorf("tuple %s illisible : %q", e.ref, head)
		}
		body := rest[:size]
		blobs = rest[size+1:]
		// Refs that are not ours are left alone.
		if json.Unmarshal(body, &e.record) == nil && len(e.Tuple) > 0 {
			valid = append(valid, e)
		}
	}
	return valid, nil
}

// Find returns the live tuples that match pattern, in arbitrary order.
func (s *Space) Find(ctx context.Context, pattern Tuple) ([]Entry, error) {
	es, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	return find(es, pattern), nil
}

func find(es []Entry, pattern Tuple) []Entry {
	var found []Entry
	for _, e := range es {
		if !e.expired() && Match(pattern, e.Tuple) {
			found = append(found, e)
		}
	}
	mrand.Shuffle(len(found), func(i, j int) { found[i], found[j] = found[j], found[i] })
	return found
}

// apply performs all the changes, or none of them.
func (s *Space) apply(ctx context.Context, changes ...change) error {
	if len(changes) == 0 {
		return nil
	}
	args := []string{"push", "--porcelain", "--atomic", "--no-verify"}
	var specs []string
	for _, c := range changes {
		args = append(args, "--force-with-lease="+c.ref+":"+c.old)
		specs = append(specs, c.new+":"+c.ref)
	}
	args = append(append(args, s.Remote), specs...)
	_, err := s.git(ctx, nil, args...)
	if err == nil {
		return nil
	}
	for _, m := range []string{"stale info", "cannot lock ref", "failed to update ref", "reference already exists", "incorrect old value"} {
		if strings.Contains(err.Error(), m) {
			return ErrConflict
		}
	}
	return err
}

// add prepares the creation of a tuple under a fresh ref.
func (s *Space) add(ctx context.Context, r record) (change, error) {
	id := make([]byte, 12)
	rand.Read(id)
	return s.addAt(ctx, refPrefix+"t/"+hex.EncodeToString(id), r)
}

func (s *Space) addAt(ctx context.Context, ref string, r record) (change, error) {
	b, err := json.Marshal(r)
	if err != nil {
		return change{}, err
	}
	sha, err := s.git(ctx, b, "hash-object", "-w", "--stdin")
	if err != nil {
		return change{}, err
	}
	return change{ref: ref, new: strings.TrimSpace(string(sha))}, nil
}

func (e Entry) remove() change { return change{ref: e.ref, old: e.sha} }

// Out adds a tuple to the space. A zero ttl means that it never expires.
func (s *Space) Out(ctx context.Context, t Tuple, ttl time.Duration) error {
	c, err := s.add(ctx, newRecord(t, ttl))
	if err != nil {
		return err
	}
	return s.apply(ctx, c)
}

// Rdp reads a matching tuple, or returns ErrNoMatch.
func (s *Space) Rdp(ctx context.Context, pattern Tuple) (Tuple, error) {
	es, err := s.Find(ctx, pattern)
	if err != nil {
		return nil, err
	}
	if len(es) == 0 {
		return nil, ErrNoMatch
	}
	return es[0].Tuple, nil
}

// Inp withdraws a matching tuple, or returns ErrNoMatch. A tuple is withdrawn
// by exactly one caller.
func (s *Space) Inp(ctx context.Context, pattern Tuple) (Tuple, error) {
	for {
		es, err := s.Find(ctx, pattern)
		if err != nil {
			return nil, err
		}
		if len(es) == 0 {
			return nil, ErrNoMatch
		}
		for _, e := range es {
			err := s.apply(ctx, e.remove())
			if err == nil {
				return e.Tuple, nil
			}
			if !errors.Is(err, ErrConflict) {
				return nil, err
			}
		}
	}
}

// Rd is Rdp, but waits for a matching tuple.
func (s *Space) Rd(ctx context.Context, pattern Tuple) (Tuple, error) {
	return s.wait(ctx, pattern, s.Rdp)
}

// In is Inp, but waits for a matching tuple.
func (s *Space) In(ctx context.Context, pattern Tuple) (Tuple, error) {
	return s.wait(ctx, pattern, s.Inp)
}

func (s *Space) wait(ctx context.Context, p Tuple, try func(context.Context, Tuple) (Tuple, error)) (Tuple, error) {
	for {
		t, err := try(ctx, p)
		if ctx.Err() != nil && err != nil {
			return nil, ctx.Err()
		}
		if !errors.Is(err, ErrNoMatch) {
			return t, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(s.Poll):
		}
	}
}
