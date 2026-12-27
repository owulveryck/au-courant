package core

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// What is settled is often said first, or last: a long text keeps both.
func TestExcerpt(t *testing.T) {
	for name, text := range map[string]string{
		"empty":     "",
		"short":     "é tranché",
		"the limit": strings.Repeat("é", 4000),
	} {
		if got := excerpt(text); got != text {
			t.Errorf("%s: changed to %d characters", name, utf8.RuneCountInString(got))
		}
	}
	for _, more := range []int{4001 - 14, 100_000} {
		got := excerpt("DÉBUT " + strings.Repeat("é", more) + " FIN été")
		if n := utf8.RuneCountInString(got); n != 4000 || !utf8.ValidString(got) {
			t.Errorf("%d characters", n)
		}
		if !strings.HasPrefix(got, "DÉBUT é") || !strings.HasSuffix(got, "é FIN été") || strings.Count(got, "[…]") != 1 {
			t.Errorf("%.40q … %q", got, got[len(got)-40:])
		}
	}
}
