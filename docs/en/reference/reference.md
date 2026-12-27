# Tuples, tools, hooks and configuration

[Français](../../fr/reference/reference.md) · **English** · [README](../../../README.md)

## Tuples

What sessions say and do always has the same shape: `(kind, session, branch, subject, text, time)`.

| Kind | Written by | Text | Goes away |
|---|---|---|---|
| `intention` | The `declare_intent` tool | What the session is going to do | When the session ends |
| `décision` | The `declare_decision` tool | The decision or fact being announced | Never |
| `abonnement` (subscription) | Code, when the session talks about a subject or declares it | Empty | When the session ends |
| `modif` | The hook, after an edit | The path of the file | Never |
| `remplacement` (replacement) | Code, when a decision cancels another | The references of the old one and the new one | Never |

A decision has a six-character **reference**, computed from its content. A decision that has been replaced stays in the space, but is no longer passed on.

A **sign of life** is a tuple `("présence", session, time)`, written at most every 5 minutes by a session that follows a subject, and withdrawn when it ends. After 30 minutes without any, its intentions and subscriptions are shown as those of a session "inactive depuis…" (idle for…).

A subject opened with `au-courant subject open` is a tuple `("sujet", name, description)`. If it comes from another machine, it is closed there. Outside Git, the branch is empty.

## Tools

| Tool | Fields |
|---|---|
| `declare_intent` | `sujet` (subject), `pourquoi` (why) |
| `declare_decision` | `sujet`, `decision`, `remplace` (replaces) |

`sujet` must be in the current list. The text is 1 to 300 characters long; line breaks are replaced by spaces. Any other field is refused. `remplace` is the list of the references being cancelled, empty if none. A reference that does not hold on this subject is reported to the agent, and the decision is published all the same.

The tool only validates, and says so. The `PostToolUse` hook does the publishing, then confirms it to the agent: “Intention publiée” (published) or “Décision publiée”. If it fails, it says “NON PUBLIÉ” (not published), with the reason.

## Hooks

`au-courant hook` reads the event on its standard input.

| Event | Effect |
|---|---|
| `SessionStart` | Recalls the rules, shows the intentions and decisions of others |
| `UserPromptSubmit` | Has the subjects of the message recognised, subscribes the session to them, shows what is new |
| `PreToolUse` | Holds the edit back if the file depends on an undeclared subject, or if an unread decision has just arrived; otherwise, shows what is new |
| `PostToolUse` | Publishes a `modif` or a declaration. If the agent read a file with `Read`, subscribes the session to its subject. Then shows what is new |
| `Stop` | Has the whole exchange judged and subscribes the session to its subjects. Holds the agent back only once if it has not read a decision, or seems to have forgotten an announcement. If the exchange matters but fits no subject, tells the person |
| `SessionEnd` | Withdraws the session's intentions and subscriptions |

**What is new** means the tuples of other sessions, on the subjects the session is subscribed to, that it has not seen yet. Subscribing to a subject also shows everything already said about it.

A hook can be killed before the agent gets its answer: what it had to say is then said again by the first event that comes more than 20 seconds later. If in doubt, the agent hears something twice rather than never.

| Exit code | Meaning |
|---|---|
| 0 | The action goes ahead. A declaration that was not published is reported to the agent |
| 1 | `au-courant` has a problem and reports it; the action goes ahead |
| 2 | Edit held back, or announcement requested; the reason is given to the agent |

## Commands

| Command | Effect |
|---|---|
| `au-courant hook` | Handles an event |
| `au-courant mcp` | Serves the tools |
| `au-courant subject` | Prints the followed subjects |
| `au-courant subject open NAME DESCRIPTION` | Opens a subject |
| `au-courant subject close NAME` | Closes a subject opened this way; what was said about it stays |
| `au-courant share` | Tells whether the space is shared with other machines, and how the last exchange went |
| `au-courant share on [--public] [REMOTE]` | Shares it through a Git remote: `origin` by default. `--public` is required if GitHub shows this repository to everyone |
| `au-courant share now` | Sends and receives at once |
| `au-courant share off` | Stops, and removes from the remote what this machine shared |
| `au-courant eval FOLDER` | Measures the classifier on `subjects.json` and `exchanges.jsonl` |
| `au-courant ls` | Prints what sessions said and did, and reports the lines of the space that cannot be read, which are ignored |
| `au-courant ls décision '?' '?' auth '?' '?'` | Prints the matching tuples |

A pattern has as many fields as the tuple. `'?'` accepts any value; keep the quotes, the shell gives `?` a meaning of its own.

## Configuration

`.au-courant.json`, at the root of the repository: `subjects` is a list of `{"name", "description", "paths", "follows"}`, where `paths` and `follows` are optional. `follows` names the subjects this one depends on: subscribing to it also subscribes to them, but not to those they follow in turn. `au-courant subject` points out an unknown name. A path ending in `/` covers a whole folder. Otherwise, it is a pattern where `*` does not cross `/`. The first subject that covers a file wins. Without any subject, `au-courant` does nothing.

| Variable | Role |
|---|---|
| `AUCOURANT_CLASSIFIER` | `claude`, or a command: model or deterministic computation. Absent: only files allow a subject to be recognised |
| `AUCOURANT_SUBJECTS` | A command that provides more subjects |
| `AUCOURANT_SPACE` | File of the local space. By default `.git/au-courant/space.jsonl`, shared by the clone's worktrees, or `.au-courant/space.jsonl` outside Git |

The format of the commands is in [Plug in an adapter](../how-to/plug-in-an-adapter.md).
