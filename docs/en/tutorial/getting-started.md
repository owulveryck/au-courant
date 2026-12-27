# Getting started

[Français](../../fr/tutoriel/premiers-pas.md) · **English** · [README](../../../README.en.md)

We will have two sessions, Alice and Bob, talk to each other without starting any agent: we will play the part of Claude Code ourselves. You need Git and Go, on Linux or macOS. The hook's messages are in French; this page says what they mean.

## 1. Install the command

From the `au-courant` folder:

```
go install .
```

If `au-courant` is not found, add `$(go env GOPATH)/bin` to your `PATH`.

## 2. Create a repository with a followed subject

```sh
cd "$(mktemp -d)"
git init -q .
echo '{"subjects": [{"name": "auth", "paths": ["auth/"]}]}' > .au-courant.json
```

## 3. Play the part of Claude Code

At each step of a session, Claude Code runs `au-courant hook` and describes the event to it in JSON. This function does the same:

```sh
event() {  # session, event, tool, arguments
  printf '{"session_id": "%s", "hook_event_name": "%s", "tool_name": "%s", "tool_input": %s, "cwd": "%s"}' \
    "$1" "$2" "$3" "$4" "$PWD" | au-courant hook
}
FILE="{\"file_path\": \"$PWD/auth/token.go\"}"
```

## 4. Edit without telling anyone

```sh
event alice PreToolUse Edit "$FILE" || echo "edit held back"
```

The hook refuses and tells the agent what to do. So Alice declares an intention (`pourquoi` means "why"), then tries again:

```sh
event alice PostToolUse mcp__au-courant__declare_intent '{"sujet": "auth", "pourquoi": "switch tokens to JWT"}'
event alice PreToolUse Edit "$FILE" && echo "edit accepted"
```

## 5. A second session arrives

```sh
event bob PostToolUse mcp__au-courant__declare_intent '{"sujet": "auth", "pourquoi": "write the login page"}'
```

In reply, Bob immediately learns what Alice is doing. Bob asked for nothing: declaring a subject (`sujet`) means subscribing to it.

## 6. Make a decision

```sh
event alice PostToolUse mcp__au-courant__declare_decision '{"sujet": "auth", "decision": "Lookup is replaced by Parse"}'
event bob PreToolUse Edit "$FILE" || echo "Bob must read the decision first"
event bob PreToolUse Edit "$FILE" && echo "Bob carries on"
```

Bob's first edit is held back: a decision came in meanwhile, and the hook shows it. The second one goes through. Bob does not wait for Alice, but is certain to have read it.

## 7. Look at the space

```sh
event alice PostToolUse Edit "$FILE"
event alice SessionEnd "" '{}'
au-courant ls
```

What is left is Bob's intention, Alice's decision (`décision`) and the file Alice changed (`modif`). Alice's intention went away with the session.

## What next

To try it with real agents: [Install in a repository](../how-to/install-in-a-repository.md).
