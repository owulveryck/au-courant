# Tuples, tools, hooks and configuration

[Français](../../fr/reference/reference.md) · **English** · [README](../../../README.en.md)

## Tuples

They all have the same shape: `(kind, session, branch, zone, text, time)`.

| Kind | Written by | Text | Goes away |
|---|---|---|---|
| `intention` | The `declare_intent` tool | What the session is going to do | When the session ends |
| `décision` | The `declare_decision` tool | The choice being announced | Never |
| `modif` | The hook, after an edit | The path of the file | Never |

## Tools

| Tool | Fields |
|---|---|
| `declare_intent` | `zone`, `pourquoi` (why) |
| `declare_decision` | `zone`, `decision` |

`zone` must be a zone from `.linda.json`. The text is 1 to 300 characters long; line breaks are replaced by spaces. Any other field is refused.

The tool only validates. The `PostToolUse` hook does the publishing.

## Hooks

`linda hook` reads the event on its standard input.

| Event | Effect |
|---|---|
| `SessionStart` | Recalls the rules, shows the intentions and decisions of others |
| `UserPromptSubmit` | Shows what is new |
| `PreToolUse` | Holds the edit back if the zone has not been declared, or if an unread decision has just arrived; otherwise, shows what is new |
| `PostToolUse` | Publishes a `modif` or a declaration, then shows what is new |
| `SessionEnd` | Withdraws the session's intentions |

**What is new** means the tuples of other sessions, in the zones the session has declared, that it has not seen yet. A first intention in a zone also shows everything already said there.

| Exit code | Meaning |
|---|---|
| 0 | The action goes ahead |
| 1 | `linda` has a problem and reports it; the action goes ahead |
| 2 | Edit held back; the reason is given to the agent |

## Commands

| Command | Effect |
|---|---|
| `linda hook` | Handles an event |
| `linda mcp` | Serves the tools |
| `linda ls` | Prints all tuples |
| `linda ls décision '?' '?' auth '?' '?'` | Prints the matching tuples |

A pattern has as many fields as the tuple. `'?'` accepts any value; keep the quotes, the shell gives `?` a meaning of its own.

## Configuration

`.linda.json`, at the root of the repository: `zones` is a list of `{"name", "paths"}`. A path ending in `/` covers a whole folder. Otherwise, it is a pattern where `*` does not cross `/`. The first zone that covers a file wins. Without zones, `linda` does nothing.

`LINDA_SPACE`: path of the local space's file. By default, `.git/linda/space.jsonl`, shared by all the worktrees of the clone.
