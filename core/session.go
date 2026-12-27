package core

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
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
	replacement  = "remplacement" // text: the refs of the old and new decisions
)

// A sign of life is ("présence", session, time). It has its own shape: it says
// nothing about a subject.
const presence = "présence"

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
	return space.Out(ctx, s.tuple(kind, subject, text))
}

func (s Session) tuple(kind, subject, text string) ts.Tuple {
	return ts.Tuple{kind, s.ID, s.Branch, subject, text, time.Now().UTC().Format(time.RFC3339)}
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
// about any subject if subjects is nil. Decisions that no longer hold are left out.
func (s Session) others(ctx context.Context, space ts.Space, c ts.Cursor, subjects []string) ([]ts.Tuple, ts.Cursor, error) {
	all, next, err := space.Since(ctx, Everything, c)
	unseen := map[string]bool{} // decisions the session has never been shown
	if slices.ContainsFunc(all, func(t ts.Tuple) bool { return t[fKind] == replacement }) {
		for _, t := range all {
			if t[fKind] == decision && t[fSession] != s.ID {
				unseen[ref(t)] = true
			}
		}
	}
	return slices.DeleteFunc(InForce(all), func(t ts.Tuple) bool {
		if t[fKind] == replacement {
			if old, _ := replaced(t); unseen[old] {
				return true // no need to hear that it is gone
			}
		}
		return t[fSession] == s.ID || (subjects != nil && !slices.Contains(subjects, t[fSubject].(string)))
	}), next, err
}

// ref names a decision in a few characters, for a model to quote.
func ref(t ts.Tuple) string {
	sum := sha256.Sum256([]byte(t.String()))
	return hex.EncodeToString(sum[:3])
}

func replaced(t ts.Tuple) (old, by string) {
	old, by, _ = strings.Cut(t[fText].(string), " ")
	return old, by
}

// InForce drops, in place, the decisions that another one replaces.
func InForce(tuples []ts.Tuple) []ts.Tuple {
	gone := map[string]bool{}
	for _, t := range tuples {
		if t[fKind] == replacement {
			old, _ := replaced(t)
			gone[old] = true
		}
	}
	if len(gone) == 0 {
		return tuples
	}
	return slices.DeleteFunc(tuples, func(t ts.Tuple) bool { return t[fKind] == decision && gone[ref(t)] })
}

// alive records a sign of life, in place of the previous one.
func (s Session) alive(ctx context.Context, space ts.Space) error {
	return replace(ctx, space, ts.Pattern{presence, s.ID, ts.String}, ts.Tuple{presence, s.ID, time.Now().UTC().Format(time.RFC3339)})
}

// modified records that a file has changed. Only the last time is kept: it is
// also the one that others have yet to hear about.
func (s Session) modified(ctx context.Context, space ts.Space, subject, file string) error {
	return replace(ctx, space, ts.Pattern{modif, s.ID, ts.String, subject, file, ts.String}, s.tuple(modif, subject, file))
}

// replace publishes t, then withdraws the earlier tuples that match p: stopped
// halfway, it leaves one too many, not none.
func replace(ctx context.Context, space ts.Space, p ts.Pattern, t ts.Tuple) error {
	old, _, err := space.Since(ctx, p, "")
	if err != nil {
		return err
	}
	if err := space.Out(ctx, t); err != nil {
		return err
	}
	for _, o := range old {
		if err := withdraw(ctx, space, ts.Pattern(o), 1); err != nil {
			return err
		}
	}
	return nil
}

// withdraw takes away n tuples that match p, which only this session writes.
func withdraw(ctx context.Context, space ts.Space, p ts.Pattern, n int) error {
	// Another hook of the session may be doing the same: never wait for long. And
	// a session that edits several clones publishes in each of them.
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	for range n {
		if _, err := space.In(ctx, p); errors.Is(err, context.DeadlineExceeded) || errors.Is(err, ts.ErrElsewhere) {
			return nil
		} else if err != nil {
			return err
		}
	}
	return nil
}

// lastSigns returns when each session last gave a sign of life. Whatever it
// published counts as one.
func lastSigns(ctx context.Context, space ts.Space) map[string]time.Time {
	last := map[string]time.Time{}
	note := func(p ts.Pattern, at int) {
		found, _, _ := space.Since(ctx, p, "") // an extra: never a reason to lose the news
		for _, t := range found {
			id := t[fSession].(string)
			if when, err := time.Parse(time.RFC3339, t[at].(string)); err == nil && when.After(last[id]) {
				last[id] = when
			}
		}
	}
	note(ts.Pattern{presence, ts.String, ts.String}, 2)
	note(Everything, fTime)
	return last
}

// idle tells how long a session has been silent, if it is worth telling. It
// may have crashed, or its person may be away: only the reader can judge.
func idle(last time.Time) string {
	d := time.Since(last)
	switch {
	case last.IsZero() || d < 30*time.Minute:
		return ""
	case d < time.Hour:
		return fmt.Sprintf(", inactive depuis %d min", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf(", inactive depuis %d h", int(d.Hours()))
	}
	return fmt.Sprintf(", inactive depuis %d jours", int(d.Hours()/24))
}

// leave withdraws the session's intentions, subscriptions and signs of life.
// Decisions and modifs remain.
func (s Session) leave(ctx context.Context, space ts.Space) error {
	for _, p := range []ts.Pattern{
		{intention, s.ID, ts.String, ts.String, ts.String, ts.String},
		{subscription, s.ID, ts.String, ts.String, ts.String, ts.String},
		{presence, s.ID, ts.String},
	} {
		mine, _, err := space.Since(ctx, p, "")
		if err != nil {
			return err
		}
		if err := withdraw(ctx, space, p, len(mine)); err != nil {
			return err
		}
	}
	return nil
}

// describe renders tuples for a model. Text written by others is quoted, and
// repeated modifs of a file are told once. Only modifs are limited in number:
// what is left out here counts as told, so a decision must never be.
func describe(tuples []ts.Tuple, last map[string]time.Time) string {
	const limit = 40
	modifs := 0
	var lines []string
	seen := map[string]bool{}
	for _, t := range slices.Backward(tuples) { // the latest matter most
		who := "session " + short(t[fSession].(string))
		if t[fBranch] != "" {
			who += fmt.Sprintf(" (branche %s)", t[fBranch])
		}
		silent := idle(last[t[fSession].(string)])
		var line string
		switch t[fKind] {
		case intention:
			line = fmt.Sprintf("- %s : intention de %s%s : %q", t[fSubject], who, silent, t[fText])
		case decision:
			line = fmt.Sprintf("- %s : DÉCISION %s de %s, le %.10s : %q", t[fSubject], ref(t), who, t[fTime], t[fText])
		case modif:
			line = fmt.Sprintf("- %s : %s a modifié %s", t[fSubject], who, t[fText])
		case subscription:
			line = fmt.Sprintf("- %s : %s travaille aussi dessus%s", t[fSubject], who, silent)
		case replacement:
			old, by := replaced(t)
			line = fmt.Sprintf("- %s : la décision %s ne vaut plus, %s la remplace", t[fSubject], old, by)
		default:
			continue
		}
		if seen[line] {
			continue
		}
		seen[line] = true
		if t[fKind] == modif {
			if modifs++; modifs > limit {
				continue
			}
		}
		lines = append(lines, line)
	}
	if modifs > limit {
		lines = append(lines, fmt.Sprintf("- … et %d modifications plus anciennes (« au-courant ls »)", modifs-limit))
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
