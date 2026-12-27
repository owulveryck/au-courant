package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Tuple is a finite ordered list of strings, numbers (float64) and booleans.
type Tuple []any

// Formal is a typed hole in a pattern: it matches any value of its type.
type Formal string

const (
	Any    Formal = "?"
	String Formal = "?string"
	Number Formal = "?number"
	Bool   Formal = "?bool"
)

func (f Formal) accepts(v any) bool {
	switch f {
	case Any:
		return true
	case String:
		_, ok := v.(string)
		return ok
	case Number:
		_, ok := v.(float64)
		return ok
	case Bool:
		_, ok := v.(bool)
		return ok
	}
	return false
}

// Match reports whether t matches pattern: same arity, equal actuals, and
// formals of the right type.
func Match(pattern, t Tuple) bool {
	if len(pattern) != len(t) {
		return false
	}
	for i, p := range pattern {
		if f, ok := p.(Formal); ok {
			if !f.accepts(t[i]) {
				return false
			}
		} else if p != t[i] {
			return false
		}
	}
	return true
}

func (t Tuple) String() string {
	parts := make([]string, len(t))
	for i, v := range t {
		if f, ok := v.(Formal); ok {
			parts[i] = string(f)
			continue
		}
		b, _ := json.Marshal(v)
		parts[i] = string(b)
	}
	return "(" + strings.Join(parts, ", ") + ")"
}

// parseFields turns command line arguments into a tuple. Numbers, booleans and
// quoted strings are read as JSON; anything else is a plain string. Formals are
// only legal in patterns.
func parseFields(args []string, pattern bool) (Tuple, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("tuple vide")
	}
	t := make(Tuple, len(args))
	for i, a := range args {
		if strings.HasPrefix(a, "?") {
			f := Formal(a)
			switch f {
			case Any, String, Number, Bool:
			default:
				return nil, fmt.Errorf("champ formel inconnu %q (attendu : ?, ?string, ?number, ?bool)", a)
			}
			if !pattern {
				return nil, fmt.Errorf("%q est un champ formel : out n'accepte que des valeurs", a)
			}
			t[i] = f
			continue
		}
		var v any
		if json.Unmarshal([]byte(a), &v) == nil {
			switch v.(type) {
			case string, float64, bool:
				t[i] = v
				continue
			}
		}
		t[i] = a
	}
	return t, nil
}

// record is what is stored in the space: a tuple and its optional expiry.
type record struct {
	Tuple   Tuple      `json:"tuple"`
	Expires *time.Time `json:"expires,omitempty"`
}

func newRecord(t Tuple, ttl time.Duration) record {
	r := record{Tuple: t}
	if ttl > 0 {
		e := time.Now().Add(ttl).UTC()
		r.Expires = &e
	}
	return r
}

func (r record) expired() bool {
	return r.Expires != nil && !time.Now().Before(*r.Expires)
}
