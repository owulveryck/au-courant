// Package tuplespace defines a Linda tuple space, without choosing where it is
// stored. Any type that passes spacetest.Run can serve as a Space.
package tuplespace

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
)

// Space is shared by independent processes. They never address each other:
// they publish tuples, and find those of others by content.
type Space interface {
	// Out adds a tuple.
	Out(ctx context.Context, t Tuple) error
	// Rd returns a tuple that matches p and leaves it in the space. It waits
	// for one until ctx is done. If several match, the choice is arbitrary.
	Rd(ctx context.Context, p Pattern) (Tuple, error)
	// In is Rd, but withdraws the tuple. A tuple is withdrawn by one caller. If
	// the only ones that match were published on another machine, a Space may
	// return ErrElsewhere.
	In(ctx context.Context, p Pattern) (Tuple, error)
	// Since returns, oldest first, the matching tuples added after c and still
	// in the space, with the cursor to use next time. It never waits. The zero
	// Cursor stands for the beginning.
	//
	// Linda has no such operation, but Rd may return the same tuple forever,
	// which makes "what is new?" impossible to ask.
	Since(ctx context.Context, p Pattern, c Cursor) ([]Tuple, Cursor, error)
}

// ErrElsewhere means that a tuple can only be withdrawn where it was published.
var ErrElsewhere = errors.New("publié sur une autre machine : il ne peut être retiré que là-bas")

// Cursor is a position in a Space. Only the Space that made it can read it.
type Cursor string

// Tuple is an ordered list of strings, numbers (float64) and booleans.
type Tuple []any

// Pattern is a list of values and Formals.
type Pattern []any

// Formal is a typed hole in a pattern: it matches any value of its type.
type Formal string

const (
	Any    Formal = "?"
	String Formal = "?string"
	Number Formal = "?number"
	Bool   Formal = "?bool"
)

func (f Formal) accepts(v any) bool {
	ok := false
	switch f {
	case Any:
		ok = true
	case String:
		_, ok = v.(string)
	case Number:
		_, ok = v.(float64)
	case Bool:
		_, ok = v.(bool)
	}
	return ok
}

// Match reports whether t has the length of p, equal values, and values of the
// right type in place of formals. The comparison is exact, never semantic.
func (p Pattern) Match(t Tuple) bool {
	if len(p) != len(t) {
		return false
	}
	for i, want := range p {
		if f, ok := want.(Formal); ok {
			if !f.accepts(t[i]) {
				return false
			}
		} else if want != t[i] {
			return false
		}
	}
	return true
}

func (t Tuple) String() string {
	parts := make([]string, len(t))
	for i, v := range t {
		b, _ := json.Marshal(v)
		parts[i] = string(b)
	}
	return "(" + strings.Join(parts, ", ") + ")"
}
