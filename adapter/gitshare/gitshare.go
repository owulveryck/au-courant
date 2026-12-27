//go:build unix

// Package gitshare links the local spaces of several machines through the Git
// repository that they already share, on GitHub or elsewhere.
//
// Each machine has one ref, outside branches and tags, that it alone writes: it
// holds what was published there and still stands. So there is never anything to
// merge. The commit has no parent, no real author and no date: the same content
// always has the same hash, which tells whether there is something to send.
package gitshare

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/owulveryck/au-courant/adapter/file"
	ts "github.com/owulveryck/au-courant/tuplespace"
)

const (
	refs     = "refs/au-courant/v1/"
	name     = "space.jsonl"
	maxSize  = 8 << 20 // of what one machine shares
	maxField = 4096
)

// Store is a space that knows where its tuples come from.
type Store interface {
	// Own returns what was published here and still stands, oldest first.
	Own() ([]ts.Tuple, error)
	// Origins returns the other machines that tuples come from.
	Origins() ([]string, error)
	// Mirror makes the space hold exactly these tuples of another machine.
	Mirror(origin string, tuples []ts.Tuple) error
}

// Share is the sharing of one clone. Its files are in Dir, a directory right
// under the Git directory.
type Share struct {
	Dir   string
	Store Store
}

// Config exists only while the sharing is on.
type Config struct {
	Remote  string `json:"remote"`
	Machine string `json:"machine"` // drawn at random: it says nothing of the machine
}

// Status is how the last round went.
type Status struct {
	OK     time.Time `json:"ok"` // last success
	Failed string    `json:"failed,omitempty"`
}

func (s Share) path(name string) string { return filepath.Join(s.Dir, name) }

// Config returns nil if the sharing is off.
func (s Share) Config() (*Config, error) {
	b, err := os.ReadFile(s.path("share.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("%s : %w", s.path("share.json"), err)
	}
	if !machine.MatchString(c.Machine) || c.Remote == "" {
		return nil, fmt.Errorf("%s : contenu inattendu", s.path("share.json"))
	}
	return &c, nil
}

var (
	machine = regexp.MustCompile(`^[0-9a-f]{16}$`)
	hash    = regexp.MustCompile(`^[0-9a-f]{40,64}$`)
)

func (s Share) Status() (st Status) {
	if b, err := os.ReadFile(s.path("share-status.json")); err == nil {
		json.Unmarshal(b, &st)
	}
	return st
}

// Remote returns the name and address of the repository to go through: the one
// asked for, else origin, else the only one.
func (s Share) Remote(ctx context.Context, asked string) (name, url string, err error) {
	out, err := s.git(ctx, nil, "remote")
	if err != nil {
		return "", "", err
	}
	all := strings.Fields(string(out))
	switch {
	case asked != "" && !slices.Contains(all, asked):
		return "", "", fmt.Errorf("aucun dépôt distant %q", asked)
	case asked != "":
		name = asked
	case slices.Contains(all, "origin"):
		name = "origin"
	case len(all) == 1:
		name = all[0]
	case len(all) == 0:
		return "", "", errors.New("ce dépôt n'a pas de dépôt distant")
	default:
		return "", "", fmt.Errorf("choisis un dépôt distant : %s", strings.Join(all, ", "))
	}
	out, err = s.git(ctx, nil, "remote", "get-url", "--push", name)
	return name, strings.TrimSpace(string(out)), err
}

// On starts sharing. If the first round fails, nothing is on.
func (s Share) On(ctx context.Context, remote string) error {
	release, err := s.lock(ctx, "share-round.lock")
	if err != nil {
		return err
	}
	defer release()
	if c, err := s.Config(); err != nil {
		return err
	} else if c != nil {
		return fmt.Errorf("le partage est déjà actif, par %s", c.Remote)
	}
	id := make([]byte, 8)
	rand.Read(id)
	c := Config{remote, hex.EncodeToString(id)}
	if err := s.round(ctx, c); err != nil {
		return err
	}
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return file.Replace(s.path("share.json"), b)
}

// Off takes back what this machine shares, and forgets what came from others.
// If the repository cannot be reached, the sharing stays on: what was sent
// would otherwise stay there for good.
func (s Share) Off(ctx context.Context) error {
	release, err := s.lock(ctx, "share-round.lock")
	if err != nil {
		return err
	}
	defer release()
	c, err := s.Config()
	if err != nil {
		return err
	}
	if c == nil {
		return errors.New("le partage n'est pas actif")
	}
	there, err := s.list(ctx, c.Remote)
	if err != nil {
		return err
	}
	if there[c.Machine] != "" {
		if _, err := s.git(ctx, nil, "push", "-q", c.Remote, ":"+refs+c.Machine); err != nil {
			return err
		}
	}
	origins, err := s.Store.Origins()
	if err != nil {
		return err
	}
	for _, o := range origins {
		if err := s.Store.Mirror(o, nil); err != nil {
			return err
		}
	}
	os.Remove(s.path("share-status.json"))
	return os.Remove(s.path("share.json"))
}

// Round sends and receives once, if the sharing is on.
func (s Share) Round(ctx context.Context) error {
	release, err := s.lock(ctx, "share-round.lock")
	if err != nil {
		return err
	}
	defer release()
	c, err := s.Config()
	if err != nil || c == nil {
		return err
	}
	st := s.Status()
	if err = s.round(ctx, *c); err != nil {
		st.Failed = err.Error()
	} else {
		st = Status{OK: time.Now()}
	}
	if b, e := json.Marshal(st); e == nil {
		file.Replace(s.path("share-status.json"), b)
	}
	return err
}

func (s Share) round(ctx context.Context, c Config) error {
	there, err := s.list(ctx, c.Remote)
	if err != nil {
		return err
	}
	// What was received is worth having even if nothing can be sent.
	return errors.Join(s.receive(ctx, c, there), s.send(ctx, c, there[c.Machine]))
}

// list returns the commit of each machine.
func (s Share) list(ctx context.Context, remote string) (map[string]string, error) {
	out, err := s.git(ctx, nil, "ls-remote", "-q", remote, refs+"*")
	if err != nil {
		return nil, err
	}
	there := map[string]string{}
	for line := range strings.Lines(string(out)) {
		commit, ref, _ := strings.Cut(strings.TrimSpace(line), "\t")
		if id, ok := strings.CutPrefix(ref, refs); ok && machine.MatchString(id) && hash.MatchString(commit) {
			there[id] = commit
		}
	}
	return there, nil
}

func (s Share) send(ctx context.Context, c Config, there string) error {
	own, err := s.Store.Own()
	if err != nil || len(own) == 0 && there == "" {
		return err
	}
	var b bytes.Buffer
	for _, t := range own {
		line, err := json.Marshal(t)
		if err != nil {
			return err
		}
		b.Write(append(line, '\n'))
	}
	if b.Len() > maxSize {
		return fmt.Errorf("l'espace est trop grand pour être partagé : %d octets", b.Len())
	}
	blob, err := s.git(ctx, b.Bytes(), "hash-object", "-w", "--stdin")
	if err != nil {
		return err
	}
	tree, err := s.git(ctx, fmt.Appendf(nil, "100644 blob %s\t%s\n", bytes.TrimSpace(blob), name), "mktree")
	if err != nil {
		return err
	}
	out, err := s.git(ctx, nil, "commit-tree", "-m", "au-courant", string(bytes.TrimSpace(tree)))
	if err != nil {
		return err
	}
	commit := string(bytes.TrimSpace(out))
	if commit == there {
		return nil
	}
	_, err = s.git(ctx, nil, "push", "-q", c.Remote, "+"+commit+":"+refs+c.Machine)
	return err
}

func (s Share) receive(ctx context.Context, c Config, there map[string]string) error {
	has := func(commit string) bool {
		_, err := s.git(ctx, nil, "cat-file", "-e", commit+"^{commit}")
		return err == nil
	}
	fetch := []string{"fetch", "-q", "--no-tags", "--no-write-fetch-head", "--no-recurse-submodules", c.Remote}
	missing := 0
	for id, commit := range there {
		if id != c.Machine && !has(commit) {
			fetch, missing = append(fetch, refs+id), missing+1
		}
	}
	if missing > 0 {
		if _, err := s.git(ctx, nil, fetch...); err != nil {
			return err
		}
	}
	var failed []error
	for id, commit := range there {
		if id == c.Machine || !has(commit) {
			continue // replaced since it was listed: the next round will tell
		}
		tuples, err := s.read(ctx, commit)
		if err == nil {
			err = s.Store.Mirror(id, tuples)
		}
		if err != nil { // one machine never hides the others
			failed = append(failed, fmt.Errorf("machine %s : %w", id, err))
		}
	}
	origins, err := s.Store.Origins()
	if err != nil {
		return err
	}
	for _, o := range origins {
		if there[o] == "" {
			failed = append(failed, s.Store.Mirror(o, nil))
		}
	}
	return errors.Join(failed...)
}

// read returns what a machine shares. Whoever can write to the repository may
// have written it: what does not look like a tuple of au-courant is left out.
func (s Share) read(ctx context.Context, commit string) ([]ts.Tuple, error) {
	out, err := s.git(ctx, nil, "cat-file", "-s", commit+":"+name)
	if err != nil {
		return nil, err
	}
	if size, err := strconv.Atoi(string(bytes.TrimSpace(out))); err != nil || size > maxSize {
		return nil, errors.New("contenu trop grand, ignoré")
	}
	if out, err = s.git(ctx, nil, "cat-file", "blob", commit+":"+name); err != nil {
		return nil, err
	}
	return decode(out), nil
}

func decode(b []byte) []ts.Tuple {
	var tuples []ts.Tuple
	for line := range bytes.Lines(b) {
		var t ts.Tuple
		if json.Unmarshal(line, &t) == nil && sound(t) {
			tuples = append(tuples, t)
		}
	}
	return tuples
}

// sound accepts short lists of texts on one line: agents will read them.
func sound(t ts.Tuple) bool {
	for _, v := range t {
		text, ok := v.(string)
		if !ok || len(text) > maxField || !utf8.ValidString(text) || strings.ContainsFunc(text, func(r rune) bool {
			return unicode.IsControl(r) || r == '\u2028' || r == '\u2029'
		}) {
			return false
		}
	}
	return len(t) > 0 && len(t) <= 10
}

// git never asks anything, and tells nothing about the person. The hooks of the
// repository apply: one that checks what leaves must see this too.
func (s Share) git(ctx context.Context, stdin []byte, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"--git-dir", filepath.Dir(s.Dir),
		"-c", "push.gpgSign=false", "-c", "gc.auto=0", "-c", "maintenance.auto=false"}, args...)...)
	cmd.Dir = filepath.Dir(filepath.Dir(s.Dir)) // where the address of a remote may start from
	cmd.Env = append(os.Environ(), "LC_ALL=C", "GIT_TERMINAL_PROMPT=0", "SSH_ASKPASS_REQUIRE=never",
		"GIT_AUTHOR_NAME=au-courant", "GIT_AUTHOR_EMAIL=au-courant@localhost", "GIT_AUTHOR_DATE=@0 +0000",
		"GIT_COMMITTER_NAME=au-courant", "GIT_COMMITTER_EMAIL=au-courant@localhost", "GIT_COMMITTER_DATE=@0 +0000")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // no terminal, so no question from ssh
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	cmd.Stdin = bytes.NewReader(stdin)
	var errs bytes.Buffer
	cmd.Stderr = &errs
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("git %s : %w", args[0], ctx.Err())
	}
	if err != nil {
		return nil, fmt.Errorf("git %s : %w : %s", args[0], err, strings.Join(strings.Fields(errs.String()), " "))
	}
	return out, nil
}

// lock waits for a file to be free, until ctx is done.
func (s Share) lock(ctx context.Context, name string) (release func(), err error) {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(s.path(name), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return func() { f.Close() }, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EINTR) {
			f.Close()
			return nil, err
		}
		select {
		case <-ctx.Done():
			f.Close()
			return nil, ctx.Err()
		case <-time.After(20 * time.Millisecond):
		}
	}
}
