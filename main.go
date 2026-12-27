// Command linda is a tuple space for teams and their agents, kept in the refs
// of a Git remote.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sort"
	"time"
)

const usage = `linda : un espace de tuples dans un dépôt Git

  linda out [-ttl 1h] champ...       dépose un tuple
  linda rd  [-timeout 30s] motif...  lit un tuple, attend s'il n'y en a pas
  linda in  [-timeout 30s] motif...  retire un tuple, attend s'il n'y en a pas
  linda rdp motif...                 comme rd, sans attendre
  linda inp motif...                 comme in, sans attendre
  linda ls  [motif...]               lit tous les tuples correspondants
  linda done [branche...]            oublie des branches mergées ou abandonnées
  linda lock [-ttl 1h] nom           réserve une ressource unique
  linda unlock nom                   rend la ressource
  linda gc                           oublie les branches supprimées, les tuples expirés
  linda hook session-start|pre-tool-use|session-end

Dans un motif, ?, ?string, ?number et ?bool acceptent toute valeur du type.
Mettez-les entre guillemets ('?number') : le shell interprète le « ? ».
Codes de sortie : 0 réussite, 1 rien ne correspond ou ressource déjà réservée, 2 erreur.
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if os.Args[1] == "hook" {
		event := ""
		if len(os.Args) > 2 {
			event = os.Args[2]
		}
		os.Exit(runHook(ctx, event, os.Stdin, os.Stdout, os.Stderr))
	}
	err := run(ctx, os.Args[1], os.Args[2:])
	var he *HeldError
	switch {
	case err == nil:
	case errors.As(err, &he):
		fmt.Fprintln(os.Stderr, "linda :", err)
		os.Exit(1)
	case errors.Is(err, ErrNoMatch), errors.Is(err, context.DeadlineExceeded):
		fmt.Fprintln(os.Stderr, "linda :", ErrNoMatch)
		os.Exit(1)
	default:
		fmt.Fprintln(os.Stderr, "linda :", err)
		os.Exit(2)
	}
}

func run(ctx context.Context, cmd string, args []string) error {
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	fs.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	var ttl, timeout time.Duration
	switch cmd {
	case "out":
		fs.DurationVar(&ttl, "ttl", 0, "durée de vie")
	case "lock":
		fs.DurationVar(&ttl, "ttl", time.Hour, "durée de la réservation")
	case "in", "rd":
		fs.DurationVar(&timeout, "timeout", 0, "attente maximale")
	case "inp", "rdp", "ls", "done", "unlock", "gc":
	default:
		fmt.Fprint(os.Stderr, usage)
		return fmt.Errorf("commande inconnue %q", cmd)
	}
	fs.Parse(args)
	r, err := openRepo(ctx, ".")
	if err != nil {
		return err
	}
	s := r.space

	switch cmd {
	case "done":
		branches := fs.Args()
		if len(branches) == 0 {
			branches = []string{r.branch(ctx)}
		}
		n, err := s.Done(ctx, branches...)
		fmt.Printf("%d tuple(s) retiré(s)\n", n)
		return err
	case "lock", "unlock":
		if fs.NArg() != 1 {
			return fmt.Errorf("%s attend un nom de ressource", cmd)
		}
		if cmd == "unlock" {
			return s.Unlock(ctx, fs.Arg(0), r.user(ctx), r.branch(ctx))
		}
		if ttl <= 0 {
			return errors.New("-ttl doit être positif")
		}
		return s.Lock(ctx, fs.Arg(0), r.user(ctx), r.branch(ctx), ttl)
	case "gc":
		n, err := s.Sweep(ctx)
		fmt.Printf("%d tuple(s) retiré(s) ou libéré(s)\n", n)
		return err
	case "ls":
		var es []Entry
		if fs.NArg() == 0 {
			if es, err = s.List(ctx); err != nil {
				return err
			}
		} else {
			p, err := parseFields(fs.Args(), true)
			if err != nil {
				return err
			}
			if es, err = s.Find(ctx, p); err != nil {
				return err
			}
		}
		var lines []string
		for _, e := range es {
			if !e.expired() {
				lines = append(lines, e.Tuple.String())
			}
		}
		sort.Strings(lines)
		for _, l := range lines {
			fmt.Println(l)
		}
		return nil
	}

	t, err := parseFields(fs.Args(), cmd != "out")
	if err != nil {
		return err
	}
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	var got Tuple
	switch cmd {
	case "out":
		return s.Out(ctx, t, ttl)
	case "rd":
		got, err = s.Rd(ctx, t)
	case "in":
		got, err = s.In(ctx, t)
	case "rdp":
		got, err = s.Rdp(ctx, t)
	case "inp":
		got, err = s.Inp(ctx, t)
	}
	if err == nil {
		fmt.Println(got)
	}
	return err
}
