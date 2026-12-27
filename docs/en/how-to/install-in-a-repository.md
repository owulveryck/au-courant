# Install in a repository

[Français](../../fr/guides/installer-dans-un-depot.md) · **English** · [README](../../../README.en.md)

The `linda` command must be in the `PATH`. The space provided is a local file: it links the sessions of **a single machine**. For a team, you need to [write a backend](write-a-backend.md).

## 1. Choose the zones

In `.linda.json`, at the root:

```json
{
  "zones": [
    {"name": "auth", "paths": ["auth/"]},
    {"name": "schema", "paths": ["db/*.sql"]}
  ]
}
```

Pick the parts of the code where one decision often affects another. Outside zones, nothing is followed or held back.

## 2. Declare the tool

In `.mcp.json`:

```json
{"mcpServers": {"linda": {"command": "linda", "args": ["mcp"]}}}
```

The name `linda` is mandatory: the hook recognises the tool by it.

## 3. Plug in the hooks

In `.claude/settings.json`:

```json
{
  "permissions": {"allow": ["mcp__linda"]},
  "hooks": {
    "SessionStart":     [{"hooks": [{"type": "command", "command": "linda hook", "timeout": 10}]}],
    "UserPromptSubmit": [{"hooks": [{"type": "command", "command": "linda hook", "timeout": 10}]}],
    "PreToolUse":       [{"matcher": "Edit|Write|NotebookEdit",
                          "hooks": [{"type": "command", "command": "linda hook", "timeout": 10}]}],
    "PostToolUse":      [{"hooks": [{"type": "command", "command": "linda hook", "timeout": 10}]}],
    "SessionEnd":       [{"hooks": [{"type": "command", "command": "linda hook", "timeout": 10}]}]
  }
}
```

The `permissions` line matters: without it, the agent has to ask for permission to declare itself, and a non-interactive session stops there.

## 4. Check

Open Claude Code in the repository, agree to trust the folder and to use the `linda` server, then ask for a change in a zone. In a terminal:

```sh
linda ls
```

An `intention`, then a `modif`, should appear.

## Several copies of the repository

The worktrees of one clone share the space. To link several clones on the same machine, give them the same file with the `LINDA_SPACE` environment variable.

## Start afresh

The space is the file `.git/linda/space.jsonl`. Deleting it erases everything the sessions told each other. Close them first.
