package core

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	ts "github.com/owulveryck/au-courant/tuplespace"
)

// Whatever a session says or does has the same shape:
//
//	(kind, session, branch, subject, text, time)
//
// An intention and a decision come from the model, through a form. A
// subscription and a modif are recorded by code. Only text is free.
const (
	intention    = "intention"
	decision     = "décision"
	modif        = "modif"
	subscription = "abonnement"
)

const (
	fKind = iota
	fSession
	fBranch
	fSubject
	fText
	fTime
)

// Everything matches all that sessions say or do.
var Everything = ts.Pattern{ts.String, ts.String, ts.String, ts.String, ts.String, ts.String}

// Session is one agent's working session. Branch may be empty.
type Session struct{ ID, Branch string }

func (s Session) publish(ctx context.Context, space ts.Space, kind, subject, text string) error {
	return space.Out(ctx, ts.Tuple{kind, s.ID, s.Branch, subject, text, time.Now().UTC().Format(time.RFC3339)})
}

// subscriptions returns the subjects a session has declared or talked about.
func (s Session) subscriptions(ctx context.Context, space ts.Space) ([]string, error) {
	mine, _, err := space.Since(ctx, ts.Pattern{ts.String, s.ID, ts.String, ts.String, ts.String, ts.String}, "")
	var subjects []string
	for _, t := range mine {
		if k := t[fKind]; k != intention && k != subscription {
			continue
		}
		if z := t[fSubject].(string); !slices.Contains(subjects, z) {
			subjects = append(subjects, z)
		}
	}
	return subjects, err
}

// others returns what other sessions have published after c about subjects, or
// about any subject if subjects is nil.
func (s Session) others(ctx context.Context, space ts.Space, c ts.Cursor, subjects []string) ([]ts.Tuple, ts.Cursor, error) {
	all, next, err := space.Since(ctx, Everything, c)
	return slices.DeleteFunc(all, func(t ts.Tuple) bool {
		return t[fSession] == s.ID || (subjects != nil && !slices.Contains(subjects, t[fSubject].(string)))
	}), next, err
}

// leave withdraws the session's intentions and subscriptions. Decisions and
// modifs remain.
func (s Session) leave(ctx context.Context, space ts.Space) error {
	for _, kind := range []string{intention, subscription} {
		p := ts.Pattern{kind, s.ID, ts.String, ts.String, ts.String, ts.String}
		mine, _, err := space.Since(ctx, p, "")
		if err != nil {
			return err
		}
		for range mine { // they are there, so In does not wait
			if _, err := space.In(ctx, p); err != nil {
				return err
			}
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
		who := "session " + short(t[fSession].(string))
		if t[fBranch] != "" {
			who += fmt.Sprintf(" (branche %s)", t[fBranch])
		}
		var line string
		switch t[fKind] {
		case intention:
			line = fmt.Sprintf("- %s : intention de %s : %q", t[fSubject], who, t[fText])
		case decision:
			line = fmt.Sprintf("- %s : DÉCISION de %s, le %.10s : %q", t[fSubject], who, t[fTime], t[fText])
		case modif:
			line = fmt.Sprintf("- %s : %s a modifié %s", t[fSubject], who, t[fText])
		case subscription:
			line = fmt.Sprintf("- %s : %s travaille aussi dessus", t[fSubject], who)
		default:
			continue
		}
		if seen[line] {
			continue
		}
		seen[line] = true
		if len(lines) == limit {
			lines = append(lines, "- … (plus ancien : « au-courant ls »)")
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
