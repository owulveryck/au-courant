# Install Linda in a team repository

[Français](../../fr/guides/installer-dans-un-depot.md) · **English** · [README](../../../README.en.md)

Every member needs the `linda` command in their `PATH` and the right to push to the repository.

> Start with a private test repository. Tuples contain user and branch names, readable by anyone who can read the repository.

## 1. Choose the zones

At the root of the repository, create `.linda.json`:

```json
{
  "zones": [
    {"name": "auth", "paths": ["auth/"]},
    {"name": "schema", "paths": ["db/*.sql"]}
  ]
}
```

Declare the parts where one change often gets in the way of another. Zones that are too wide would produce warnings nobody reads any more.

## 2. Delete branches after the merge

In the repository's GitHub settings, turn on the automatic deletion of merged branches. That is the signal that lets Linda forget a finished branch. Otherwise, you will have to run `linda done <branch>` after each merge.

## 3. Plug in the hooks

In `.claude/settings.json`:

```json
{
  "hooks": {
    "SessionStart": [
      {"hooks": [{"type": "command", "command": "linda hook session-start", "timeout": 20}]}
    ],
    "PreToolUse": [
      {"matcher": "Edit|Write|NotebookEdit",
       "hooks": [{"type": "command", "command": "linda hook pre-tool-use", "timeout": 20}]}
    ],
    "SessionEnd": [
      {"hooks": [{"type": "command", "command": "linda hook session-end", "timeout": 20}]}
    ]
  }
}
```

Keep the `timeout` on `SessionEnd`: by default, Claude Code gives that hook only 1.5 seconds.

## 4. Share

Commit `.linda.json` and `.claude/settings.json`.

## 5. Check

Open a session, then run `linda ls` in a terminal. A `("session", ...)` tuple should appear.

## Uninstall

Remove the hooks from `.claude/settings.json`, then delete all the tuples. **This command erases the space for the whole team:**

```sh
git ls-remote origin 'refs/linda/*' | cut -f2 | xargs git push origin --delete
```
