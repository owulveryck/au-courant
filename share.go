package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/owulveryck/au-courant/adapter/gitshare"
	"github.com/owulveryck/au-courant/adapter/local"
)

const shareUsage = "usage : au-courant share [on [--public] [DEPOT_DISTANT] | now | off]"

// share handles the command of the same name.
func share(ctx context.Context, args []string, out io.Writer) error {
	if len(args) == 2 && args[0] == "run" { // started by a hook
		space, err := local.Open(filepath.Join(args[1], "space.jsonl"))
		if err != nil {
			return err
		}
		return gitshare.Share{Dir: args[1], Store: space}.Run(ctx, gitshare.Usual)
	}
	w, err := openWorkspace(ctx, ".")
	if err != nil {
		return err
	}
	if w.share == nil {
		return errors.New("le partage demande un dépôt Git, et l'espace par défaut (sans AUCOURANT_SPACE)")
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	switch {
	case len(args) == 0:
		return shareStatus(w.share, out)
	case args[0] == "on":
		return shareOn(ctx, w.share, args[1:], out)
	case len(args) == 1 && (args[0] == "now" || args[0] == "off"):
		c, err := w.share.Config()
		if err != nil {
			return err
		}
		if c == nil {
			return errors.New("le partage n'est pas actif")
		}
		if args[0] == "now" {
			return w.share.Round(ctx)
		}
		if err := w.share.Off(ctx); err != nil {
			return fmt.Errorf("le partage reste actif, rien n'a pu être repris : %w", err)
		}
		fmt.Fprintf(out, "Partage arrêté : ce que cette machine partageait est retiré de %s.\n", c.Remote)
		return nil
	}
	return errors.New(shareUsage)
}

func shareStatus(s *gitshare.Share, out io.Writer) error {
	c, err := s.Config()
	if err != nil {
		return err
	}
	if c == nil {
		fmt.Fprintln(out, "Partage inactif : l'espace reste sur cette machine. « au-courant share on » l'active.")
		return nil
	}
	origins, err := s.Store.Origins()
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Partage actif par %s, avec %d autre(s) machine(s) ou clone(s).\n", c.Remote, len(origins))
	st := s.Status()
	if !st.OK.IsZero() {
		fmt.Fprintf(out, "Dernier échange réussi : %s.\n", st.OK.Format(time.DateTime))
	}
	if st.Failed != "" {
		fmt.Fprintf(out, "Le dernier a échoué : %s\n", st.Failed)
	}
	return nil
}

func shareOn(ctx context.Context, s *gitshare.Share, args []string, out io.Writer) error {
	public, asked := false, ""
	for _, a := range args {
		switch {
		case a == "--public":
			public = true
		case asked == "" && a != "":
			asked = a
		default:
			return errors.New(shareUsage)
		}
	}
	remote, url, err := s.Remote(ctx, asked)
	if err != nil {
		return err
	}
	seen := visibility(ctx, url)
	if seen == isPublic && !public {
		return fmt.Errorf("%s est un dépôt public : décisions, noms de fichiers et de branches seraient lisibles par tout le monde. "+
			"Si c'est voulu : au-courant share on --public", remote)
	}
	own, err := s.Store.Own()
	if err != nil {
		return err
	}
	if err := s.On(ctx, remote); err != nil {
		return fmt.Errorf("le partage n'est pas activé : %w", err)
	}
	fmt.Fprintf(out, "Partage actif par %s. Ce que les sessions disent et font ici (décisions, intentions, noms de fichiers et de branches) "+
		"est lisible par tous ceux qui lisent ce dépôt, y compris les %d éléments déjà présents.\n", remote, len(own))
	if seen == unknown {
		fmt.Fprintln(out, "Je n'ai pas pu vérifier si ce dépôt est public.")
	}
	fmt.Fprintln(out, "Pour arrêter et tout reprendre : au-courant share off")
	return nil
}

type visible int

const (
	unknown visible = iota
	isPublic
	isPrivate
)

var (
	onGitHub  = regexp.MustCompile(`^(?:https://(?:[^/@]*@)?github\.com/|ssh://git@github\.com(?::22)?/|git@github\.com:)([\w.-]+/[\w.-]+?)(?:\.git)?/?$`)
	gitHubURL = "https://github.com/" // changed by tests
)

// visibility asks GitHub, as nobody in particular, whether it would show the
// repository.
func visibility(ctx context.Context, url string) visible {
	at := onGitHub.FindStringSubmatch(url)
	if at == nil {
		return unknown
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, gitHubURL+at[1]+".git/info/refs?service=git-upload-pack", nil)
	if err != nil {
		return unknown
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return unknown
	}
	res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
		return isPublic
	case http.StatusUnauthorized, http.StatusNotFound:
		return isPrivate
	}
	return unknown
}

// catchUp receives what others did while nobody was here. It is only worth
// waiting for when a session starts.
func (w *workspace) catchUp(ctx context.Context) error {
	if w.share == nil {
		return nil
	}
	if c, err := w.share.Config(); err != nil || c == nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := w.share.Round(ctx); err != nil {
		return fmt.Errorf("partage : %w", err)
	}
	return nil
}

// sharing returns nil where nothing can be shared: outside Git, or if the space
// is a file that several clones may use.
func sharing(private string, space *local.Space, git bool) *gitshare.Share {
	if !git || os.Getenv("AUCOURANT_SPACE") != "" {
		return nil
	}
	return &gitshare.Share{Dir: private, Store: space}
}
