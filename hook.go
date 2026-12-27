package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/owulveryck/au-courant/adapter/command"
	"github.com/owulveryck/au-courant/core"
)

type hookInput struct {
	Event     string         `json:"hook_event_name"`
	SessionID string         `json:"session_id"`
	Cwd       string         `json:"cwd"`
	Prompt    string         `json:"prompt"`
	ToolName  string         `json:"tool_name"`
	ToolInput map[string]any `json:"tool_input"`
	Answer    string         `json:"last_assistant_message"`
	Again     bool           `json:"stop_hook_active"`

	Transcript string `json:"transcript_path"`
}

// A classifier that takes longer is given up, and the work goes on.
const patience = 12 * time.Second

// runHook handles one event of Claude Code, or of Copilot. Exit code 2 holds the
// model back and tells it why; 1 reports a failure of au-courant itself, which
// never stops the work.
func runHook(ctx context.Context, stdin io.Reader, stdout, stderr io.Writer) int {
	if os.Getenv(command.NestedEnv) != "" {
		return 0
	}
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	var in hookInput
	err := json.NewDecoder(stdin).Decode(&in)
	if err == nil && in.SessionID == "" {
		err = errors.New("session_id absent")
	}
	copilot := fromCopilot()
	if copilot && !in.adapt() {
		return 0
	}
	var say string
	var delivered func() error
	out := &checked{Writer: stdout}
	stdout = out
	defer func() {
		// Too late to complain: at worst, it will be said again.
		if delivered != nil && out.err == nil {
			delivered()
		}
	}()
	if err == nil {
		say, delivered, err = handle(ctx, in)
		if err != nil && in.declares() != "" { // the model must know, whatever failed
			if say != "" {
				say += "\n"
			}
			say += core.NotDeclared(err)
		}
	}
	var no core.Refusal
	if copilot {
		if errors.As(err, &no) {
			return replyCopilot(in.Event, no.Error(), true, nil, stdout, stderr)
		}
		return replyCopilot(in.Event, say, false, err, stdout, stderr)
	}
	switch {
	case errors.As(err, &no):
		fmt.Fprintln(stderr, no)
		return 2
	case err != nil && say == "":
		fmt.Fprintln(stderr, "au-courant :", err)
		return 1
	case say != "":
		msg := map[string]any{}
		if in.Event == "Stop" { // the model is done: this is for the person
			msg["systemMessage"] = "au-courant : " + say
		} else {
			msg["hookSpecificOutput"] = map[string]any{"hookEventName": in.Event, "additionalContext": say}
		}
		if err != nil {
			msg["systemMessage"] = "au-courant : " + err.Error()
		}
		json.NewEncoder(stdout).Encode(msg)
	}
	return 0
}

// checked remembers that something could not be written.
type checked struct {
	io.Writer
	err error
}

func (c *checked) Write(b []byte) (int, error) {
	n, err := c.Writer.Write(b)
	c.err = errors.Join(c.err, err)
	return n, err
}

// declares returns the form that the model has just filled in, or "".
func (in hookInput) declares() string {
	tool, ok := strings.CutPrefix(in.ToolName, "mcp__"+server+"__")
	if _, known := core.Forms[tool]; !ok || !known || in.Event != "PostToolUse" {
		return ""
	}
	return tool
}

// consulted returns the subject of the file that was read, or "". Unlike an
// edit, it only counts in the workspace of the session.
func (w *workspace) consulted(ctx context.Context, in hookInput) (string, error) {
	file, _ := in.ToolInput["file_path"].(string)
	if file == "" {
		return "", nil
	}
	if !filepath.IsAbs(file) {
		file = filepath.Join(in.Cwd, file)
	}
	subjects, err := w.core.Source.Subjects(ctx)
	if err != nil {
		return "", err
	}
	return w.subjectOf(file, subjects), nil
}

// handle finds the workspace of an event, and returns what to say, and what to
// call once it is said.
func handle(ctx context.Context, in hookInput) (say string, delivered func() error, err error) {
	// An edit belongs to the workspace of its file, wherever the session is.
	dir, file := in.Cwd, ""
	switch in.ToolName {
	case "Edit", "Write":
		file, _ = in.ToolInput["file_path"].(string)
	case "NotebookEdit":
		file, _ = in.ToolInput["notebook_path"].(string)
	}
	if file != "" {
		if !filepath.IsAbs(file) {
			file = filepath.Join(in.Cwd, file)
		}
		dir = existingDir(file)
	}
	w, err := openWorkspace(ctx, dir)
	if err != nil {
		if file != "" {
			return "", nil, nil // a file outside any workspace
		}
		return "", nil, err
	}
	s := core.Session{ID: in.SessionID, Branch: w.branch}
	var behind error
	if in.Event == "SessionStart" {
		behind = w.catchUp(ctx)
	}
	say, err = w.happens(ctx, s, in, file)
	if w.share != nil {
		behind = errors.Join(behind, w.share.Wake(in.declares() != ""))
	}
	if err == nil {
		err = behind // worth telling the person, never worth hiding a refusal
	}
	var no core.Refusal
	if say != "" || errors.As(err, &no) { // a failure alone tells no news
		delivered = func() error { return w.core.Delivered(s) }
	}
	return say, delivered, err
}

// happens translates events of Claude Code into events of the core.
func (w *workspace) happens(ctx context.Context, s core.Session, in hookInput, file string) (string, error) {
	subject := ""
	if file != "" {
		subjects, err := w.core.Source.Subjects(ctx)
		if err != nil {
			return "", err
		}
		subject = w.subjectOf(file, subjects)
	}

	if in.Event != "SessionEnd" {
		if err := w.core.Alive(ctx, s); err != nil {
			return "", err
		}
	}
	switch in.Event {
	case "SessionStart":
		return w.core.Start(ctx, s)
	case "UserPromptSubmit":
		return w.core.Prompt(ctx, s, in.Prompt)
	case "PreToolUse":
		return w.core.BeforeEdit(ctx, s, subject)
	case "PostToolUse":
		if subject != "" {
			return w.core.Edited(ctx, s, subject, w.rel(file))
		}
		if tool := in.declares(); tool != "" {
			return w.core.Declare(ctx, s, tool, in.ToolInput)
		}
		if in.ToolName == "Read" {
			subject, err := w.consulted(ctx, in)
			if err != nil {
				return "", err
			}
			if subject != "" {
				return w.core.Consulted(ctx, s, subject)
			}
		}
		return w.core.News(ctx, s)
	case "Stop":
		if in.Again {
			return "", nil
		}
		return w.core.Finish(ctx, s, in.Answer)
	case "SessionEnd":
		return "", w.core.Leave(ctx, s)
	}
	return "", fmt.Errorf("événement inconnu %q", in.Event)
}
