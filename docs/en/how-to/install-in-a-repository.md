# Install in a repository or a folder

[Français](../../fr/guides/installer-dans-un-depot.md) · **English** · [README](../../../README.en.md)

The `au-courant` command must be in the `PATH`. The space provided links the sessions of **a single machine**. For a team, you need to [plug in another space](plug-in-an-adapter.md).

A Git repository is fine, but not required: any folder with a `.au-courant.json` file will do, including its subfolders.

## 1. Choose the subjects

In `.au-courant.json`, at the root:

```json
{
  "subjects": [
    {"name": "lancement", "description": "date and scope of the market launch"},
    {"name": "auth", "description": "login and tokens", "paths": ["auth/"]}
  ]
}
```

- The **description** is for the classifier: one sentence that tells this subject from the others.
- **Paths** are optional. A subject that has some is also recognised by the files being edited, and requires a declaration before the first edit.

To open or close a subject along the way, without touching the file:

```sh
au-courant subject open salon "taking part in the June trade show"
au-courant subject close salon
```

## 2. Declare the tool

In `.mcp.json`:

```json
{"mcpServers": {"au-courant": {"command": "au-courant", "args": ["mcp"]}}}
```

The name `au-courant` is mandatory: the hook recognises the tool by it.

## 3. Plug in the hooks

In `.claude/settings.json`:

```json
{
  "env": {"AUCOURANT_CLASSIFIER": "claude"},
  "permissions": {"allow": ["mcp__au-courant__declare_intent"]},
  "hooks": {
    "SessionStart":     [{"hooks": [{"type": "command", "command": "au-courant hook", "timeout": 15}]}],
    "UserPromptSubmit": [{"hooks": [{"type": "command", "command": "au-courant hook", "timeout": 15}]}],
    "PreToolUse":       [{"matcher": "Edit|Write|NotebookEdit",
                          "hooks": [{"type": "command", "command": "au-courant hook", "timeout": 15}]}],
    "PostToolUse":      [{"hooks": [{"type": "command", "command": "au-courant hook", "timeout": 15}]}],
    "Stop":             [{"hooks": [{"type": "command", "command": "au-courant hook", "timeout": 15}]}],
    "SessionEnd":       [{"hooks": [{"type": "command", "command": "au-courant hook", "timeout": 15}]}]
  }
}
```

- **Only code?** Remove `AUCOURANT_CLASSIFIER`. Only subjects with paths will be recognised, without calling a model.
- **Read before publishing.** With these settings, Claude Code shows you each decision to be announced and waits for your approval. To do without, allow `mcp__au-courant` as a whole. This is required for a non-interactive session.

## 4. Check

Open Claude Code in the folder, agree to trust it and to use the `au-courant` server, then talk about a subject. In a terminal:

```sh
au-courant ls
```

An `abonnement` (subscription) should appear.

## What goes to the classifier

At each message, the text you write, then the agent's answer, are sent to the classifier (4,000 characters at most for each). With `claude`, they go to the same provider as the session. With an external program, it is up to you to know where it sends them. Only the subject and the declared sentences enter the space.

## Several copies of the repository

The worktrees of one clone share the space. To link several clones or folders on the same machine, give them the same file with `AUCOURANT_SPACE`.

## Start afresh

The space is the file `.git/au-courant/space.jsonl`, or `.au-courant/space.jsonl` outside Git. Deleting it erases everything the sessions told each other. Close them first.
