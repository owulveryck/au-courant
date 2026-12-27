# Install in a repository or a folder

[Français](../../fr/guides/installer-dans-un-depot.md) · **English** · [README](../../../README.md)

The `au-courant` command must be in the `PATH`. The space links the sessions of **a single machine**, unless you choose to [share it through GitHub](#share-with-other-machines).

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
- **Paths** are optional. A subject that has some is also recognised by the files being edited, and requires a declaration before the first edit. Reading one of these files is enough to follow the subject, with nothing to declare.
- **Dependencies** (`follows`) are optional: with `"follows": ["auth"]`, whoever works on this subject also hears what is decided about `auth`. Useful when some code uses another.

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

## With GitHub Copilot CLI

Copilot CLI reads `.claude/settings.json` and `.mcp.json` itself, once the folder is trusted: the same installation serves both agents, which then share the same space. `au-courant hook` finds out by itself which one is calling. Tried with version 1.0.129.

- **The classifier**: Copilot ignores the `env` block of this file. Set `AUCOURANT_CLASSIFIER` in your shell. The value `claude` requires Claude Code to be installed and signed in; otherwise, give [your own command](plug-in-an-adapter.md#a-classifier).
- **Permission**: run `copilot --allow-tool au-courant` for the agent to announce without asking each time.
- **At the end of an answer**, the hook's message appears in the conversation as if you had typed it, preceded by `[au-courant]`.

Do not add the same hooks to `.github/hooks/`: they would run twice.

## What goes to the classifier

At each message, the text you write, then the agent's answer, are sent to the classifier (4,000 characters at most for each: of a longer text, only the beginning and the end). With `claude`, they go to the same provider as the session. With an external program, it is up to you to know where it sends them. Only the subject and the declared sentences enter the space.

## Several copies of the repository

The worktrees of one clone share the space. To link several clones or folders on the same machine, give them the same file with `AUCOURANT_SPACE`.

## Share with other machines

Sharing goes through the project's remote repository, on GitHub or elsewhere. It is **off by default**, and everyone turns it on in their own clone:

```sh
au-courant share on
```

There is no server, and no account to create: it uses your usual Git access. You must be able to push to this repository, and to reach it without Git asking anything (SSH agent or saved credentials).

- **What leaves**: everything that sessions say and do here, including before you turned it on: decisions, intentions, subjects, names of files and branches. Your messages and the agents' answers do not leave.
- **Who reads it**: everyone who can read the repository. **If it is public, that means anyone**: `au-courant` then refuses, unless you add `--public`. This is only checked when you turn sharing on, and only for github.com: if you make the repository public later, think of `share off`.
- **Where**: one ref per machine, `refs/au-courant/v1/…`, apart from branches and tags. It holds the present state, without history.
- **When**: a decision or an intention leaves at once, the rest about every 10 seconds. Everyone receives at the same pace, and when a session starts, which waits for this exchange (5 seconds at most). A small background process takes care of it, and stops after 5 minutes without any action from an agent.
- **Your Git hooks apply.** A `pre-push` that checks what goes out also sees these, and may refuse them. If it is slow, it slows the sharing down.
- **Offline**, work goes on, and the rest leaves when the network is back. `au-courant share` shows the last error.

`au-courant share off` removes everything from the remote, and forgets what came from others. What someone has already read or copied cannot be taken back, and GitHub may keep removed content for some time: do not rely on it to erase a secret.

## Start afresh

The space is the file `.git/au-courant/space.jsonl`, or `.au-courant/space.jsonl` outside Git. Deleting it erases everything the sessions told each other. If the space is shared, run `au-courant share off` first. Close them first.
