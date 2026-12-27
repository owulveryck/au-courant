# Determinism and semantics

[Français](../../fr/explication/determinisme-et-semantique.md) · **English** · [README](../../../README.en.md)

An LLM understands what it reads, but it does not do the same thing twice. A program always does the same thing, but it understands nothing. `linda` rests on a clear split between the two:

> **The mechanism is deterministic, the meaning is left to the agent.**

## The trouble with instructions

You can write in a prompt: "before changing `auth/`, check that nobody is working on it". The agent will often do it. Then one day, in the middle of a long session, it will forget.

For the quality of a text, "often" is good enough. For a lock, it is not: a lock that is respected nine times out of ten is not a lock.

## Hooks: taking the decision away from the agent

A hook is a command that Claude Code runs itself at a precise moment of the session. The agent chooses neither to call it nor to ignore it.

| Moment | Hook | Linda primitive | What the agent no longer has to think about |
|---|---|---|---|
| The session opens | `SessionStart` | `out` of the session, reading of the space | Announcing itself, looking at what others do |
| Before an edit | `PreToolUse` | `in` of the `libre` token, `out` of the `tenu` lock | Checking that the zone is available |
| The session closes | `SessionEnd` | `in` of the lock, `out` of the token | Giving the zone back |

If the zone is taken, the hook exits with code 2: Claude Code refuses the edit and passes the reason on to the agent, which can then think about what else to do. The machine applies the rule, intelligence handles the reaction.

## Four layers, from the safest to the least safe

| Layer | Question | Who answers | Reliability |
|---|---|---|---|
| Atomicity | Who gets the tuple? | Git | A single winner |
| Triggering | When is Linda called? | The hook | On every configured event |
| Form | Does this tuple match the pattern? | `linda` | Exact comparison |
| Meaning | Does this PR really depend on number 12? | The agent or a human | A judgement, which can be wrong |

Each layer relies on the ones above it. An error of meaning can produce wrong information, but never two holders of the same zone.

## Semantics: an exact type, a free content

Take this tuple:

```
("intent", "Alice", 42, "changes the auth API")
```

The first three fields serve to **find** the tuple. They are compared exactly. The last one serves to **understand** it. `linda` carries it without interpreting it; the agent is the one who will see that "changes the auth API" also affects its own work on the login page.

One could want semantic matching, where `in` would withdraw a tuple "close enough" to the request. We rule it out for `in`:

- withdrawal is **destructive**: a misleading resemblance would take the tuple away from whoever needed it;
- the result would vary from one call to the next, and nobody could reason about a lock any more.

For **reading**, the risk is different: a bad match destroys nothing. Hence the rule:

> **Take by form, read by meaning.**

Today, reading by meaning is done simply: the `SessionStart` hook gives the tuples to the agent, which judges which ones concern it. Semantic search inside the tool is a possible evolution, useful only if the space grows too large to be read whole.

## What "deterministic" does not mean

- **You cannot predict who will win.** If two sessions ask for the same zone, one of them gets it, and you cannot tell which. What is guaranteed is that there will be only one.
- **The choice of a tuple remains arbitrary** when several match. This was already the case in Linda.
- **A hook can fail.** After a crash, `SessionEnd` does not run: this is why locks have a lease. And if the network is down, the edit goes through, with a warning.
- **A hook only sees what it is shown.** A `sed` command run by the agent does not go through `PreToolUse` as configured here.

## Where should the next rule go?

For each new idea, ask: **can a program decide without understanding?**

- **Yes**: put it in a hook. "A PR must declare its dependencies, even if only to say it has none."
- **No**: leave it to the agent. "Is this dependency real?"

Often you need both: the hook demands that an answer exists, the agent provides it, and a human can correct it.
