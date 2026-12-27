// Command demo plays Alice and Bob live in tmux: two real Claude Code sessions,
// side by side, and the classifier and the tuple space below. Only what Alice
// and Bob say is written in advance. Everything happens in a temporary folder.
//
// The sessions are those anyone would open, and their lines are typed for them.
// With DEMO_BOB=copilot, Bob uses GitHub Copilot CLI: same folder, same hooks.
// With DEMO_FULL=1, the scene explains au-courant: Alice and Bob prepare this
// very demo and say what to look at. Decisions go both ways, and the agents put
// in bold what they owe to the other session.
// With DEMO_TEAM=1, Alice, Bob and Carol write code at the same time: see team.go.
// With DEMO_AUTO=1, they have no interface and need nobody: this program shows
// what they say, and what the hooks tell them.
package main

import (
	"bufio"
	"bytes"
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
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/owulveryck/au-courant/adapter/claude"
	"github.com/owulveryck/au-courant/adapter/local"
	"github.com/owulveryck/au-courant/core"
	"github.com/owulveryck/au-courant/tuplespace"
)

type line struct{ who, says string }

type scene struct {
	subjects                    []core.Subject
	style                       string // how the agents should write
	lines                       []line
	fullSubjects                []core.Subject // the same three, with DEMO_FULL=1
	fullStyle                   string
	fullLines                   []line
	replaced                    string
	classifier, list, space, no string
	yes, form, end, quit        string
	hook, wait, trust, asks     string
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
		fullSubjects: []core.Subject{
			{Name: "demo", Description: "form, length and running order of the au-courant demo"},
			{Name: "message", Description: "audience of the demo, and the words used to present au-courant"},
			{Name: "storage", Description: "where and how the tuples of the space are kept"},
		},
		fullStyle: "au-courant passes published decisions on to the other working sessions by itself, so never ask anyone to tell someone else. Answer in English, in at most three short sentences of plain text. No Markdown, with one exception: put in bold, between double asterisks, the words you write because of what another session decided. What your own session decides or publishes is never in bold.",
		fullLines: []line{
			{"Alice", "I'm Alice, an agentic engineer. I work on how our team coordinates: we each have our own agent, and none of them knows what the others have decided. Explain in two sentences why that is a problem."},
			{"Bob", "I'm Bob, the product manager. I want teamwork to be transparent, without having to tell everyone everything. Write a two-sentence invitation to the au-courant demo. I picture a 10-minute slide show, but nothing is decided."},
			{"Alice", "Below, the classifier reads our messages, and the tuple space keeps what matters to the others. This is only a question, so nothing should be published: for the demo, slides or live?"},
			{"Alice", "It's decided: the demo will be live, with two real agents, in 3 minutes, without slides. This time my agent fills in a form, and the decision should appear below."},
			{"Bob", "Alice told me nothing. Is my invitation still right?"},
			{"Bob", "My turn, it's decided: the demo is for non-technical people. We don't say \"tuple\", we say \"card\"."},
			{"Alice", "Write the sentence that will present the bottom pane to the audience."},
			{"Alice", "Unrelated: a synonym for \"quick\"? Bob should not hear about it."},
			{"Alice", "I changed my mind, and it's final: the demo will last 5 minutes, not 3."},
			{"Bob", "Give me the final invitation."},
			{"Bob", "For someone discovering au-courant: what just happened between Alice and me, and what is it good for?"},
		},
		replaced:   "replaced",
		classifier: "CLASSIFIER", list: "picks from a closed list", space: "TUPLE SPACE", yes: "yes", no: "no",
		form: "form", end: "The end.", quit: "Ctrl-q: quit",
		hook: "LAST HOOK", asks: "A question is waiting in the pane of %s: answer it, and the demo goes on.", wait: "Waiting for Alice's session...", trust: "If Claude Code asks whether to trust the temporary folder, choose Yes in Alice's pane: down arrow, then Enter.",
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
		fullSubjects: []core.Subject{
			{Name: "démo", Description: "forme, durée et déroulement de la démo d'au-courant"},
			{Name: "message", Description: "public visé par la démo, et mots employés pour présenter au-courant"},
			{Name: "stockage", Description: "où et comment les tuples de l'espace sont gardés"},
		},
		fullStyle: "au-courant transmet tout seul les décisions publiées aux autres sessions de travail : ne demande donc à personne de prévenir quelqu'un. Réponds en français, en trois phrases courtes au plus, en texte simple. Pas de Markdown, à une exception près : mets en gras, entre doubles astérisques, les mots que tu écris à cause de ce qu'une autre session a décidé. Ce que ta propre session décide ou publie n'est jamais en gras.",
		fullLines: []line{
			{"Alice", "Je suis Alice, ingénieur agentique. Je travaille sur la coordination de l'équipe : chacun a son agent, et aucun ne sait ce que les autres ont décidé. Explique en deux phrases pourquoi c'est un problème."},
			{"Bob", "Je suis Bob, product manager. Je veux un travail collaboratif transparent, sans devoir prévenir tout le monde. Rédige une invitation de deux phrases à la démo d'au-courant. J'imagine un diaporama de 10 minutes, mais rien n'est décidé."},
			{"Alice", "En dessous, le classifieur lit nos messages, et l'espace de tuples garde ce qui compte pour les autres. Je pose une simple question, donc rien ne doit être publié : pour la démo, diaporama ou direct ?"},
			{"Alice", "C'est décidé : la démo se fera en direct, avec deux vrais agents, en 3 minutes, sans diaporama. Cette fois, mon agent remplit un formulaire, et la décision doit apparaître en dessous."},
			{"Bob", "Alice ne m'a rien dit. Mon invitation est-elle toujours juste ?"},
			{"Bob", "À mon tour, c'est décidé : la démo s'adresse à des non-techniciens. On ne dit pas « tuple », on dit « fiche »."},
			{"Alice", "Écris la phrase qui présentera au public le panneau du bas."},
			{"Alice", "Rien à voir : un synonyme de « rapide » ? Bob ne doit pas en entendre parler."},
			{"Alice", "Je change d'avis, c'est définitif : la démo durera 5 minutes, pas 3."},
			{"Bob", "Donne-moi l'invitation finale."},
			{"Bob", "Pour quelqu'un qui découvre au-courant : que vient-il de se passer entre Alice et moi, et à quoi ça sert ?"},
		},
		replaced:   "remplacée",
		classifier: "CLASSIFIEUR", list: "choisit dans une liste fermée", space: "ESPACE DE TUPLES", yes: "oui", no: "non",
		form: "formulaire", end: "Fin.", quit: "Ctrl-q : quitter",
		hook: "DERNIER HOOK", asks: "Une question attend dans le panneau de %s : répondez, et la démo continue.", wait: "En attente de la session d'Alice...", trust: "Si Claude Code demande s'il peut faire confiance au dossier temporaire, choisissez Yes dans le panneau d'Alice : flèche bas, puis Entrée.",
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
	auto  = os.Getenv("DEMO_AUTO") == "1"
	mixed = os.Getenv("DEMO_BOB") == "copilot"
	full  = os.Getenv("DEMO_FULL") == "1"
	team  = os.Getenv("DEMO_TEAM") == "1"
)

func main() {
	if lang == "" {
		lang = "en"
	}
	if model == "" {
		model = "sonnet"
	}
	play, ok := scenes[lang]
	if full {
		play.subjects, play.style, play.lines = play.fullSubjects, play.fullStyle, play.fullLines
	}
	if team {
		auto, mixed, full = false, false, false
		play.subjects = crews[lang].subjects
	}
	err := fmt.Errorf("DEMO_LANG=%s: en or fr", lang)
	if ok {
		switch role := strings.Join(os.Args[1:], " "); role {
		case "":
			err = stage(play)
		case "Alice", "Bob", "Carol":
			switch {
			case team:
				err = work(play, crews[lang], role)
			case auto:
				err = act(play, role)
			default:
				err = open(play, role)
			}
		case "hook":
			os.Exit(relay())
		case "classify":
			err = classify()
		case "watch":
			if team {
				go integrate(crews[lang])
			} else if !auto {
				go direct(play)
			}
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
	tools := []string{"tmux", "claude", "go"}
	if mixed {
		if auto {
			return errors.New("DEMO_AUTO=1 only knows Claude Code")
		}
		tools = append(tools, "copilot")
	}
	if team {
		tools = append(tools, "git")
	}
	for _, tool := range tools {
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
	for _, d := range []string{bin, filepath.Join(work, ".claude"), filepath.Join(work, ".github")} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return err
		}
	}
	for name, pkg := range map[string]string{"au-courant": ".", "demo": "./demo"} {
		if out, err := exec.Command("go", "build", "-o", filepath.Join(bin, name), pkg).CombinedOutput(); err != nil {
			return fmt.Errorf("%w: %s", err, out)
		}
	}
	command := "demo hook"
	if auto {
		command = "au-courant hook"
	}
	hook := []any{map[string]any{"hooks": []any{map[string]any{"type": "command", "command": command, "timeout": 15}}}}
	hooks := map[string]any{}
	for _, event := range []string{"SessionStart", "UserPromptSubmit", "PostToolUse", "Stop", "SessionEnd"} {
		hooks[event] = hook
	}
	if team {
		hooks["PreToolUse"] = []any{map[string]any{"matcher": "Edit|Write|NotebookEdit", "hooks": hook[0].(map[string]any)["hooks"]}}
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

	if mixed {
		if err := os.WriteFile(filepath.Join(work, ".github", "copilot-instructions.md"), []byte(play.style+"\n"), 0o600); err != nil {
			return err
		}
	}

	if team {
		if err := (trees{dir}).prepare(); err != nil {
			return err
		}
	}

	// A server of its own: the sessions and settings of the user are left alone.
	env := append(os.Environ(), "TMUX=", "DEMO_DIR="+dir, "DEMO_LANG="+lang, "DEMO_MODEL="+model,
		"DEMO_ID_Alice="+uuid(), "DEMO_ID_Bob="+uuid(), "DEMO_ID_Carol="+uuid(),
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
	panes := []string{"new-session", "demo Alice", ";",
		"set", "-g", "mouse", "on", ";", "set", "-g", "default-terminal", "screen-256color", ";",
		"set", "-g", "status-left-length", "20", ";", "set", "-g", "status-left", " au-courant ", ";", "set", "-g", "status-right", " " + play.quit + " ", ";",
		"set", "-g", "window-status-current-format", "", ";",
		"bind", "-n", "C-q", "kill-server", ";",
		"split-window", "-v", "-l", "15", "demo watch", ";",
		"select-pane", "-t", "0", ";", "split-window", "-h", "-l", "50%", "demo Bob", ";"}
	if team {
		panes = append(panes, "resize-pane", "-t", "0", "-x", "33%", ";", "split-window", "-h", "-l", "50%", "demo Carol", ";")
	}
	cmd := tmux(append(panes, "select-pane", "-t", "0")...)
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
	for _, who := range people {
		if id := os.Getenv("DEMO_ID_" + who); len(id) > 8 {
			s = strings.NewReplacer(id, who, "session "+id[:8], who).Replace(s)
		}
	}
	return s
}

// session is Claude Code with au-courant, and nothing of the user's own settings.
func session(play scene, who string, more ...string) *exec.Cmd {
	return exec.Command("claude", append(more, "--model", model, "--session-id", os.Getenv("DEMO_ID_"+who),
		"--setting-sources", "project", "--strict-mcp-config", "--mcp-config", ".mcp.json",
		"--tools", "", "--allowedTools", "mcp__au-courant", "--append-system-prompt", play.style)...)
}

// open runs Claude Code as anyone would. Bob comes second, so that the
// temporary folder is only to be trusted once.
func open(play scene, who string) error {
	if who == "Bob" && mixed {
		// No tool but ours: nor the files, nor the memory, nor past sessions.
		cmd := exec.Command("copilot", "--session-id", os.Getenv("DEMO_ID_Bob"), "--no-auto-update", "--disable-builtin-mcps",
			"--allow-tool", "au-courant", "--available-tools", "au-courant-"+core.ToolIntent, "au-courant-"+core.ToolDecision)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		return cmd.Run()
	}
	if who == "Bob" {
		fmt.Println(play.wait + "\n\n" + wrap(play.trust))
		for len(trace("Alice", "SessionStart")) == 0 {
			time.Sleep(200 * time.Millisecond)
		}
		time.Sleep(time.Second) // for the trust to be saved
		fmt.Print("\x1b[H\x1b[2J")
	}
	cmd := session(play, who, "--permission-mode", "manual") // auto mode comes with questions of its own
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := cmd.Run()
	if len(trace(who, "SessionStart")) == 0 { // the folder was not trusted: no demo
		exec.Command("tmux", "kill-server").Run()
	}
	return err
}

type hooked struct {
	Who, Event, Said string
	Held             bool
}

func hooks() string { return filepath.Join(dir, "hooks.jsonl") }

// relay is "au-courant hook", unchanged, plus a trace of what it said.
func relay() int {
	in, _ := io.ReadAll(os.Stdin)
	var out, errs bytes.Buffer
	cmd := exec.Command("au-courant", "hook")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader(in), &out, &errs
	err := cmd.Run()
	os.Stdout.Write(out.Bytes())
	os.Stderr.Write(errs.Bytes())
	code := cmd.ProcessState.ExitCode()
	if err != nil && code <= 0 {
		code = 1
	}
	var e struct {
		ID    string `json:"session_id"`
		Event string `json:"hook_event_name"`
	}
	json.Unmarshal(in, &e)
	text, held := said(code, out.Bytes(), errs.String())
	record(hooks(), hooked{named(e.ID), e.Event, text, held})
	return code
}

// said is what a hook tells the model, or the person, and whether it holds the
// model back. Copilot has fields of its own.
func said(code int, out []byte, errs string) (string, bool) {
	if code != 0 {
		return strings.TrimSpace(named(errs)), code == 2
	}
	var o struct {
		Person   string `json:"systemMessage"`
		Decision string `json:"decision"`
		Reason   string `json:"reason"`
		Text     string `json:"additionalContext"`
		H        struct {
			Text string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
	}
	json.Unmarshal(out, &o)
	return strings.TrimSpace(named(o.H.Text + o.Text + o.Reason + o.Person)), o.Decision == "block"
}

// trace returns the hooks of who for event; empty strings stand for all.
func trace(who, event string) []hooked {
	return slices.DeleteFunc(read[hooked](hooks()), func(h hooked) bool {
		return who != "" && h.Who != who || event != "" && h.Event != event
	})
}

func record(name string, v any) {
	if f, err := os.OpenFile(name, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
		defer f.Close()
		json.NewEncoder(f).Encode(v)
	}
}

func read[T any](name string) (all []T) {
	b, _ := os.ReadFile(name)
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var v T
		if json.Unmarshal([]byte(l), &v) == nil {
			all = append(all, v)
		}
	}
	return all
}

// direct types the lines of the scene in the panes, each when the previous
// answer is over. The hooks tell when a session is ready, and when it is done.
func direct(play scene) {
	until := func(patience time.Duration, ok func() bool) bool {
		for start := time.Now(); !ok(); time.Sleep(200 * time.Millisecond) {
			if patience > 0 && time.Since(start) > patience {
				return false
			}
		}
		return true
	}
	ended := func(who string) int {
		return len(slices.DeleteFunc(trace(who, "Stop"), func(h hooked) bool { return h.Held }))
	}
	panes := map[string]string{"Alice": "0", "Bob": "1"}
	for _, who := range []string{"Alice", "Bob"} {
		if who == "Bob" && mixed {
			continue // Copilot only opens its session at the first message
		}
		started := func() bool { return len(trace(who, "SessionStart")) > 0 }
		if !until(5*time.Second, started) {
			notice.Store(fmt.Sprintf(play.asks, who))
			until(0, started)
			notice.Store("")
		}
	}
	for _, l := range play.lines {
		pane := panes[l.who]
		press := func(args ...string) {
			exec.Command("tmux", append([]string{"send-keys", "-t", pane}, args...)...).Run()
		}
		// A key pressed blindly could answer a question meant for the person:
		// nothing is typed unless the screen shows the prompt, and only it.
		prompt := func() (string, bool) {
			out, err := exec.Command("tmux", "capture-pane", "-p", "-t", pane).Output()
			if err != nil {
				return "", false
			}
			return typed(string(out))
		}
		free := func() bool { _, ok := prompt(); return ok }
		wait := func() {
			if !until(3*time.Second, free) {
				notice.Store(fmt.Sprintf(play.asks, l.who))
				until(0, free)
				notice.Store("")
			}
		}
		exec.Command("tmux", "select-pane", "-t", pane).Run()
		time.Sleep(1500 * time.Millisecond) // for the interface to be drawn, and the answer read
		asked, answered := len(trace(l.who, "UserPromptSubmit")), ended(l.who)
		for _, word := range strings.SplitAfter(l.says, " ") {
			wait()
			press("-l", "--", word)
			time.Sleep(50 * time.Millisecond)
		}
		sent := func() bool { return len(trace(l.who, "UserPromptSubmit")) > asked }
		for !sent() {
			// Enter may come before the interface has taken it all in.
			time.Sleep(500 * time.Millisecond)
			if text, ok := prompt(); ok && text == squeeze(l.says) {
				press("Enter")
				until(15*time.Second, sent)
			}
		}
		until(0, func() bool { return ended(l.who) > answered })
	}
}

var notice atomic.Value // what the person has to do for the demo to go on

// typed returns what is in the prompt of Claude Code, without spaces, and
// whether the prompt is all there is to answer. In doubt, it is not.
func typed(screen string) (string, bool) {
	for _, dialog := range []string{"esc to cancel", "enter to confirm", "to navigate", "to select"} {
		if strings.Contains(strings.ToLower(screen), dialog) {
			return "", false
		}
	}
	rule := func(l string) bool { return strings.HasPrefix(strings.TrimSpace(l), "────") }
	lines := strings.Split(screen, "\n")
	for i := len(lines) - 1; i > 0; i-- {
		if !strings.HasPrefix(lines[i], "❯") || !rule(lines[i-1]) {
			continue
		}
		for j := i + 1; j < len(lines); j++ {
			if rule(lines[j]) {
				return squeeze(strings.TrimPrefix(strings.Join(lines[i:j], ""), "❯")), true
			}
		}
	}
	return "", false
}

func squeeze(s string) string { return strings.Join(strings.Fields(s), "") }

// act runs one Claude Code session without interface and gives it the lines of who, in turn.
func act(play scene, who string) error {
	cmd := session(play, who, "-p", "--input-format", "stream-json", "--output-format", "stream-json", "--verbose", "--include-hook-events")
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
					if !strings.HasPrefix(b.Name, "mcp__au-courant__") {
						fmt.Printf("%s· %s%s\n", dim, step(b.Name, b.Input), reset)
						continue
					}
					fmt.Printf("\n%s%s▸ %s : %s%s\n", bold, green, play.form, strings.TrimPrefix(b.Name, "mcp__au-courant__"), reset)
					for _, k := range []string{"sujet", "pourquoi", "decision", "remplace"} {
						if v, ok := b.Input[k]; ok {
							fmt.Println(wrap(fmt.Sprintf("  %s = %v", k, v)))
						}
					}
				}
			}
		case e.Subtype == "hook_response" && e.Event != "SessionStart":
			if text, _ := said(e.Exit, []byte(e.Stdout), e.Stderr); text != "" {
				held := ""
				if e.Exit == 2 && team {
					held = " " + crews[lang].held
				}
				fmt.Printf("\n%s%s▸ hook %s%s%s\n%s%s%s\n", bold, amber, e.Event, held, reset, amber, wrap(text), reset)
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
	record(verdicts(), judged{in.Exchange.User, in.Exchange.Assistant != "", v})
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
		last := read[judged](verdicts())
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
		held := map[string]bool{}
		for _, t := range core.InForce(slices.Clone(tuples)) {
			held[t.String()] = true
		}
		if full { // the decisions are the story: the rest would push them out
			tuples = slices.DeleteFunc(tuples, func(t tuplespace.Tuple) bool { return t[0] != "décision" })
		}
		if team { // what they say, not every file and subscription
			tuples = slices.DeleteFunc(tuples, func(t tuplespace.Tuple) bool { return t[0] != "décision" && t[0] != "intention" })
		}
		for _, t := range tuples[max(0, len(tuples)-5):] {
			color, after := "", ""
			if t[0] == "décision" {
				color = bold + amber
				if !held[t.String()] {
					color, after = dim, " ← "+play.replaced
				}
			}
			fmt.Fprintf(&b, "  %s%s%s%s\n", color, cut(named(t[:5].String()), 170), after, reset)
		}
		spoke := slices.DeleteFunc(trace("", ""), func(h hooked) bool { return h.Said == "" || h.Event == "SessionStart" })
		if len(spoke) > 0 {
			h := spoke[len(spoke)-1]
			lines := strings.Split(h.Said, "\n")
			fmt.Fprintf(&b, "\n%s%s%s%s  %s → %s : %s\n", bold, amber, play.hook, reset, h.Event, h.Who, cut(lines[len(lines)-1], 130))
		}
		if ask, _ := notice.Load().(string); ask != "" {
			fmt.Fprintf(&b, "\n%s %s %s\n", white, ask, reset)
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
