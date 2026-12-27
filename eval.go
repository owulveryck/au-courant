package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/owulveryck/au-courant/adapter/file"
	"github.com/owulveryck/au-courant/core"
)

// evaluate measures a classifier on dir/exchanges.jsonl, with the subjects of
// dir/subjects.json. Each exchange is judged twice, as the hooks do: on the
// person's words alone, for subscriptions, then whole, for announcements.
func evaluate(ctx context.Context, by core.Classifier, dir string, out io.Writer) error {
	if by == nil {
		return errors.New("AUCOURANT_CLASSIFIER n'est pas défini")
	}
	subjects, err := file.Subjects(filepath.Join(dir, "subjects.json")).Subjects(ctx)
	if err != nil {
		return err
	}
	f, err := os.Open(filepath.Join(dir, "exchanges.jsonl"))
	if err != nil {
		return err
	}
	defer f.Close()
	type example struct {
		core.Exchange
		core.Verdict
	}
	var examples []example
	for lines := bufio.NewScanner(f); lines.Scan(); {
		var e example
		if err := json.Unmarshal(lines.Bytes(), &e); err != nil {
			return err
		}
		examples = append(examples, e)
	}
	if len(examples) == 0 {
		return fmt.Errorf("%s : aucun échange", f.Name())
	}

	type result struct {
		alone, whole core.Verdict
		took         []time.Duration
		err          error
	}
	results := make([]result, len(examples))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 6)
	for i, e := range examples {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			r := &results[i]
			judge := func(x core.Exchange) core.Verdict {
				ctx, cancel := context.WithTimeout(ctx, patience)
				defer cancel()
				start := time.Now()
				v, err := core.Classify(ctx, by, x, subjects)
				r.took, r.err = append(r.took, time.Since(start)), errors.Join(r.err, err)
				return v
			}
			r.alone = judge(core.Exchange{User: e.User})
			r.whole = judge(e.Exchange)
		})
	}
	wg.Wait()

	var expected, found, extra, foundWhole, extraWhole, impacts, alerts, right, failed int
	var took []time.Duration
	for i, e := range examples {
		r := results[i]
		took = append(took, r.took...)
		if r.err != nil {
			failed++
			fmt.Fprintf(out, "échec : %v\n", r.err)
			continue
		}
		unexpected := func(s string) bool { return !slices.Contains(e.Subjects, s) }
		wrong := slices.ContainsFunc(r.alone.Subjects, unexpected)
		missed := false
		for _, s := range e.Subjects {
			expected++
			if slices.Contains(r.alone.Subjects, s) {
				found++
			} else {
				missed = true
			}
			if slices.Contains(r.whole.Subjects, s) {
				foundWhole++
			}
		}
		count := func(n *int, yes bool) {
			if yes {
				*n++
			}
		}
		count(&extra, wrong)
		count(&extraWhole, slices.ContainsFunc(r.whole.Subjects, unexpected))
		count(&impacts, e.Impact)
		count(&alerts, r.whole.Impact)
		count(&right, e.Impact && r.whole.Impact)
		if wrong || missed || e.Impact != r.whole.Impact {
			fmt.Fprintf(out, "écart : %.70q attendu %v %v, obtenu %v %v\n", e.User, e.Subjects, e.Impact, r.alone.Subjects, r.whole.Impact)
		}
	}
	slices.Sort(took)
	fmt.Fprintf(out, `Échanges : %d, dont %d en échec
Abonnement, sur le message seul :
  sujets retrouvés         %d/%d
  échanges avec un sujet en trop %d
Abonnement, sur l'échange entier :
  sujets retrouvés         %d/%d
  échanges avec un sujet en trop %d
Annonce, sur l'échange entier :
  alertes justifiées       %d/%d
  annonces détectées       %d/%d
Durée médiane d'un appel : %v
`, len(examples), failed, found, expected, extra, foundWhole, expected, extraWhole, right, alerts, right, impacts, took[len(took)/2].Round(time.Millisecond))
	return nil
}
