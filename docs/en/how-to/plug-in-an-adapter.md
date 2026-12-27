# Plug in an adapter

[Français](../../fr/guides/brancher-un-adaptateur.md) · **English** · [README](../../../README.md)

The core knows only interfaces. A classifier or a subject source is plugged in **without writing Go**: any program will do. A space takes code.

## A classifier

Give its command in `AUCOURANT_CLASSIFIER`. It is run at each exchange and receives on its standard input:

```json
{"exchange": {"user": "On sort en mars.", "assistant": "C'est noté."},
 "subjects": [{"name": "lancement", "description": "mise sur le marché"}]}
```

`assistant` is absent when the person has just spoken. It answers on its standard output:

```json
{"subjects": ["lancement"], "impact": true}
```

- `subjects`: names **taken from the list received**. Any other name is refused and reported.
- `impact`: true if the exchange settles something new that may change the work of others, **even if `subjects` is empty**: the person is then invited to open a subject.

After 12 seconds, the call is given up and the work goes on.

### Which one to choose

The classifier is a role, not a technique. The core only checks that the subjects come from the list.

| Classifier | Same message, same verdict? | Suits when |
|---|---|---|
| Small "System 1" model (`claude`, or a local model) | Not guaranteed | People speak freely, in unforeseen words, and decisions must be spotted |
| Cosine similarity between the message and the descriptions | Yes, with a fixed vector model and threshold | Subjects are clearly distinct; a threshold has to be tuned |
| Keywords, word cloud | Yes | The vocabulary is stable and specific to each subject; nothing may leave the machine |

A complete classifier based on shared words:

```python
import json, re, sys

def mots(texte):
    return set(re.findall(r"\w{5,}", texte.lower()))

entree = json.load(sys.stdin)
dit = mots(entree["exchange"]["user"])
sujets = [s["name"] for s in entree["subjects"] if dit & mots(s["name"] + " " + s.get("description", ""))]
json.dump({"subjects": sujets, "impact": False}, sys.stdout)
```

On the 56 exchanges of `eval/`, with the message alone for subjects:

| | Subjects found | Exchanges with one subject too many | Announcements detected | Time per call |
|---|---|---|---|---|
| Claude Haiku (2 runs) | 48 and 50 out of 51 | 2 and 1 | 25 out of 25 | about 2 s |
| Shared words (above) | 20 out of 51 | 2 | none | under 0.1 s |
| Cosine on 4-letter sequences, threshold 0.12 | 20 out of 51 | 7 | none | under 0.1 s |

Both computations are rudimentary, and compare with the descriptions only, with no added vocabulary. Similarity on *embeddings* has not been measured.

**`impact` is the hard part**: "we ship in March" and "what if we shipped in March?" have almost the same words. A deterministic classifier may always answer `false`. You then lose the reminder at the end of the answer, not the announcements: the agent has known the rule since the session opened, but nothing makes up for its forgetting.

They can also be **combined** in one program: the computation first, the model only if it finds nothing.

### Measure it

```sh
AUCOURANT_CLASSIFIER="my-program" au-courant eval eval/
```

The command compares its answers with annotated exchanges and prints the differences. The `eval/` folder holds 56 of them, invented, in French. Add cases from your team: those are the ones that count. Watch unjustified alerts first, they disturb everyone.

## A subject source

Give its command in `AUCOURANT_SUBJECTS`. It prints the list:

```json
[{"name": "lancement", "description": "mise sur le marché"}]
```

For example, the GitHub issues labelled `sujet`:

```json
"env": {
  "AUCOURANT_SUBJECTS": "gh issue list --label sujet --json title,body --jq '[.[] | {name: .title, description: .body}]'"
}
```

Its answer is kept for a minute. These subjects are added to those of `.au-courant.json` and to those opened with `au-courant subject open`.

Commands come from the environment and never from `.au-courant.json`: opening someone else's folder must not run their programs.

## A space

This is the interface of the `tuplespace` package:

```go
type Space interface {
	Out(ctx context.Context, t Tuple) error
	Rd(ctx context.Context, p Pattern) (Tuple, error)
	In(ctx context.Context, p Pattern) (Tuple, error)
	Since(ctx context.Context, p Pattern, c Cursor) ([]Tuple, Cursor, error)
}
```

### What to guarantee

- **`In` is exclusive**: a tuple is withdrawn by a single caller, even across machines.
- **`Rd` and `In` wait** until a tuple matches, or the context ends.
- **`Since` misses nothing and repeats nothing.** This is the tricky part: if two writes cross, a tuple must never appear *before* a cursor already returned. A sequence number assigned at write time is not enough if numbers become visible out of order. Neither is a clock.
- **`Since` does not wait**: it is called at every action of the agent, so it must also be fast.

`ErrElsewhere` is the only exception allowed: a distributed space may refuse to give `In` a tuple published on another machine. This is what [sharing through GitHub](install-in-a-repository.md#share-with-other-machines) does, which may be all you need.

### Check it

`spacetest` checks these promises. In your package's tests:

```go
func TestSpace(t *testing.T) {
	spacetest.Run(t, func(t *testing.T) func() tuplespace.Space {
		// a new empty space
		return func() tuplespace.Space { return /* a handle on that space */ }
	})
}
```

### Plug it in

A single function chooses the backend: `openWorkspace`, in `workspace.go`. Replace `local.Open` there.

Think about what the space contains: names of branches and files, and sentences written by agents. Access to it should be limited to those who can read the repository.
