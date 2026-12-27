# Configuration, hooks and reserved tuples

[Français](../../fr/reference/configuration.md) · **English** · [README](../../../README.en.md)

## `.linda.json`

Placed at the root of the repository. Optional: without it, no zone is protected.

| Field | Role | Default |
|---|---|---|
| `remote` | Remote that holds the space | `origin` |
| `lease` | Length of the lease on a zone | `1h` |
| `zones` | List of `{"name", "paths"}` | empty |

Each path in `paths` is relative to the root:

- ending with `/`, it covers the whole folder: `auth/`;
- otherwise, it is a pattern where `*` does not cross `/`: `db/*.sql`.

The first zone that covers a file wins.

## Hooks

`linda hook <event>` reads on its standard input the JSON sent by Claude Code.

| Event | Effect |
|---|---|
| `session-start` | Publishes the session for 24 h, then prints the team's tuples, which Claude Code adds to the context |
| `pre-tool-use` | Takes the zone of the edited file, or renews its lease |
| `session-end` | Withdraws the session and frees its zones |

| Code | Meaning |
|---|---|
| 0 | The action goes ahead |
| 1 | A problem is reported (network, configuration, missing token), the action goes ahead |
| 2 | Edit refused: another session holds the zone |

The space is not queried while the session still has more than half of its lease.

## Reserved tuples

| Tuple | Meaning |
|---|---|
| `("zone", name)` | The zone has been initialised |
| `("libre", zone)` | Free: nobody is editing the zone |
| `("tenu", zone, session, user)` | Held: a session has the zone, until its lease runs out |
| `("session", id, user, branch)` | A session is in progress |

`user` is the value of `git config user.name`. All other tuples are yours to define.

## Storage

| Where | What |
|---|---|
| `refs/linda/t/<random>`, remote | A tuple |
| `refs/linda/zone/<digest>`, remote | A zone marker |
| `.git/linda/<digest>.json`, local | The leases a session knows about |

Each ref points to a JSON blob: `{"tuple": [...], "expires": "..."}`, where `expires` is optional.
