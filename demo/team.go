package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/owulveryck/au-courant/core"
)

// With DEMO_TEAM=1, three agents write code at the same time, each on a branch
// of its own. Alice changes what Bob and Carol are relying on. Nobody takes
// turns: what the others learn, they learn while they work.
var people = []string{"Alice", "Bob", "Carol"}

type crew struct {
	subjects                      []core.Subject
	style                         string
	tasks                         map[string]string
	next                          string // to Bob and Carol, once they have the code of Alice
	working, sharing, checking    string
	works, broken, held, finished string
}

var crews = map[string]crew{
	"en": {
		subjects: []core.Subject{
			{Name: "catalog", Description: "the products and their fields, prices included: the Product type and the catalog package", Paths: []string{"catalog/"}},
			{Name: "cart", Description: "the shopping cart: quantities, total and discounts", Paths: []string{"cart/"}, Follows: []string{"catalog"}},
			{Name: "export", Description: "export of data to other tools", Paths: []string{"export/"}, Follows: []string{"catalog"}},
		},
		style: "Write in English. Be brief: at most three short sentences of plain text at a time, without Markdown. Run commands one at a time.",
		tasks: map[string]string{
			"Alice": "Prices in float64 give us rounding errors. Switch the catalog to whole cents: the Price field goes away, replaced by PriceCents int64. Add tests, and check with go test ./...",
			"Bob":   "Write a cart package: add a product of the catalog with a quantity, remove one, compute the total, with 10% off from 50 euros. Read the existing code first, then write the package and a few tests, and check with go test ./...",
			"Carol": "Write an export package that writes the whole catalog as CSV, with prices in euros and two decimals. Read the existing code first, then write the package and a few tests, and check with go test ./...",
		},
		next:    "Alice's branch has just been merged into yours. Do what is left to do because of it, and check with go test ./...",
		working: "Three agents at work, at the same time.", sharing: "Alice's branch is merged into Bob's and Carol's: they adapt their code.", checking: "The three branches are merged: go vet, go test...",
		works: "The three branches work together: go vet and go test pass.", broken: "The three branches do not work together:", held: "held back", finished: "Done.",
	},
	"fr": {
		subjects: []core.Subject{
			{Name: "catalogue", Description: "les produits et leurs champs, prix compris : le type Product et le paquet catalog", Paths: []string{"catalog/"}},
			{Name: "panier", Description: "le panier : quantités, total et remises", Paths: []string{"cart/"}, Follows: []string{"catalogue"}},
			{Name: "export", Description: "export des données vers d'autres outils", Paths: []string{"export/"}, Follows: []string{"catalogue"}},
		},
		style: "Écris en français. Sois bref : au plus trois phrases courtes à la fois, en texte simple, sans Markdown. Lance les commandes une par une.",
		tasks: map[string]string{
			"Alice": "Les prix en float64 nous donnent des erreurs d'arrondi. Passe le catalogue en centimes entiers : le champ Price disparaît, remplacé par PriceCents int64. Ajoute des tests, et vérifie avec go test ./...",
			"Bob":   "Écris un paquet cart : ajouter un produit du catalogue avec une quantité, en retirer, calculer le total, avec 10 % de remise à partir de 50 euros. Lis d'abord le code existant, puis écris le paquet et quelques tests, et vérifie avec go test ./...",
			"Carol": "Écris un paquet export qui écrit tout le catalogue en CSV, avec les prix en euros à deux décimales. Lis d'abord le code existant, puis écris le paquet et quelques tests, et vérifie avec go test ./...",
		},
		next:    "La branche d'Alice vient d'être fusionnée dans la tienne. Fais ce qu'il reste à faire à cause d'elle, et vérifie avec go test ./...",
		working: "Trois agents au travail, en même temps.", sharing: "La branche d'Alice est fusionnée chez Bob et Carol : ils adaptent leur code.", checking: "Les trois branches sont fusionnées : go vet, go test...",
		works: "Les trois branches marchent ensemble : go vet et go test passent.", broken: "Les trois branches ne marchent pas ensemble :", held: "retient l'édition", finished: "Terminé.",
	},
}

const shop = `// Package catalog holds the products on sale.
package catalog

// Product is something on sale. Price is in euros.
type Product struct {
	ID    string
	Name  string
	Price float64
}

var products = []Product{
	{"coffee", "Ground coffee", 4.90},
	{"tea", "Green tea", 6.35},
	{"cup", "Cup", 12.00},
}

// All returns every product.
func All() []Product { return append([]Product(nil), products...) }

// Find returns the product with this ID.
func Find(id string) (Product, bool) {
	for _, p := range products {
		if p.ID == id {
			return p, true
		}
	}
	return Product{}, false
}
`

// trees is a small Go repository, and a worktree of it for each person.
type trees struct{ root string }

func (t trees) of(who string) string { return filepath.Join(t.root, strings.ToLower(who)) }
func (t trees) main() string         { return filepath.Join(t.root, "work") }

func (t trees) run(dir, name string, args ...string) error {
	if name == "git" { // whatever the settings of the user
		args = append([]string{"-c", "user.name=demo", "-c", "user.email=demo@example.invalid", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null"}, args...)
	}
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w\n%s", name, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// prepare turns the folder, where the settings already are, into a repository.
func (t trees) prepare() error {
	if err := os.MkdirAll(filepath.Join(t.main(), "catalog"), 0o700); err != nil {
		return err
	}
	for name, text := range map[string]string{"go.mod": "module shop\n\ngo 1.24\n", "catalog/catalog.go": shop} {
		if err := os.WriteFile(filepath.Join(t.main(), name), []byte(text), 0o600); err != nil {
			return err
		}
	}
	if err := t.run(t.main(), "git", "init", "-q", "-b", "main"); err != nil {
		return err
	}
	if err := t.commit(t.main(), "The shop"); err != nil {
		return err
	}
	for _, who := range people {
		if err := t.run(t.main(), "git", "worktree", "add", "-q", "-b", strings.ToLower(who), t.of(who)); err != nil {
			return err
		}
	}
	return nil
}

func (t trees) commit(dir, message string) error {
	if err := t.run(dir, "git", "add", "-A"); err != nil {
		return err
	}
	return t.run(dir, "git", "commit", "-q", "--allow-empty", "-m", message)
}

// share merges the work of Alice into the branches of the others.
func (t trees) share() error {
	for _, who := range people {
		if err := t.commit(t.of(who), "The work of "+who); err != nil {
			return err
		}
		if who != "Alice" {
			if err := t.run(t.of(who), "git", "merge", "-q", "--no-edit", "alice"); err != nil {
				return err
			}
		}
	}
	return nil
}

// join merges all the branches into main.
func (t trees) join() error {
	for _, who := range people {
		if err := t.commit(t.of(who), "What was left for "+who); err != nil {
			return err
		}
		if err := t.run(t.main(), "git", "merge", "-q", "--no-edit", strings.ToLower(who)); err != nil {
			return err
		}
	}
	return nil
}

func (t trees) check() error {
	return errors.Join(t.run(t.main(), "go", "vet", "./..."), t.run(t.main(), "go", "test", "./..."))
}

func flag(name string) string { return filepath.Join(dir, name) }
func raise(name string) error { return os.WriteFile(flag(name), nil, 0o600) }
func await(name string) {
	for {
		if _, err := os.Stat(flag(name)); err == nil {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// work runs the session of one person: a task, then what is left to do.
func work(play scene, c crew, who string) error {
	cmd := exec.Command("claude", "-p", "--input-format", "stream-json", "--output-format", "stream-json", "--verbose", "--include-hook-events",
		"--model", model, "--session-id", os.Getenv("DEMO_ID_"+who), "--max-budget-usd", "2",
		"--setting-sources", "project", "--strict-mcp-config", "--mcp-config", ".mcp.json",
		"--tools", "Read,Write,Edit,Glob,Grep,Bash", "--allowedTools", "mcp__au-courant,Bash(go test:*),Bash(go vet:*)",
		"--permission-mode", "acceptEdits", "--append-system-prompt", c.style)
	cmd.Dir = trees{dir}.of(who)
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	errs, err := os.Create(filepath.Join(dir, who+".err"))
	if err != nil {
		return err
	}
	cmd.Stderr = errs
	fmt.Printf("%s %s %s\n", white, who, reset)
	if err := cmd.Start(); err != nil {
		return err
	}
	if err := raise("ready-" + who); err != nil {
		return err
	}
	for _, other := range people {
		await("ready-" + other)
	}
	events := bufio.NewReader(out)
	say := func(text, done string) error {
		fmt.Printf("\n%s%s%s\n%s\n", bold, who, reset, wrap(text))
		msg := map[string]any{"type": "user", "message": map[string]any{"role": "user", "content": text}}
		if err := json.NewEncoder(in).Encode(msg); err != nil {
			return err
		}
		if err := turn(play, events); err != nil {
			said, _ := os.ReadFile(errs.Name())
			return fmt.Errorf("%w\n%s", err, said)
		}
		return raise(done)
	}
	if err := say(c.tasks[who], "done-"+who); err != nil {
		return err
	}
	if who != "Alice" {
		await("shared")
		if err := say(c.next, "adapted-"+who); err != nil {
			return err
		}
	}
	fmt.Printf("\n%s%s%s\n", dim, c.finished, reset)
	stay()
	return nil
}

// integrate does with Git what a team would, and shows whether it holds.
func integrate(c crew) {
	t := trees{dir}
	notice.Store(c.working)
	for _, who := range people {
		await("done-" + who)
	}
	fail := func(err error) { notice.Store(c.broken + "\n" + err.Error()) }
	if err := t.share(); err != nil {
		fail(err)
		return
	}
	notice.Store(c.sharing)
	raise("shared")
	await("adapted-Bob")
	await("adapted-Carol")
	notice.Store(c.checking)
	if err := errors.Join(t.join(), t.check()); err != nil {
		fail(err)
		return
	}
	notice.Store("✓ " + c.works)
}

// step names a tool that is not ours, and what it is used on.
func step(name string, input map[string]any) string {
	for _, k := range []string{"file_path", "command", "pattern", "path"} {
		v, ok := input[k].(string)
		if !ok {
			continue
		}
		if k == "file_path" {
			v = filepath.Join(filepath.Base(filepath.Dir(v)), filepath.Base(v))
		}
		return name + " " + cut(strings.Join(strings.Fields(v), " "), 60)
	}
	return name
}
