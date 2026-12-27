package main

import "testing"

// A demo that types must never answer a question in place of the person.
func TestTypedOnlySeesThePrompt(t *testing.T) {
	const box = "● Hello\n\n──────────────\n❯ How should teams\n  sign in?\n──────────────\n  ⏵⏵ manual mode"
	for name, c := range map[string]struct {
		screen, text string
		free         bool
	}{
		"prompt":       {box, "Howshouldteamssignin?", true},
		"empty prompt": {"──────────────\n❯ \n──────────────", "", true},
		"nothing yet":  {"", "", false},
		"trust":        {" Trust this folder?\n\n ❯ No, exit\n   Yes, I trust this folder\n\n enter to confirm · esc to cancel", "", false},
		"above prompt": {"  Teach auto mode?\n  ❯ 1. Yes\n    2. Not now\n  enter to confirm · esc to cancel\n" + box, "", false},
		"no prompt":    {"▔▔▔▔\n  Also scan shell history     on\n    Continue\n  ↑/↓ to navigate · space to toggle · esc to cancel", "", false},
		"unknown menu": {"  Something new?\n  ❯ 1. Yes\n    2. No", "", false},
	} {
		if text, free := typed(c.screen); text != c.text || free != c.free {
			t.Errorf("%s: %q %v", name, text, free)
		}
	}
}
