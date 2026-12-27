package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Zones are protected by a single token that moves between two shapes:
//
//	("libre", zone)                      nobody edits the zone
//	("tenu", zone, session, user)        a session holds it, until it expires
//
// Each move withdraws one tuple and adds the other in one atomic push, so a
// crash can never lose the token.
const (
	free    = "libre"
	held    = "tenu"
	session = "session"
)

// HeldError tells who holds a zone.
type HeldError struct {
	Zone, Session, User string
	Until               time.Time
}

func (e *HeldError) Error() string {
	return fmt.Sprintf("la zone %q est tenue par la session %s de %s jusqu'à %s",
		e.Zone, short(e.Session), e.User, e.Until.Local().Format("15:04"))
}

// InitZone creates the zone's token once, whoever asks and however often.
func (s *Space) InitZone(ctx context.Context, zone string) error {
	marker, err := s.addAt(ctx, refPrefix+"zone/"+hash(zone), newRecord(Tuple{"zone", zone}, 0))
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
	token, err := s.add(ctx, newRecord(Tuple{free, zone}, 0))
	if err != nil {
		return err
	}
	if err := s.apply(ctx, marker, token); !errors.Is(err, ErrConflict) {
		return err
	}
	return nil // someone else has just created it
}

func heldEntry(es []Entry, zone string) (Entry, bool) {
	for _, e := range es {
		if Match(Tuple{held, zone, String, String}, e.Tuple) {
			return e, true
		}
	}
	return Entry{}, false
}

// Acquire takes the zone for a session or renews its lease. It returns a
// *HeldError when another session holds it.
func (s *Space) Acquire(ctx context.Context, zone, id, user string, lease time.Duration) (time.Time, error) {
	for {
		es, err := s.List(ctx)
		if err != nil {
			return time.Time{}, err
		}
		cur, isHeld := heldEntry(es, zone)
		if isHeld && !cur.expired() && cur.Tuple[2] != id {
			he := &HeldError{Zone: zone, Session: cur.Tuple[2].(string), User: cur.Tuple[3].(string)}
			if cur.Expires != nil {
				he.Until = *cur.Expires
			}
			return time.Time{}, he
		}
		if !isHeld {
			tokens := find(es, Tuple{free, zone})
			if len(tokens) == 0 {
				return time.Time{}, fmt.Errorf("pas de jeton pour la zone %q : lancez « linda init »", zone)
			}
			cur = tokens[0]
		}
		r := newRecord(Tuple{held, zone, id, user}, lease)
		c, err := s.add(ctx, r)
		if err != nil {
			return time.Time{}, err
		}
		err = s.apply(ctx, cur.remove(), c)
		if err == nil {
			return *r.Expires, nil
		}
		if !errors.Is(err, ErrConflict) {
			return time.Time{}, err
		}
	}
}

// Announce publishes ("session", id, user, branch), replacing any earlier one.
func (s *Space) Announce(ctx context.Context, id, user, branch string, lease time.Duration) error {
	return s.replaceSession(ctx, id, func(cs []change, _ []Entry) ([]change, error) {
		c, err := s.add(ctx, newRecord(Tuple{session, id, user, branch}, lease))
		return append(cs, c), err
	})
}

// Leave withdraws the session and frees every zone it holds.
func (s *Space) Leave(ctx context.Context, id string) error {
	return s.replaceSession(ctx, id, func(cs []change, es []Entry) ([]change, error) {
		for _, e := range es {
			if Match(Tuple{held, String, id, String}, e.Tuple) {
				c, err := s.add(ctx, newRecord(Tuple{free, e.Tuple[1]}, 0))
				if err != nil {
					return nil, err
				}
				cs = append(cs, e.remove(), c)
			}
		}
		return cs, nil
	})
}

func (s *Space) replaceSession(ctx context.Context, id string, more func([]change, []Entry) ([]change, error)) error {
	for {
		es, err := s.List(ctx)
		if err != nil {
			return err
		}
		var cs []change
		for _, e := range es {
			if Match(Tuple{session, id, String, String}, e.Tuple) {
				cs = append(cs, e.remove())
			}
		}
		if cs, err = more(cs, es); err != nil {
			return err
		}
		if err = s.apply(ctx, cs...); !errors.Is(err, ErrConflict) {
			return err
		}
	}
}

// Collect removes expired tuples and frees zones whose lease has run out.
func (s *Space) Collect(ctx context.Context) (int, error) {
	es, err := s.List(ctx)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, e := range es {
		if !e.expired() {
			continue
		}
		cs := []change{e.remove()}
		if Match(Tuple{held, String, String, String}, e.Tuple) {
			c, err := s.add(ctx, newRecord(Tuple{free, e.Tuple[1]}, 0))
			if err != nil {
				return n, err
			}
			cs = append(cs, c)
		}
		switch err := s.apply(ctx, cs...); {
		case err == nil:
			n++
		case !errors.Is(err, ErrConflict):
			return n, err
		}
	}
	return n, nil
}
