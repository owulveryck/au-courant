// Package file reads subjects from a file, and keeps the state of sessions in a
// directory.
package file

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"

	"github.com/owulveryck/au-courant/core"
)

// Subjects is the path of a file {"subjects": [...]}. A missing file has none.
type Subjects string

func (f Subjects) Subjects(context.Context) ([]core.Subject, error) {
	b, err := os.ReadFile(string(f))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var c struct {
		Subjects []core.Subject `json:"subjects"`
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("%s : %w", f, err)
	}
	for _, s := range c.Subjects {
		for _, p := range s.Paths {
			if _, err := path.Match(p, ""); err != nil {
				return nil, fmt.Errorf("%s : motif %q : %w", f, p, err)
			}
		}
	}
	return c.Subjects, nil
}

// Memory is a directory with one file per session.
type Memory string

func (m Memory) file(session string) string {
	h := sha256.Sum256([]byte(session))
	return filepath.Join(string(m), hex.EncodeToString(h[:12])+".json")
}

func (m Memory) Update(session string, f func(*core.State) error) error {
	return locked(string(m), func() error {
		var s core.State
		before, err := os.ReadFile(m.file(session))
		if err == nil {
			err = json.Unmarshal(before, &s)
		} else if errors.Is(err, os.ErrNotExist) {
			err = nil
		}
		if err != nil {
			return err
		}
		if err := f(&s); err != nil {
			return err
		}
		after, err := json.Marshal(s)
		if err != nil || bytes.Equal(before, after) {
			return err
		}
		return Replace(m.file(session), after)
	})
}

func (m Memory) Forget(session string) error {
	return locked(string(m), func() error {
		if err := os.Remove(m.file(session)); !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	})
}

// Replace writes a private file at once, so that nobody reads half of it.
func Replace(name string, b []byte) error {
	dir := filepath.Dir(name)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*") // 0600
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // fails once renamed
	_, err = tmp.Write(b)
	if err = errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), name)
}
