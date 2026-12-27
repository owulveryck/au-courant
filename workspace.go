package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/owulveryck/au-courant/adapter/claude"
	"github.com/owulveryck/au-courant/adapter/command"
	"github.com/owulveryck/au-courant/adapter/file"
	"github.com/owulveryck/au-courant/adapter/gitshare"
	"github.com/owulveryck/au-courant/adapter/local"
	"github.com/owulveryck/au-courant/core"
)

const configName = ".au-courant.json"

// workspace is where sessions work: a Git repository, whose worktrees share one
// space, or any directory with a configuration file.
type workspace struct {
	root, branch string
	git          bool
	core         *core.Core
	opened       core.SpaceSubjects
	share        *gitshare.Share // nil if the space cannot be shared
}

// openWorkspace finds the workspace of dir and plugs the adapters into the
// core. It is the only place that chooses them. Commands come from the
// environment and never from the configuration file: opening a directory made
// by someone else must not run their programs.
func openWorkspace(ctx context.Context, dir string) (*workspace, error) {
	w, private, err := locate(ctx, dir)
	if err != nil {
		return nil, err
	}
	name := os.Getenv("AUCOURANT_SPACE")
	if name == "" {
		name = filepath.Join(private, "space.jsonl")
	}
	space, err := local.Open(name)
	if err != nil {
		return nil, err
	}
	w.share = sharing(private, space, w.git)
	w.opened = core.SpaceSubjects{Space: space}
	sources := core.Sources{file.Subjects(filepath.Join(w.root, configName)), w.opened}
	if cmd := os.Getenv("AUCOURANT_SUBJECTS"); cmd != "" {
		sources = append(sources, command.Source{Command: cmd, Cache: filepath.Join(private, "subjects.json"), TTL: time.Minute})
	}
	w.core = &core.Core{Space: space, Source: sources, Classifier: classifier(), Memory: file.Memory(filepath.Join(private, "sessions"))}
	return w, nil
}

func classifier() core.Classifier {
	switch c := os.Getenv("AUCOURANT_CLASSIFIER"); c {
	case "":
		return nil
	case "claude":
		return claude.Classifier("haiku")
	default:
		return command.Classifier(c)
	}
}

// locate returns the workspace of dir and the directory of au-courant's own files.
func locate(ctx context.Context, dir string) (*workspace, string, error) {
	git := func(args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir = dir
		out, err := cmd.Output()
		return strings.TrimSpace(string(out)), err
	}
	if out, err := git("rev-parse", "--path-format=absolute", "--show-toplevel", "--git-common-dir", "--git-dir"); err == nil {
		if at := strings.Split(out, "\n"); len(at) == 3 {
			branch, ok := branchIn(at[2])
			if !ok {
				branch, _ = git("symbolic-ref", "--short", "HEAD") // none if detached
			}
			return &workspace{root: at[0], branch: branch, git: true}, filepath.Join(at[1], "au-courant"), nil
		}
	}
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, "", err
	}
	for ; ; root = filepath.Dir(root) {
		if _, err := os.Stat(filepath.Join(root, configName)); err == nil {
			return &workspace{root: root}, filepath.Join(root, ".au-courant"), nil
		}
		if root == filepath.Dir(root) {
			return nil, "", fmt.Errorf("%s n'est ni dans un dépôt Git, ni sous un dossier avec %s", dir, configName)
		}
	}
}

// branchIn reads the current branch where Git usually writes it, which is faster
// than asking: this runs at every action. If in doubt, ask.
func branchIn(gitDir string) (string, bool) {
	b, err := os.ReadFile(filepath.Join(gitDir, "HEAD"))
	branch, ok := strings.CutPrefix(strings.TrimSpace(string(b)), "ref: refs/heads/")
	return branch, err == nil && ok && branch != ".invalid" // written so if refs are elsewhere
}

// subjectOf returns the first subject that covers a file, or "".
func (w *workspace) subjectOf(file string, subjects []core.Subject) string {
	rel, err := filepath.Rel(resolve(w.root), resolve(file))
	if err != nil {
		return ""
	}
	rel = filepath.ToSlash(rel)
	for _, z := range subjects {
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

func (w *workspace) rel(file string) string {
	if rel, err := filepath.Rel(resolve(w.root), resolve(file)); err == nil {
		return filepath.ToSlash(rel)
	}
	return file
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
