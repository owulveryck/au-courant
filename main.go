// Command au-courant lets the working sessions of agents tell each other what they
// are doing, through a tuple space.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/owulveryck/au-courant/core"
	ts "github.com/owulveryck/au-courant/tuplespace"
)

const usage = `au-courant : ce que font les sessions d'agents, dans un espace de tuples

  au-courant hook                  traite un événement Claude Code lu sur l'entrée standard
  au-courant mcp                   sert les outils de déclaration à Claude Code
  au-courant ls [champ...]         affiche les tuples ; '?' accepte toute valeur
  au-courant subject               affiche les sujets suivis
  au-courant subject open NOM DESC ouvre un sujet
  au-courant subject close NOM     ferme un sujet ouvert ainsi
  au-courant share                 dit si l'espace est partagé avec d'autres machines
  au-courant share on [DEPOT]      le partage par le dépôt Git distant (origin par défaut)
  au-courant share now             envoie et reçoit tout de suite
  au-courant share off             arrête, et reprend ce qui a été partagé
  au-courant eval DOSSIER          mesure le classifieur sur des échanges annotés

Un tuple : (genre, session, branche, sujet, texte, heure)
Genres : intention, décision, modif, abonnement, remplacement

AUCOURANT_SUBJECTS    commande qui fournit d'autres sujets
AUCOURANT_CLASSIFIER  « claude », ou une commande
AUCOURANT_SPACE       fichier de l'espace local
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
		var w *workspace
		if w, err = openWorkspace(ctx, "."); err == nil {
			err = serveMCP(ctx, w.core.Source, 5*time.Second, os.Stdin, os.Stdout)
		}
	case "ls":
		err = list(ctx, os.Args[2:])
	case "subject":
		err = subject(ctx, os.Args[2:])
	case "share":
		err = share(ctx, os.Args[2:], os.Stdout)
	case "eval":
		if len(os.Args) != 3 {
			err = errors.New("usage : au-courant eval DOSSIER")
		} else {
			err = evaluate(ctx, classifier(), os.Args[2], os.Stdout)
		}
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "au-courant :", err)
		os.Exit(2)
	}
}

func subject(ctx context.Context, args []string) error {
	w, err := openWorkspace(ctx, ".")
	if err != nil {
		return err
	}
	switch {
	case len(args) == 0:
		subjects, err := w.core.Source.Subjects(ctx)
		for _, s := range subjects {
			fmt.Printf("%s : %s\n", s.Name, s.Description)
			for _, f := range s.Follows {
				note := ""
				if !slices.Contains(core.Names(subjects), f) {
					note = " (sujet inconnu)"
				}
				fmt.Printf("  suit %s%s\n", f, note)
			}
		}
		return err
	case len(args) == 3 && args[0] == "open":
		subjects, err := w.core.Source.Subjects(ctx)
		if err != nil {
			return err
		}
		if slices.Contains(core.Names(subjects), args[1]) {
			return fmt.Errorf("le sujet %q existe déjà", args[1])
		}
		return w.opened.Open(ctx, args[1], args[2])
	case len(args) == 2 && args[0] == "close":
		return w.opened.Close(ctx, args[1])
	}
	return errors.New("usage : au-courant subject [open NOM DESCRIPTION | close NOM]")
}

func list(ctx context.Context, args []string) error {
	w, err := openWorkspace(ctx, ".")
	if err != nil {
		return err
	}
	p := core.Everything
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
	found, _, err := w.core.Space.Since(ctx, p, "")
	for _, t := range found {
		fmt.Println(t)
	}
	if err != nil {
		return err
	}
	if s, ok := w.core.Space.(interface{ Damaged() (int, error) }); ok {
		if n, err := s.Damaged(); err == nil && n > 0 {
			fmt.Fprintf(os.Stderr, "au-courant : %d ligne(s) illisible(s) dans l'espace, ignorée(s)\n", n)
		}
	}
	return nil
}
