// Command linda lets the working sessions of agents tell each other what they
// are doing, through a tuple space.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	ts "github.com/owulveryck/llm-linda/tuplespace"
)

const usage = `linda : ce que font les sessions d'agents, dans un espace de tuples

  linda hook          traite un événement Claude Code lu sur l'entrée standard
  linda mcp           sert les outils de déclaration à Claude Code
  linda ls [champ...] affiche les tuples ; '?' accepte toute valeur

Un tuple : (genre, session, branche, zone, texte, heure)
Genres : intention, décision, modif
`

func main() {
	ctx := context.Background()
	cmd := ""
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	var err error
	switch cmd {
	case "hook":
		os.Exit(runHook(ctx, os.Stdin, os.Stdout, os.Stderr))
	case "mcp":
		var r *repo
		if r, err = openRepo(ctx, "."); err == nil {
			err = serveMCP(r.zones, os.Stdin, os.Stdout)
		}
	case "ls":
		err = list(ctx, os.Args[2:])
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "linda :", err)
		os.Exit(2)
	}
}

func list(ctx context.Context, args []string) error {
	r, err := openRepo(ctx, ".")
	if err != nil {
		return err
	}
	p := everything
	if len(args) > 0 {
		p = nil
		for _, a := range args {
			var v any
			switch f := ts.Formal(a); f {
			case ts.Any, ts.String, ts.Number, ts.Bool:
				v = f
			default:
				if json.Unmarshal([]byte(a), &v) != nil {
					v = a
				}
			}
			p = append(p, v)
		}
	}
	found, _, err := r.space.Since(ctx, p, "")
	for _, t := range found {
		fmt.Println(t)
	}
	return err
}
