package main

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	server       = "linda"
	toolIntent   = "declare_intent"
	toolDecision = "declare_decision"
	maxText      = 300
)

// form is a tool whose only job is to constrain what the model may say.
type form struct {
	kind, field, about, hint string
}

var forms = map[string]form{
	toolIntent: {intention, "pourquoi",
		"Déclare aux autres sessions ce que tu vas faire dans une zone du code. Obligatoire avant la première édition d'une zone. À refaire si ton but change.",
		"Ce que tu vas changer et pourquoi, en une phrase compréhensible sans connaître ta conversation."},
	toolDecision: {decision, "decision",
		"Annonce aux autres sessions un choix qui les concerne : format, interface, nom, convention. Pas pour un détail interne.",
		"Le choix lui-même, en une phrase compréhensible sans connaître ta conversation."},
}

// parse checks the arguments of a form and returns the zone and the free text.
func (f form) parse(args map[string]any, zones []Zone) (zone, text string, err error) {
	for k := range args {
		if k != "zone" && k != f.field {
			return "", "", fmt.Errorf("champ inconnu %q", k)
		}
	}
	zone, _ = args["zone"].(string)
	if !slices.Contains(zoneNames(zones), zone) {
		return "", "", fmt.Errorf("zone %q inconnue ; zones possibles : %s", zone, strings.Join(zoneNames(zones), ", "))
	}
	text, _ = args[f.field].(string)
	text = strings.Join(strings.Fields(text), " ")
	if n := utf8.RuneCountInString(text); n == 0 || n > maxText {
		return "", "", fmt.Errorf("%q doit être un texte de 1 à %d caractères", f.field, maxText)
	}
	return zone, text, nil
}

func (f form) schema(zones []Zone) map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"zone":  map[string]any{"type": "string", "enum": zoneNames(zones)},
			f.field: map[string]any{"type": "string", "minLength": 1, "maxLength": maxText, "description": f.hint},
		},
		"required":             []string{"zone", f.field},
		"additionalProperties": false,
	}
}

func zoneNames(zones []Zone) []string {
	names := make([]string, len(zones))
	for i, z := range zones {
		names[i] = z.Name
	}
	return names
}
