package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// GitHub Copilot CLI reads the hooks of .claude/settings.json and names events
// and fields as Claude Code does, but not everything: this is what differs.
// Observed with version 1.0.129.

// fromCopilot tells whether Copilot runs this hook: it sets this variable.
func fromCopilot() bool { return os.Getenv("COPILOT_PROJECT_DIR") != "" }

// Copilot hands a refusal at the end of an answer back as if the person had
// typed it. The mark tells it from a real message.
const copilotMark = "[au-courant] "

// adapt gives an event of Copilot the form of one of Claude Code. It returns
// false for an event that must be ignored.
func (in *hookInput) adapt() bool {
	if tool, ok := strings.CutPrefix(in.ToolName, server+"-"); ok {
		in.ToolName = "mcp__" + server + "__" + tool
	}
	if path, ok := in.ToolInput["path"]; ok && in.ToolInput["file_path"] == nil {
		in.ToolInput["file_path"] = path
	}
	if in.Event == "Stop" && in.Answer == "" {
		in.Answer = lastAnswer(in.Transcript)
	}
	return in.Event != "UserPromptSubmit" || !strings.HasPrefix(in.Prompt, copilotMark)
}

// lastAnswer finds the last thing the model said since the person spoke. Copilot
// writes it down a moment after it runs the hook. If it does not come, the
// message of the person is judged alone.
func lastAnswer(transcript string) string {
	for start := time.Now(); ; time.Sleep(50 * time.Millisecond) {
		answer, complete := readAnswer(transcript)
		if complete || time.Since(start) > time.Second {
			return answer
		}
	}
}

// readAnswer also tells whether the answer is all there: Copilot has then noted
// that it runs the hook.
func readAnswer(transcript string) (answer string, complete bool) {
	f, err := os.Open(transcript)
	if err != nil {
		return "", false
	}
	defer f.Close()
	for r := bufio.NewReader(f); ; {
		line, err := r.ReadBytes('\n')
		var e struct {
			Type string
			Data struct {
				Content  json.RawMessage
				HookType string
			}
		}
		if json.Unmarshal(line, &e) == nil {
			switch e.Type {
			case "user.message":
				answer, complete = "", false
			case "assistant.message":
				var text string
				if json.Unmarshal(e.Data.Content, &text) == nil && strings.TrimSpace(text) != "" {
					answer = text
				}
			case "hook.start":
				complete = complete || e.Data.HookType == "agentStop"
			}
		}
		if err != nil {
			return answer, complete
		}
	}
}

// replyCopilot is what Copilot understands: always JSON and exit code 0. Any
// other code before an edit would forbid it, even when au-courant is at fault.
func replyCopilot(event, say string, no bool, failed error, stdout, stderr io.Writer) int {
	out := map[string]any{}
	switch {
	case no && event == "PreToolUse":
		out["permissionDecision"], out["permissionDecisionReason"] = "deny", say
	case no:
		out["decision"], out["reason"] = "block", copilotMark+say
	case say != "" && event == "Stop": // for the person
		out["systemMessage"] = "au-courant : " + say
	case say != "":
		out["additionalContext"] = say
	}
	if failed != nil {
		fmt.Fprintln(stderr, "au-courant :", failed)
	}
	if len(out) > 0 {
		json.NewEncoder(stdout).Encode(out)
	}
	return 0
}
