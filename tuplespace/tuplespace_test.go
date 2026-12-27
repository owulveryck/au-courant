package tuplespace

import "testing"

func TestMatch(t *testing.T) {
	tup := Tuple{"pr", 17.0, true}
	for _, c := range []struct {
		p    Pattern
		want bool
	}{
		{Pattern{"pr", 17.0, true}, true},
		{Pattern{"pr", Number, Bool}, true},
		{Pattern{Any, Any, Any}, true},
		{Pattern{"pr", String, true}, false},
		{Pattern{"pr", 18.0, true}, false},
		{Pattern{"pr", 17.0}, false},
	} {
		if got := c.p.Match(tup); got != c.want {
			t.Errorf("%v.Match(%v) = %v", c.p, tup, got)
		}
	}
}
