// Package core holds the rules by which working sessions keep each other
// informed. It knows nothing of Git, Claude Code, files or models: it reaches
// them through the ports below, and tuplespace.Space.
package core

import (
	"context"
	"fmt"
	"slices"
	"time"

	ts "github.com/owulveryck/au-courant/tuplespace"
)

// Subject is something sessions can work on. Paths is optional: a subject with
// paths is recognised by the files being edited, any other by a Classifier.
// Follows names the subjects this one depends on: whoever joins it hears about
// them too, but not about those that they follow in turn.
type Subject struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Paths       []string `json:"paths,omitempty"`
	Follows     []string `json:"follows,omitempty"`
}

// Source is the port to the list of subjects. The list may change at any time.
type Source interface {
	Subjects(ctx context.Context) ([]Subject, error)
}

// Exchange is one turn of a conversation. Assistant is empty when the person
// has just spoken.
type Exchange struct {
	User      string `json:"user"`
	Assistant string `json:"assistant,omitempty"`
}

// Verdict is what a Classifier makes of an exchange.
type Verdict struct {
	// Subjects are names taken from the list, and only from it.
	Subjects []string `json:"subjects"`
	// Impact tells whether the exchange settles something new that may change
	// the work of others.
	Impact bool `json:"impact"`
}

// Classifier is the port to a quick judgement on a conversation. It chooses
// among subjects, and never creates one.
type Classifier interface {
	Classify(ctx context.Context, e Exchange, among []Subject) (Verdict, error)
}

// State is what must be remembered about a session between two events.
type State struct {
	Cursor    ts.Cursor `json:"cursor"`    // what it has been told
	Prompt    string    `json:"prompt"`    // what the person last said
	Announced bool      `json:"announced"` // a decision was announced this turn
	Pending   string    `json:"pending"`   // what to tell it at the next message
	Seen      time.Time `json:"seen"`      // its last sign of life
	Joined    []string  `json:"joined"`    // subjects whose past it has been told
	Telling   []Telling `json:"telling"`   // what may not have reached it
	Told      int       `json:"told"`      // how many times it was told something
}

// Telling is what a hook is about to say. A hook can be killed before it does:
// what is not confirmed after a while is said again.
type Telling struct {
	ID       int       `json:"id"`
	At       time.Time `json:"at"`
	Text     string    `json:"text"`
	Decision bool      `json:"decision"`
}

// Memory is the port to where states are kept. An unknown session has a zero
// State.
type Memory interface {
	// Update lets f read and change a state, and keeps the result unless f
	// fails. An agent may run several hooks at once: what one does with a state
	// is over before another sees it. So f must be quick, and not call Update.
	Update(session string, f func(*State) error) error
	Forget(session string) error
}

// Sources joins several sources. If two subjects have the same name, the first
// one wins.
type Sources []Source

func (all Sources) Subjects(ctx context.Context) ([]Subject, error) {
	var joined []Subject
	for _, src := range all {
		subjects, err := src.Subjects(ctx)
		if err != nil {
			return nil, err
		}
		for _, s := range subjects {
			if s.Name == "" {
				return nil, fmt.Errorf("un sujet n'a pas de nom")
			}
			if !slices.Contains(Names(joined), s.Name) {
				joined = append(joined, s)
			}
		}
	}
	return joined, nil
}

// Names returns the names of subjects.
func Names(subjects []Subject) []string {
	names := make([]string, len(subjects))
	for i, s := range subjects {
		names[i] = s.Name
	}
	return names
}

// withFollowed adds to names the subjects that they follow. One that is not in
// the list is kept: it may be opened later.
func withFollowed(names []string, subjects []Subject) []string {
	all := slices.Clone(names)
	for _, s := range subjects {
		if slices.Contains(names, s.Name) {
			all = append(all, s.Follows...)
		}
	}
	return all
}

// SpaceSubjects is a Source that keeps subjects in the space itself, as
// ("sujet", name, description), so that they can be opened and closed at any
// time.
type SpaceSubjects struct{ Space ts.Space }

const subjectKind = "sujet"

// AllSubjects matches the tuples of SpaceSubjects.
var AllSubjects = ts.Pattern{subjectKind, ts.String, ts.String}

func (s SpaceSubjects) Subjects(ctx context.Context) ([]Subject, error) {
	tuples, _, err := s.Space.Since(ctx, AllSubjects, "")
	var subjects []Subject
	for _, t := range tuples {
		subjects = append(subjects, Subject{Name: t[1].(string), Description: t[2].(string)})
	}
	return subjects, err
}

// Open adds a subject.
func (s SpaceSubjects) Open(ctx context.Context, name, description string) error {
	name, err := clean("nom", name, 60)
	if err != nil {
		return err
	}
	if description, err = clean("description", description, maxText); err != nil {
		return err
	}
	return s.Space.Out(ctx, ts.Tuple{subjectKind, name, description})
}

// Close withdraws a subject. What was said about it remains.
func (s SpaceSubjects) Close(ctx context.Context, name string) error {
	p := ts.Pattern{subjectKind, name, ts.String}
	found, _, err := s.Space.Since(ctx, p, "")
	if err != nil {
		return err
	}
	if len(found) == 0 {
		return fmt.Errorf("aucun sujet %q dans l'espace", name)
	}
	for range found { // they are there, so In does not wait
		if _, err := s.Space.In(ctx, p); err != nil {
			return err
		}
	}
	return nil
}
