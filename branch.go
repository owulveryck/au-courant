package main

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
)

// Branches hide work in progress from each other until they are merged. These
// tuples make it visible:
//
//	("session", id, user, branch)              a session is working
//	("touche", zone, branch, user, pushed)     an unmerged branch changes a zone
//	("dépend", branch, other)                  branch must be merged after other
//
// A "touche" tuple outlives its session. It goes away when the branch is done.
// pushed records that the branch has been seen on the remote: only then does
// its absence mean that it was deleted.
const (
	session = "session"
	touches = "touche"
	depends = "dépend"
)

const sessionTTL = 24 * time.Hour

var (
	anySession = Tuple{session, String, String, String}
	anyTouch   = Tuple{touches, String, String, String, Bool}
	anyDepends = Tuple{depends, String, String}
)

// heads returns the branches of the remote and the name of its default one.
func (s *Space) heads(ctx context.Context) (branches map[string]bool, main string, err error) {
	out, err := s.git(ctx, nil, "ls-remote", "--symref", s.Remote, "HEAD", "refs/heads/*")
	if err != nil {
		return nil, "", err
	}
	branches = map[string]bool{}
	for line := range strings.Lines(string(out)) {
		left, name, _ := strings.Cut(strings.TrimSpace(line), "\t")
		if target, ok := strings.CutPrefix(left, "ref: refs/heads/"); ok && name == "HEAD" {
			main = target
		} else if b, ok := strings.CutPrefix(name, "refs/heads/"); ok {
			branches[b] = true
		}
	}
	return branches, main, nil
}

// Announce publishes the session, replacing any earlier tuple with this id.
func (s *Space) Announce(ctx context.Context, id, user, branch string) error {
	return s.replaceSession(ctx, id, func() ([]change, error) {
		c, err := s.add(ctx, newRecord(Tuple{session, id, user, branch}, sessionTTL))
		return []change{c}, err
	})
}

// Leave withdraws the session. What its branch touches stays visible.
func (s *Space) Leave(ctx context.Context, id string) error {
	return s.replaceSession(ctx, id, func() ([]change, error) { return nil, nil })
}

func (s *Space) replaceSession(ctx context.Context, id string, next func() ([]change, error)) error {
	for {
		es, err := s.List(ctx)
		if err != nil {
			return err
		}
		cs, err := next()
		if err != nil {
			return err
		}
		for _, e := range es {
			if Match(anySession, e.Tuple) && e.Tuple[1] == id {
				cs = append(cs, e.remove())
			}
		}
		if err = s.apply(ctx, cs...); !errors.Is(err, ErrConflict) {
			return err
		}
	}
}

// Touch records that branch changes zone. There is one tuple per zone and
// branch, renewed when half of its ttl is gone.
func (s *Space) Touch(ctx context.Context, zone, branch, user string, ttl time.Duration) error {
	ref := refPrefix + "touche/" + hash(zone+"\x00"+branch)
	for {
		es, err := s.List(ctx)
		if err != nil {
			return err
		}
		old, pushed := "", false
		for _, e := range es {
			if e.ref != ref {
				continue
			}
			if e.Expires != nil && time.Until(*e.Expires) > ttl/2 {
				return nil
			}
			old = e.sha
			if Match(anyTouch, e.Tuple) {
				pushed = e.Tuple[4].(bool)
			}
		}
		c, err := s.addAt(ctx, ref, newRecord(Tuple{touches, zone, branch, user, pushed}, ttl))
		if err != nil {
			return err
		}
		c.old = old
		if err = s.apply(ctx, c); !errors.Is(err, ErrConflict) {
			return err
		}
	}
}

// Done removes what the space knows about branches that are merged or
// abandoned, including the dependencies on them. It returns the number of
// tuples removed.
func (s *Space) Done(ctx context.Context, branches ...string) (int, error) {
	es, err := s.List(ctx)
	if err != nil {
		return 0, err
	}
	is := func(v any) bool { b, _ := v.(string); return slices.Contains(branches, b) }
	n := 0
	for _, e := range es {
		if (Match(anyTouch, e.Tuple) && is(e.Tuple[2])) ||
			(Match(anyDepends, e.Tuple) && (is(e.Tuple[1]) || is(e.Tuple[2]))) {
			switch err := s.apply(ctx, e.remove()); {
			case err == nil:
				n++
			case !errors.Is(err, ErrConflict):
				return n, err
			}
		}
	}
	return n, nil
}

// Sweep tidies the space: it notes which branches have been pushed, forgets
// those that have since been deleted from the remote, removes expired tuples
// and frees resources whose lease has run out.
func (s *Space) Sweep(ctx context.Context) (int, error) {
	branches, _, err := s.heads(ctx)
	if err != nil {
		return 0, err
	}
	es, err := s.List(ctx)
	if err != nil {
		return 0, err
	}
	n := 0
	var gone []string
	for _, e := range es {
		var err error
		switch {
		case e.expired() && Match(Tuple{held, String, String, String}, e.Tuple):
			err = s.free(ctx, e)
		case e.expired():
			err = s.apply(ctx, e.remove())
		case Match(anyTouch, e.Tuple):
			branch, pushed := e.Tuple[2].(string), e.Tuple[4].(bool)
			if pushed && !branches[branch] && !slices.Contains(gone, branch) {
				gone = append(gone, branch)
			}
			if pushed || !branches[branch] {
				continue
			}
			r := e.record
			r.Tuple = slices.Clone(e.Tuple)
			r.Tuple[4] = true
			var c change
			if c, err = s.addAt(ctx, e.ref, r); err == nil {
				c.old = e.sha
				err = s.apply(ctx, c)
			}
			n-- // noted, not removed
		default:
			continue
		}
		if err != nil && !errors.Is(err, ErrConflict) {
			return n, err
		}
		n++
	}
	if len(gone) == 0 {
		return n, nil
	}
	m, err := s.Done(ctx, gone...)
	return n + m, err
}
