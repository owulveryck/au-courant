package core

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	ToolIntent   = "declare_intent"
	ToolDecision = "declare_decision"
	maxText      = 300
)

// Form is a tool whose only job is to constrain what the model may say.
type Form struct {
	kind, field, About, hint string
}

// Forms are the only way for a model to put words in the space.
var Forms = map[string]Form{
	ToolIntent: {intention, "pourquoi",
		"Déclare aux autres sessions ce que tu vas faire sur un sujet. Obligatoire avant la première édition d'un fichier qui dépend d'un sujet. À refaire si ton but change.",
		"Ce que tu vas faire et pourquoi, en une phrase compréhensible sans connaître ta conversation."},
	ToolDecision: {decision, "decision",
		"Annonce aux autres sessions une décision prise, ou un fait nouveau, qui peut changer leur travail. Pas une hypothèse, ni un détail interne.",
		"La décision ou le fait, en une phrase compréhensible sans connaître ta conversation. Rien de confidentiel ni de personnel qui ne soit pas nécessaire."},
}

// Parse checks the arguments of a form and returns the subject and the text.
func (f Form) Parse(args map[string]any, subjects []Subject) (subject, text string, err error) {
	for k := range args {
		if k != "sujet" && k != f.field {
			return "", "", fmt.Errorf("champ inconnu %q", k)
		}
	}
	subject, _ = args["sujet"].(string)
	if names := Names(subjects); !slices.Contains(names, subject) {
		return "", "", fmt.Errorf("sujet %q inconnu ; sujets possibles : %s", subject, strings.Join(names, ", "))
	}
	text, _ = args[f.field].(string)
	text, err = clean(f.field, text, maxText)
	return subject, text, err
}

// Schema is the JSON Schema of the form. The list of subjects is closed.
func (f Form) Schema(subjects []Subject) map[string]any {
	var about []string
	for _, s := range subjects {
		if s.Description != "" {
			about = append(about, s.Name+" : "+s.Description)
		}
	}
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"sujet": map[string]any{"type": "string", "enum": Names(subjects), "description": strings.Join(about, "\n")},
			f.field: map[string]any{"type": "string", "minLength": 1, "maxLength": maxText, "description": f.hint},
		},
		"required":             []string{"sujet", f.field},
		"additionalProperties": false,
	}
}

func clean(field, text string, limit int) (string, error) {
	text = strings.Join(strings.Fields(text), " ")
	if n := utf8.RuneCountInString(text); n == 0 || n > limit {
		return "", fmt.Errorf("%q doit être un texte de 1 à %d caractères", field, limit)
	}
	return text, nil
}
