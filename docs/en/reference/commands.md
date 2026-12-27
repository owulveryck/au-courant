# Commands

[Français](../../fr/reference/commandes.md) · **English** · [README](../../../README.en.md)

All commands run from the Git repository where the team works.

| Command | Effect | Waits |
|---|---|---|
| `linda out [-ttl duration] field...` | Puts a tuple down | no |
| `linda rd [-timeout duration] pattern...` | Prints a matching tuple | yes |
| `linda in [-timeout duration] pattern...` | Withdraws and prints a matching tuple | yes |
| `linda rdp pattern...` | Like `rd` | no |
| `linda inp pattern...` | Like `in` | no |
| `linda ls [pattern...]` | Prints all matching tuples, or all of them | no |
| `linda done [branch...]` | Forgets merged or abandoned branches; the current one by default | no |
| `linda lock [-ttl duration] name` | Reserves a unique resource | no |
| `linda unlock name` | Gives back a resource you hold | no |
| `linda gc` | Forgets branches deleted from the remote and expired tuples | no |
| `linda hook event` | Handles a hook, see [Configuration](configuration.md) | no |

`eval`, Linda's fourth primitive, is not implemented.

## Options

- `-ttl`: lifetime of the tuple for `out`, unlimited by default; length of the reservation for `lock`, `1h` by default.
- `-timeout`: maximum wait. Without it, `in` and `rd` wait forever.
- Durations are written `30s`, `15m`, `48h`.
- Options come before the fields. If the first field starts with a dash, separate it with `--`.

## Fields

| Written | Value |
|---|---|
| `17`, `3.5` | number |
| `true`, `false` | boolean |
| `auth` | text |
| `'"17"'` | the text `17` |

## Patterns

| Written | Accepts |
|---|---|
| a value | the same value, of the same type |
| `'?string'` | any text |
| `'?number'` | any number |
| `'?bool'` | any boolean |
| `'?'` | any value |

A pattern only matches a tuple with the same number of fields. If several tuples match, the choice is arbitrary. `out` refuses fields starting with `?`.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | Success; for `ls`, even if the list is empty |
| 1 | No tuple matches, the wait timed out, or the resource is already reserved |
| 2 | Error |

`linda hook` has its own codes, described in [Configuration](configuration.md).
