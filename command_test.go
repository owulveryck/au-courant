package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The test binary stands in for au-courant when a test asks for it.
func TestMain(m *testing.M) {
	if os.Getenv("AUCOURANT_TEST_COMMAND") != "" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// commands returns a function that runs au-courant in a new folder.
func commands(t *testing.T, config string, env ...string) func(wantCode int, args ...string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, configName), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return func(wantCode int, args ...string) string {
		t.Helper()
		cmd := exec.Command(self, args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "AUCOURANT_TEST_COMMAND=1", "AUCOURANT_SPACE=", "AUCOURANT_SUBJECTS=", "AUCOURANT_CLASSIFIER=")
		cmd.Env = append(cmd.Env, env...)
		var out bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &out
		cmd.Run()
		if code := cmd.ProcessState.ExitCode(); code != wantCode {
			t.Fatalf("%v: code %d, want %d: %s", args, code, wantCode, out.String())
		}
		return out.String()
	}
}

func has(t *testing.T, said string, words ...string) {
	t.Helper()
	for _, w := range words {
		if !strings.Contains(said, w) {
			t.Errorf("%q not in %q", w, said)
		}
	}
}

func TestSubjectCommand(t *testing.T) {
	t.Parallel()
	run := commands(t, `{"subjects":[{"name":"cart","description":"the cart","follows":["catalog"]}]}`)
	has(t, run(0, "subject"), "cart : the cart", "suit catalog (sujet inconnu)")
	run(0, "subject", "open", "catalog", "products and prices")
	said := run(0, "subject")
	has(t, said, "catalog : products and prices", "suit catalog\n")
	if strings.Contains(said, "inconnu") {
		t.Errorf("catalog is known: %q", said)
	}
	has(t, run(2, "subject", "open", "catalog", "again"), "existe déjà")
	run(0, "subject", "close", "catalog")
	has(t, run(0, "subject"), "suit catalog (sujet inconnu)")
	has(t, run(2, "subject", "close", "catalog"), "aucun sujet")
	has(t, run(2, "subject", "rename"), "usage")
	has(t, run(2, "nonsense"), "au-courant hook")
}

func TestLsCommand(t *testing.T) {
	t.Parallel()
	space := filepath.Join(t.TempDir(), "space.jsonl")
	log := `{"seq":1,"tuple":["décision","s1","main","cart","ten percent off","2026-01-01T00:00:00Z"]}
{"seq":2,"tuple":["modif","s2","main","export","export/csv.go","2026-01-01T00:00:00Z"]}
{"seq":3,"tuple":["note",3]}
`
	if err := os.WriteFile(space, []byte(log), 0o600); err != nil {
		t.Fatal(err)
	}
	run := commands(t, `{}`, "AUCOURANT_SPACE="+space)
	for _, c := range []struct {
		args      []string
		yes, none string
	}{
		{nil, "ten percent off", "note"}, // what sessions say and do
		{[]string{"modif", "?", "?", "?", "?", "?"}, "export/csv.go", "ten percent"},
		{[]string{"?", "?", "?", "cart", "?", "?"}, "ten percent off", "csv"},
		{[]string{"note", "?number"}, `("note", 3)`, "cart"},
		{[]string{"note", "3"}, `("note", 3)`, "cart"},
	} {
		said := run(0, append([]string{"ls"}, c.args...)...)
		has(t, said, c.yes)
		if strings.Contains(said, c.none) {
			t.Errorf("ls %v: %q in %q", c.args, c.none, said)
		}
	}
	if said := run(0, "ls", "note", "4"); said != "" {
		t.Errorf("nothing matches: %q", said)
	}
	if err := os.WriteFile(space, []byte("damaged\n"+log), 0o600); err != nil {
		t.Fatal(err)
	}
	has(t, run(0, "ls"), "ten percent off", "1 ligne(s) illisible(s)")
}

func TestEvalCommand(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	write("subjects.json", `{"subjects":[{"name":"cart"},{"name":"export"}]}`)
	// Right, then a subject missed, then a false alert on a subject too many, then a failure.
	write("exchanges.jsonl", `{"user":"cart decided","assistant":"ok","subjects":["cart"],"impact":true}
{"user":"csv","assistant":"ok","subjects":["export"],"impact":false}
{"user":"cart decided or not","assistant":"ok","subjects":[],"impact":false}
{"user":"broken","assistant":"ok","subjects":["cart"],"impact":true}
`)
	write("classify.sh", `#!/bin/sh
in=$(cat); s=; i=false
case "${in%%subjects*}" in *broken*) exit 3;; *cart*) s='"cart"';; esac
case "$in" in *decided*) i=true;; esac
printf '{"subjects":[%s],"impact":%s}' "$s" "$i"
`)
	run := commands(t, `{}`, "AUCOURANT_CLASSIFIER="+filepath.Join(dir, "classify.sh"))
	said := run(0, "eval", dir)
	has(t, said, "Échanges : 4, dont 1 en échec", "sujets retrouvés         1/2", "sujet en trop 1",
		"alertes justifiées       1/2", "annonces détectées       1/1", `écart : "csv"`, `écart : "cart decided or not"`)
	if strings.Contains(said, `écart : "cart decided" `) {
		t.Errorf("that one was right: %s", said)
	}
	write("exchanges.jsonl", "")
	has(t, run(2, "eval", dir), "aucun échange")
	has(t, run(2, "eval"), "usage")
	has(t, commands(t, `{}`)(2, "eval", dir), "AUCOURANT_CLASSIFIER")
}
