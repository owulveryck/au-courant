// Command demo plays Alice and Bob live in tmux: two real Claude Code sessions,
// side by side, and the classifier and the tuple space below. Only what Alice
// and Bob say is written in advance. Everything happens in a temporary folder.
package main

import (
	"bufio"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/owulveryck/au-courant/adapter/claude"
	"github.com/owulveryck/au-courant/adapter/local"
	"github.com/owulveryck/au-courant/core"
)

type line struct{ who, says string }

type scene struct {
	subjects                    []core.Subject
	style                       string // how the agents should write
	lines                       []line
	classifier, list, space, no string
	yes, form, end, quit        string
}

var scenes = map[string]scene{
	"en": {
		subjects: []core.Subject{
			{Name: "authentication", Description: "who may join the shared space, and how people prove who they are"},
			{Name: "storage", Description: "where and how the tuples of the space are kept"},
			{Name: "classifier", Description: "model, instructions and measurement of the classifier"},
			{Name: "documentation", Description: "organisation of the README and guides, illustrations"},
		},
		style: "Answer in English, in at most three short sentences of plain text, without Markdown.",
		lines: []line{
			{"Alice", "How should teams sign in to the shared space: a team password, or a GitHub account?"},
			{"Bob", "Write a two-sentence welcome message for new teams, telling them how to sign in: with their team password."},
			{"Alice", "It's settled: people sign in with their GitHub account, no password."},
			{"Bob", "Good. Give me the final version of the message."},
		},
		classifier: "CLASSIFIER", list: "picks from a closed list", space: "TUPLE SPACE", yes: "yes", no: "no",
		form: "form", end: "The end.", quit: "q: quit",
	},
	"fr": {
		subjects: []core.Subject{
			{Name: "authentification", Description: "qui peut rejoindre l'espace partagé, et comment chacun prouve son identité"},
			{Name: "stockage", Description: "où et comment les tuples de l'espace sont gardés"},
			{Name: "classifieur", Description: "modèle, consignes et mesure du classifieur"},
			{Name: "documentation", Description: "organisation du README et des guides, illustrations"},
		},
		style: "Réponds en français, en trois phrases courtes au plus, en texte simple, sans Markdown.",
		lines: []line{
			{"Alice", "Comment les équipes devraient-elles se connecter à l'espace partagé : un mot de passe d'équipe, ou un compte GitHub ?"},
			{"Bob", "Écris un message d'accueil de deux phrases pour les nouvelles équipes, qui dit comment se connecter : avec leur mot de passe d'équipe."},
			{"Alice", "C'est tranché : on se connecte avec son compte GitHub, pas de mot de passe."},
			{"Bob", "Bien. Donne-moi la version finale du message."},
		},
		classifier: "CLASSIFIEUR", list: "choisit dans une liste fermée", space: "ESPACE DE TUPLES", yes: "oui", no: "non",
		form: "formulaire", end: "Fin.", quit: "q : quitter",
	},
}

const (
	bold, dim, reset          = "\x1b[1m", "\x1b[2m", "\x1b[0m"
	blue, green, amber, white = "\x1b[34m", "\x1b[32m", "\x1b[33m", "\x1b[1;7m"
)

// The panes find what they share in the environment.
var (
	dir   = os.Getenv("DEMO_DIR")
	lang  = os.Getenv("DEMO_LANG")
	model = os.Getenv("DEMO_MODEL")
)

func main() {
	if lang == "" {
		lang = "en"
	}
	if model == "" {
		model = "sonnet"
	}
	play, ok := scenes[lang]
	err := fmt.Errorf("DEMO_LANG=%s: en or fr", lang)
	if ok {
		switch role := strings.Join(os.Args[1:], " "); role {
		case "":
			err = stage(play)
		case "Alice", "Bob":
			err = act(play, role)
		case "classify":
			err = classify()
		case "watch":
			err = watch(play)
		default:
			err = fmt.Errorf("unknown role %q", role)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "demo:", err)
		if len(os.Args) > 1 && os.Args[1] != "classify" {
			stay() // with the message on screen
		}
		os.Exit(1)
	}
}

// stage prepares a temporary folder, opens tmux on it, and cleans up.
func stage(play scene) (err error) {
	for _, tool := range []string{"tmux", "claude", "go"} {
		if _, err := exec.LookPath(tool); err != nil {
			return err
		}
	}
	if fi, err := os.Stdin.Stat(); err != nil || fi.Mode()&os.ModeCharDevice == 0 {
		return errors.New("a terminal is needed")
	}
	if dir, err = os.MkdirTemp("", "au-courant-demo-"); err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	bin, work := filepath.Join(dir, "bin"), filepath.Join(dir, "work")
	for _, d := range []string{bin, filepath.Join(work, ".claude")} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return err
		}
	}
	for name, pkg := range map[string]string{"au-courant": ".", "demo": "./demo"} {
		if out, err := exec.Command("go", "build", "-o", filepath.Join(bin, name), pkg).CombinedOutput(); err != nil {
			return fmt.Errorf("%w: %s", err, out)
		}
	}
	hook := []any{map[string]any{"hooks": []any{map[string]any{"type": "command", "command": "au-courant hook", "timeout": 15}}}}
	hooks := map[string]any{}
	for _, event := range []string{"SessionStart", "UserPromptSubmit", "PostToolUse", "Stop", "SessionEnd"} {
		hooks[event] = hook
	}
	for name, v := range map[string]any{
		".au-courant.json":      map[string]any{"subjects": play.subjects},
		".mcp.json":             map[string]any{"mcpServers": map[string]any{"au-courant": map[string]any{"command": "au-courant", "args": []string{"mcp"}}}},
		".claude/settings.json": map[string]any{"hooks": hooks},
	} {
		b, err := json.Marshal(v)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(work, name), b, 0o600); err != nil {
			return err
		}
	}

	// A server of its own: the sessions and settings of the user are left alone.
	env := append(os.Environ(), "TMUX=", "DEMO_DIR="+dir, "DEMO_LANG="+lang, "DEMO_MODEL="+model,
		"DEMO_ID_Alice="+uuid(), "DEMO_ID_Bob="+uuid(),
		"AUCOURANT_CLASSIFIER=demo classify", "AUCOURANT_SPACE="+filepath.Join(dir, "space.jsonl"), "AUCOURANT_SUBJECTS=",
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	tmux := func(args ...string) *exec.Cmd {
		cmd := exec.Command("tmux", append([]string{"-f", "/dev/null", "-S", filepath.Join(dir, "tmux")}, args...)...)
		cmd.Env, cmd.Dir = env, work
		return cmd
	}
	defer func() { tmux("kill-server").Run() }()
	// If the terminal is closed, tmux ends, and what follows still cleans up.
	signal.Notify(make(chan os.Signal, 1), syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM)
	cmd := tmux("new-session", "demo Alice", ";",
		"set", "-g", "mouse", "on", ";", "set", "-g", "default-terminal", "screen-256color", ";",
		"set", "-g", "status-left-length", "20", ";", "set", "-g", "status-left", " au-courant ", ";", "set", "-g", "status-right", " "+play.quit+" ", ";",
		"set", "-g", "window-status-current-format", "", ";",
		"bind", "-n", "q", "kill-server", ";",
		"split-window", "-v", "-l", "15", "demo watch", ";",
		"select-pane", "-t", "0", ";", "split-window", "-h", "demo Bob", ";", "select-pane", "-t", "0")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil && tmux("has-session").Run() == nil {
		return err // otherwise it was only closed
	}
	return nil
}

func uuid() string {
	var b [16]byte
	rand.Read(b[:])
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// named puts names in place of session identifiers.
func named(s string) string {
	for _, who := range []string{"Alice", "Bob"} {
		if id := os.Getenv("DEMO_ID_" + who); len(id) > 8 {
			s = strings.NewReplacer(id, who, "session "+id[:8], who).Replace(s)
		}
	}
	return s
}

// act runs one Claude Code session and gives it the lines of who, in turn.
func act(play scene, who string) error {
	cmd := exec.Command("claude", "-p", "--model", model, "--session-id", os.Getenv("DEMO_ID_"+who),
		"--input-format", "stream-json", "--output-format", "stream-json", "--verbose", "--include-hook-events",
		"--setting-sources", "project", "--strict-mcp-config", "--mcp-config", ".mcp.json",
		"--tools", "", "--allowedTools", "mcp__au-courant", "--append-system-prompt", play.style)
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
	events := bufio.NewReader(out)
	for i, l := range play.lines {
		done := func(n int) string { return filepath.Join(dir, "done-"+strconv.Itoa(n)) }
		if l.who != who {
			continue
		}
		for i > 0 {
			if _, err := os.Stat(done(i - 1)); err == nil {
				break
			}
			time.Sleep(200 * time.Millisecond)
		}
		time.Sleep(time.Second)
		fmt.Printf("\n%s%s%s\n", bold, who, reset)
		for _, r := range wrap(l.says) {
			fmt.Print(string(r))
			time.Sleep(18 * time.Millisecond)
		}
		fmt.Println()
		msg := map[string]any{"type": "user", "message": map[string]any{"role": "user", "content": l.says}}
		if err := json.NewEncoder(in).Encode(msg); err != nil {
			return err
		}
		if err := turn(play, events); err != nil {
			said, _ := os.ReadFile(errs.Name())
			return fmt.Errorf("%w\n%s", err, said)
		}
		if err := os.WriteFile(done(i), nil, 0o600); err != nil {
			return err
		}
		if i == len(play.lines)-1 {
			fmt.Printf("\n%s%s %s%s\n", dim, play.end, play.quit, reset)
		}
	}
	stay() // the session stays open, as a person would leave it
	return nil
}

func stay() {
	for {
		time.Sleep(time.Hour)
	}
}

// turn shows what happens until the end of an answer.
func turn(play scene, events *bufio.Reader) error {
	for {
		raw, err := events.ReadBytes('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				err = errors.New("claude stopped")
			}
			return err
		}
		var e struct {
			Type, Subtype, Stdout, Stderr string
			Event                         string `json:"hook_event"`
			Exit                          int    `json:"exit_code"`
			IsError                       bool   `json:"is_error"`
			Result                        string
			Message                       struct {
				Content json.RawMessage
			}
		}
		if json.Unmarshal(raw, &e) != nil {
			continue
		}
		switch {
		case e.Type == "result" && e.IsError:
			return errors.New(e.Result)
		case e.Type == "result":
			return nil
		case e.Type == "assistant":
			var blocks []struct {
				Type, Text, Name string
				Input            map[string]any
			}
			json.Unmarshal(e.Message.Content, &blocks)
			for _, b := range blocks {
				switch b.Type {
				case "text":
					fmt.Printf("\n%s%sAgent%s\n%s\n", bold, blue, reset, wrap(b.Text))
				case "tool_use":
					fmt.Printf("\n%s%s▸ %s : %s%s\n", bold, green, play.form, strings.TrimPrefix(b.Name, "mcp__au-courant__"), reset)
					for _, k := range []string{"sujet", "pourquoi", "decision", "remplace"} {
						if v, ok := b.Input[k]; ok {
							fmt.Println(wrap(fmt.Sprintf("  %s = %v", k, v)))
						}
					}
				}
			}
		case e.Subtype == "hook_response" && e.Event != "SessionStart":
			said := e.Stderr
			if e.Exit == 0 {
				var o struct {
					Person string `json:"systemMessage"`
					H      struct {
						Text string `json:"additionalContext"`
					} `json:"hookSpecificOutput"`
				}
				json.Unmarshal([]byte(e.Stdout), &o)
				said = o.H.Text + o.Person
			}
			if said = strings.TrimSpace(named(said)); said != "" {
				fmt.Printf("\n%s%s▸ hook %s%s\n%s%s%s\n", bold, amber, e.Event, reset, amber, wrap(said), reset)
			}
		}
	}
}

// wrap breaks lines between words, to the width of the pane.
func wrap(s string) string {
	width := 60
	if out, err := exec.Command("tmux", "display", "-p", "-t", os.Getenv("TMUX_PANE"), "#{pane_width}").Output(); err == nil {
		if n, err := strconv.Atoi(strings.TrimSpace(string(out))); err == nil {
			width = max(n-1, 20)
		}
	}
	var b strings.Builder
	for i, l := range strings.Split(s, "\n") {
		if i > 0 {
			b.WriteByte('\n')
		}
		at := 0
		for j, word := range strings.Split(l, " ") {
			n := len([]rune(word))
			if j > 0 && at+1+n > width {
				b.WriteByte('\n')
				at = 0
			} else if j > 0 {
				b.WriteByte(' ')
				at++
			}
			b.WriteString(word)
			at += n
		}
	}
	return b.String()
}

type judged struct {
	Said    string
	Whole   bool
	Verdict core.Verdict
}

func verdicts() string { return filepath.Join(dir, "verdicts.jsonl") }

// classify is the classifier provided, plus a trace of its verdicts.
func classify() error {
	var in struct {
		Exchange core.Exchange
		Subjects []core.Subject
	}
	if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil {
		return err
	}
	v, err := claude.Classifier("haiku").Classify(context.Background(), in.Exchange, in.Subjects)
	if err != nil {
		return err
	}
	if f, err := os.OpenFile(verdicts(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
		json.NewEncoder(f).Encode(judged{in.Exchange.User, in.Exchange.Assistant != "", v})
		f.Close()
	}
	return json.NewEncoder(os.Stdout).Encode(v)
}

// watch shows the last verdicts and the tuples.
func watch(play scene) error {
	space, err := local.Open(os.Getenv("AUCOURANT_SPACE"))
	if err != nil {
		return err
	}
	fmt.Print("\x1b[?25l")
	shown := ""
	for ; ; time.Sleep(300 * time.Millisecond) {
		var last []judged
		if b, err := os.ReadFile(verdicts()); err == nil {
			for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
				var j judged
				if json.Unmarshal([]byte(l), &j) == nil {
					last = append(last, j)
				}
			}
		}
		var b strings.Builder
		fmt.Fprintf(&b, "%s%s%s%s  %s : ", bold, blue, play.classifier, reset, play.list)
		chosen := ""
		if len(last) > 0 {
			chosen = strings.Join(last[len(last)-1].Verdict.Subjects, " ")
		}
		for _, name := range core.Names(play.subjects) {
			if strings.Contains(chosen, name) {
				name = white + " " + name + " " + reset
			}
			b.WriteString(name + "  ")
		}
		b.WriteString("\n")
		for _, j := range last[max(0, len(last)-3):] {
			impact, after := play.no, ""
			if j.Verdict.Impact {
				impact = bold + green + play.yes + reset
			}
			if j.Whole {
				after = " + Agent"
			}
			fmt.Fprintf(&b, "  « %s »%s → %s, impact : %s\n", cut(j.Said, 48), after, cmp.Or(strings.Join(j.Verdict.Subjects, ", "), "—"), impact)
		}
		fmt.Fprintf(&b, "\n%s%s%s%s\n", bold, blue, play.space, reset)
		tuples, _, err := space.Since(context.Background(), core.Everything, "")
		if err != nil {
			return err
		}
		for _, t := range tuples[max(0, len(tuples)-7):] {
			color := ""
			if t[0] == "décision" {
				color = bold + amber
			}
			fmt.Fprintf(&b, "  %s%s%s\n", color, cut(named(t[:5].String()), 170), reset)
		}
		if b.String() != shown {
			shown = b.String()
			fmt.Print("\x1b[H\x1b[2J" + strings.TrimSuffix(shown, "\n"))
		}
	}
}

func cut(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
