package main

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	ts "github.com/owulveryck/llm-linda/tuplespace"
)

// Every tuple has the same shape:
//
//	(kind, session, branch, zone, text, time)
//
// An intention and a decision come from the model, through a form. A modif is a
// fact, recorded by a hook. Only text is free, and code fills in the rest.
const (
	intention = "intention"
	decision  = "décision"
	modif     = "modif"
)

const (
	fKind = iota
	fSession
	fBranch
	fZone
	fText
	fTime
)

var everything = ts.Pattern{ts.String, ts.String, ts.String, ts.String, ts.String, ts.String}

// Session is one agent's working session, as seen from the space.
type Session struct {
	ID, Branch string
	Space      ts.Space
}

func (s *Session) publish(ctx context.Context, kind, zone, text string) error {
	return s.Space.Out(ctx, ts.Tuple{kind, s.ID, s.Branch, zone, text, time.Now().UTC().Format(time.RFC3339)})
}

// zones returns the zones for which the session has declared an intention.
// They are also its subscriptions.
func (s *Session) zones(ctx context.Context) ([]string, error) {
	mine, _, err := s.Space.Since(ctx, ts.Pattern{intention, s.ID, ts.String, ts.String, ts.String, ts.String}, "")
	var zones []string
	for _, t := range mine {
		if z := t[fZone].(string); !slices.Contains(zones, z) {
			zones = append(zones, z)
		}
	}
	return zones, err
}

// news returns what others have published after c, limited to zones, or in
// every zone if zones is nil.
func (s *Session) news(ctx context.Context, c ts.Cursor, zones []string) ([]ts.Tuple, ts.Cursor, error) {
	all, next, err := s.Space.Since(ctx, everything, c)
	return slices.DeleteFunc(all, func(t ts.Tuple) bool {
		return t[fSession] == s.ID || (zones != nil && !slices.Contains(zones, t[fZone].(string)))
	}), next, err
}

// leave withdraws the session's intentions. Decisions and modifs remain.
func (s *Session) leave(ctx context.Context) error {
	p := ts.Pattern{intention, s.ID, ts.String, ts.String, ts.String, ts.String}
	mine, _, err := s.Space.Since(ctx, p, "")
	if err != nil {
		return err
	}
	for range mine { // they are there, so In does not wait
		if _, err := s.Space.In(ctx, p); err != nil {
			return err
		}
	}
	return nil
}

// describe renders tuples for a model. Text written by others is quoted, and
// repeated modifs of a file are told once.
func describe(tuples []ts.Tuple) string {
	const limit = 40
	var lines []string
	seen := map[string]bool{}
	for _, t := range slices.Backward(tuples) { // the latest matter most
		who := fmt.Sprintf("session %s (branche %s)", short(t[fSession].(string)), t[fBranch])
		var line string
		switch t[fKind] {
		case intention:
			line = fmt.Sprintf("- %s : intention de %s : %q", t[fZone], who, t[fText])
		case decision:
			line = fmt.Sprintf("- %s : DÉCISION de %s : %q", t[fZone], who, t[fText])
		case modif:
			line = fmt.Sprintf("- %s : %s a modifié %s", t[fZone], who, t[fText])
		default:
			continue
		}
		if seen[line] {
			continue
		}
		seen[line] = true
		if len(lines) == limit {
			lines = append(lines, "- … (plus ancien : « linda ls »)")
			break
		}
		lines = append(lines, line)
	}
	slices.Reverse(lines)
	return strings.Join(lines, "\n")
}

func short(id string) string {
	if r := []rune(id); len(r) > 8 {
		return string(r[:8])
	}
	return id
}
