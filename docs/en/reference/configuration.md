# Configuration, hooks and reserved tuples

[Français](../../fr/reference/configuration.md) · **English** · [README](../../../README.en.md)

## `.linda.json`

Placed at the root of the repository. Optional: without it, no zone is followed.

| Field | Role | Default |
|---|---|---|
| `remote` | Remote that holds the space | `origin` |
| `ttl` | How long a branch stays reported without a new edit | `336h` (14 days) |
| `refresh` | Delay before a session looks at the space again for a zone | `10m` |
| `zones` | List of `{"name", "paths"}` | empty |

Each path in `paths` is relative to the root:

- ending with `/`, it covers the whole folder: `auth/`;
- otherwise, it is a pattern where `*` does not cross `/`: `db/*.sql`.

The first zone that covers a file wins.

## Hooks

`linda hook <event>` reads on its standard input the JSON sent by Claude Code.

| Event | Effect |
|---|---|
| `session-start` | Publishes the session for 24 h, tidies up, then prints the team's tuples, which Claude Code adds to the context |
| `pre-tool-use` | If the file is in a zone: records that the branch changes it, and tells the agent about the other branches that change it |
| `session-end` | Withdraws the session and tidies up; the changed zones stay reported |

No hook blocks. The exit code is 0, or 1 if a problem is reported (network, configuration); the action goes ahead in both cases.

A session is told only once about each branch and each other session.

Nothing is recorded for the repository's default branch or outside any branch.

## Reserved tuples

| Tuple | Meaning |
|---|---|
| `("session", id, user, branch)` | A session is in progress |
| `("touche", zone, branch, user, pushed)` | Touches: an unmerged branch changes the zone; `pushed` becomes `true` once the branch has been seen on the remote |
| `("dépend", branch, other)` | Depends: the branch is merged after the other |
| `("ressource", name)` | The resource has been used before |
| `("libre", name)` | Free: nobody holds the resource |
| `("tenu", name, user, branch)` | Held: the resource is reserved, until the lease runs out |

`user` is the value of `git config user.name`. All other tuples are yours to define.

## Storage

| Where | What |
|---|---|
| `refs/linda/t/<random>`, remote | A tuple |
| `refs/linda/touche/<digest>`, remote | A `touche` tuple: only one per zone and branch |
| `refs/linda/ressource/<digest>`, remote | A `ressource` tuple |
| `.git/linda/<digest>.json`, local | What a session already knows |

Each ref points to a JSON blob: `{"tuple": [...], "expires": "..."}`, where `expires` is optional.
