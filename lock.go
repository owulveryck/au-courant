package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Branches isolate files, but not everything: an issue, a migration number, a
// test environment or a release can only go to one session at a time. Such a
// resource is protected by a single token that moves between two shapes:
//
//	("libre", name)                  nobody has it
//	("tenu", name, user, branch)     someone has it, until the lease runs out
//
// Each move withdraws one tuple and adds the other in one atomic push, so a
// crash can never lose the token.
const (
	free = "libre"
	held = "tenu"
)

// HeldError tells who holds a resource.
type HeldError struct {
	Name, User, Branch string
	Until              time.Time
}

func (e *HeldError) Error() string {
	return fmt.Sprintf("%q est réservé par %s (branche %s) jusqu'à %s",
		e.Name, e.User, e.Branch, e.Until.Local().Format("02/01 15:04"))
}

// initLock creates the token the first time a resource is used. A permanent
// marker guarantees that it is created once, whoever asks.
func (s *Space) initLock(ctx context.Context, name string) error {
	marker, err := s.addAt(ctx, refPrefix+"ressource/"+hash(name), newRecord(Tuple{"ressource", name}, 0))
	if err != nil {
		return err
	}
	es, err := s.List(ctx)
	if err != nil {
		return err
	}
	for _, e := range es {
		if e.ref == marker.ref {
			return nil
		}
	}
	token, err := s.add(ctx, newRecord(Tuple{free, name}, 0))
	if err != nil {
		return err
	}
	if err := s.apply(ctx, marker, token); !errors.Is(err, ErrConflict) {
		return err
	}
	return nil // someone else has just created it
}

// Lock reserves a resource, or returns a *HeldError.
func (s *Space) Lock(ctx context.Context, name, user, branch string, lease time.Duration) error {
	if err := s.initLock(ctx, name); err != nil {
		return err
	}
	for {
		es, err := s.List(ctx)
		if err != nil {
			return err
		}
		var cur *Entry
		for i, e := range es {
			switch {
			case Match(Tuple{held, name, String, String}, e.Tuple):
				if !e.expired() {
					he := &HeldError{Name: name, User: e.Tuple[2].(string), Branch: e.Tuple[3].(string)}
					if e.Expires != nil {
						he.Until = *e.Expires
					}
					return he
				}
				cur = &es[i]
			case Match(Tuple{free, name}, e.Tuple):
				cur = &es[i]
			}
		}
		if cur == nil {
			return fmt.Errorf("le jeton de %q a disparu : « linda out %s %s » le recrée", name, free, name)
		}
		c, err := s.add(ctx, newRecord(Tuple{held, name, user, branch}, lease))
		if err != nil {
			return err
		}
		if err = s.apply(ctx, cur.remove(), c); !errors.Is(err, ErrConflict) {
			return err
		}
	}
}

// Unlock gives a resource back. It returns ErrNoMatch when this user and
// branch do not hold it.
func (s *Space) Unlock(ctx context.Context, name, user, branch string) error {
	es, err := s.Find(ctx, Tuple{held, name, user, branch})
	if err != nil {
		return err
	}
	if len(es) == 0 {
		return ErrNoMatch
	}
	return s.free(ctx, es[0])
}

func (s *Space) free(ctx context.Context, e Entry) error {
	c, err := s.add(ctx, newRecord(Tuple{free, e.Tuple[1]}, 0))
	if err != nil {
		return err
	}
	return s.apply(ctx, e.remove(), c)
}
