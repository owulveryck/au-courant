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
  linda init                         crée le jeton de chaque zone de .linda.json
  linda gc                           retire les tuples expirés, libère les zones
  linda hook session-start|pre-tool-use|session-end

Dans un motif, ?, ?string, ?number et ?bool acceptent toute valeur du type.
Mettez-les entre guillemets ('?number') : le shell interprète le « ? ».
Codes de sortie : 0 trouvé, 1 rien ne correspond, 2 erreur.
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
	switch {
	case err == nil:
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
	case "in", "rd":
		fs.DurationVar(&timeout, "timeout", 0, "attente maximale")
	case "inp", "rdp", "ls", "init", "gc":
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
	case "init":
		for _, z := range r.cfg.Zones {
			if err := s.InitZone(ctx, z.Name); err != nil {
				return err
			}
			fmt.Println("zone prête :", z.Name)
		}
		return nil
	case "gc":
		n, err := s.Collect(ctx)
		fmt.Printf("%d tuple(s) expiré(s) traité(s)\n", n)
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
