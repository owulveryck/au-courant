// Package claude is a Classifier that asks a small Claude model, through the
// claude command already installed and signed in.
package claude

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"os/exec"
	"strings"

	"github.com/owulveryck/au-courant/adapter/command"
	"github.com/owulveryck/au-courant/core"
)

//go:embed prompt.txt
var instructions string

// Classifier is the name of the model.
type Classifier string

func (model Classifier) Classify(ctx context.Context, e core.Exchange, among []core.Subject) (core.Verdict, error) {
	prompt := strings.Builder{}
	prompt.WriteString(instructions)
	for _, s := range among {
		prompt.WriteString("- " + s.Name + " : " + s.Description + "\n")
	}
	// The answer cannot name a subject outside the list.
	schema, err := json.Marshal(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"sujets": map[string]any{"type": "array", "items": map[string]any{"enum": core.Names(among)}},
			"impact": map[string]any{"type": "boolean"},
		},
		"required": []string{"sujets", "impact"}, "additionalProperties": false,
	})
	if err != nil {
		return core.Verdict{}, err
	}
	// No tools, settings, hooks or MCP servers: only a judgement.
	cmd := exec.CommandContext(ctx, "claude", "-p", "--model", string(model), "--system-prompt", prompt.String(),
		"--json-schema", string(schema), "--tools", "", "--setting-sources", "", "--strict-mcp-config",
		"--no-session-persistence", "--output-format", "json")
	var answer struct {
		Output *struct {
			Subjects []string `json:"sujets"`
			Impact   bool     `json:"impact"`
		} `json:"structured_output"`
	}
	if err := command.Run(cmd, map[string]string{"personne": e.User, "assistant": e.Assistant}, &answer); err != nil {
		return core.Verdict{}, err
	}
	if answer.Output == nil {
		return core.Verdict{}, errors.New("claude n'a pas rendu de verdict")
	}
	return core.Verdict{Subjects: answer.Output.Subjects, Impact: answer.Output.Impact}, nil
}
