// Package command plugs in an external source of subjects or classifier: any
// program that speaks JSON on its standard input and output.
package command

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/owulveryck/au-courant/adapter/file"
	"github.com/owulveryck/au-courant/core"
)

// NestedEnv is set for the programs started here. A hook that sees it does
// nothing, so that a classifier which is itself an agent does not call au-courant.
const NestedEnv = "AUCOURANT_NESTED"

// Run starts a program and decodes the JSON it prints.
func Run(cmd *exec.Cmd, input, output any) error {
	b, err := json.Marshal(input)
	if err != nil {
		return err
	}
	var out, errs bytes.Buffer
	cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader(b), &out, &errs
	cmd.Env = append(os.Environ(), NestedEnv+"=1")
	cmd.WaitDelay = time.Second // do not wait for grandchildren
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s : %w %.300s", cmd.Args[0], err, strings.TrimSpace(errs.String()+" "+out.String()))
	}
	if err := json.Unmarshal(out.Bytes(), output); err != nil {
		return fmt.Errorf("%s : réponse illisible : %w", cmd.Args[0], err)
	}
	return nil
}

// Classifier is a shell command. It reads {"exchange": {"user", "assistant"},
// "subjects": [{"name", "description"}]} and prints {"subjects": [names],
// "impact": bool}.
type Classifier string

func (c Classifier) Classify(ctx context.Context, e core.Exchange, among []core.Subject) (v core.Verdict, err error) {
	err = Run(exec.CommandContext(ctx, "sh", "-c", string(c)), map[string]any{"exchange": e, "subjects": among}, &v)
	return v, err
}

// Source is a shell command that prints [{"name", "description", "paths"}].
// Hooks run at every action, so its answer is kept in Cache for TTL.
type Source struct {
	Command, Cache string
	TTL            time.Duration
}

type cached struct {
	Command  string         `json:"command"`
	At       time.Time      `json:"at"`
	Subjects []core.Subject `json:"subjects"`
}

func (s Source) Subjects(ctx context.Context) ([]core.Subject, error) {
	var old cached
	if b, err := os.ReadFile(s.Cache); err == nil {
		json.Unmarshal(b, &old) // unreadable: ask again
	}
	if old.Command == s.Command && time.Since(old.At) < s.TTL {
		return old.Subjects, nil
	}
	now := cached{Command: s.Command, At: time.Now()}
	if err := Run(exec.CommandContext(ctx, "sh", "-c", s.Command), nil, &now.Subjects); err != nil {
		return nil, fmt.Errorf("source de sujets : %w", err)
	}
	b, err := json.Marshal(now)
	if err != nil {
		return nil, err
	}
	return now.Subjects, file.Replace(s.Cache, b)
}
