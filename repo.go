package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"github.com/owulveryck/llm-linda/local"
	ts "github.com/owulveryck/llm-linda/tuplespace"
)

const configName = ".linda.json"

// Zone names a part of the code. A path ending in "/" covers a whole directory;
// any other path is a path.Match pattern.
type Zone struct {
	Name  string   `json:"name"`
	Paths []string `json:"paths"`
}

type repo struct {
	root, branch, dir string // dir holds linda's files, shared by all worktrees
	zones             []Zone
	space             ts.Space
}

func openRepo(ctx context.Context, dir string) (*repo, error) {
	git := func(args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir = dir
		out, err := cmd.Output()
		return strings.TrimSpace(string(out)), err
	}
	out, err := git("rev-parse", "--path-format=absolute", "--show-toplevel", "--git-common-dir")
	if err != nil {
		return nil, fmt.Errorf("%s n'est pas dans un dépôt Git : %w", dir, err)
	}
	root, common, _ := strings.Cut(out, "\n")
	r := &repo{root: root, dir: filepath.Join(common, "linda")}
	if r.branch, err = git("symbolic-ref", "--short", "HEAD"); err != nil {
		r.branch = "aucune"
	}
	if r.zones, err = loadZones(root); err != nil {
		return nil, err
	}
	// The only place that knows the backend.
	file := os.Getenv("LINDA_SPACE")
	if file == "" {
		file = filepath.Join(r.dir, "space.jsonl")
	}
	r.space, err = local.Open(file)
	return r, err
}

func loadZones(root string) ([]Zone, error) {
	b, err := os.ReadFile(filepath.Join(root, configName))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var c struct {
		Zones []Zone `json:"zones"`
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("%s : %w", configName, err)
	}
	seen := map[string]bool{}
	for _, z := range c.Zones {
		if z.Name == "" || seen[z.Name] {
			return nil, fmt.Errorf("%s : nom de zone vide ou en double %q", configName, z.Name)
		}
		seen[z.Name] = true
		for _, p := range z.Paths {
			if _, err := path.Match(p, ""); err != nil {
				return nil, fmt.Errorf("%s : motif %q : %w", configName, p, err)
			}
		}
	}
	return c.Zones, nil
}

// zoneOf returns the first zone that covers a file, or "".
func (r *repo) zoneOf(file string) string {
	rel, err := filepath.Rel(resolve(r.root), resolve(file))
	if err != nil {
		return ""
	}
	rel = filepath.ToSlash(rel)
	for _, z := range r.zones {
		for _, p := range z.Paths {
			if strings.HasSuffix(p, "/") {
				if strings.HasPrefix(rel, p) {
					return z.Name
				}
			} else if ok, _ := path.Match(p, rel); ok {
				return z.Name
			}
		}
	}
	return ""
}

func (r *repo) rel(file string) string {
	if rel, err := filepath.Rel(resolve(r.root), resolve(file)); err == nil {
		return filepath.ToSlash(rel)
	}
	return file
}

// The cursor of a session is what it has already been told.
func (r *repo) cursorFile(session string) string {
	h := sha256.Sum256([]byte(session))
	return filepath.Join(r.dir, "sessions", hex.EncodeToString(h[:12]))
}

func (r *repo) cursor(session string) ts.Cursor {
	b, _ := os.ReadFile(r.cursorFile(session)) // none: from the beginning
	return ts.Cursor(b)
}

func (r *repo) setCursor(session string, c ts.Cursor) error {
	f := r.cursorFile(session)
	if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
		return err
	}
	return os.WriteFile(f, []byte(c), 0o600)
}

// resolve follows symbolic links, even when the end of the path does not exist.
func resolve(p string) string {
	p = filepath.Clean(p)
	if real, err := filepath.EvalSymlinks(p); err == nil {
		return real
	}
	dir := filepath.Dir(p)
	if dir == p {
		return p
	}
	return filepath.Join(resolve(dir), filepath.Base(p))
}

// existingDir returns the closest directory above file that exists.
func existingDir(file string) string {
	for dir := filepath.Dir(file); ; dir = filepath.Dir(dir) {
		if fi, err := os.Stat(dir); (err == nil && fi.IsDir()) || dir == filepath.Dir(dir) {
			return dir
		}
	}
}
