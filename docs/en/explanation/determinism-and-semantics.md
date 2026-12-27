# Determinism and semantics

[Français](../../fr/explication/determinisme-et-semantique.md) · **English** · [README](../../../README.en.md)

An LLM understands what it reads, but it does not do the same thing twice. A program always does the same thing, but it understands nothing. `linda` rests on a clear split between the two:

> **The mechanism is deterministic, the meaning is left to the agent.**

## The trouble with instructions

You can write in a prompt: "before changing `auth/`, check whether another branch touches it". The agent will often do it. Then one day, in the middle of a long session, it will forget.

That day, the conflict shows up at the PR. And the omission is invisible: nothing tells "nobody touches it" apart from "I did not look".

## Hooks: taking the decision away from the agent

A hook is a command that Claude Code runs itself at a precise moment of the session. The agent chooses neither to call it nor to ignore it.

| Moment | Hook | In the space | What the agent no longer has to think about |
|---|---|---|---|
| The session opens | `SessionStart` | `out` of the session, reading of the space | Announcing itself, looking at what others do |
| An edit in a zone | `PreToolUse` | `out` of `touche`, reading of the other branches | Saying what it changes, checking who else changes it |
| The session closes | `SessionEnd` | `in` of the session, tidying up | Removing what is no longer true |

The hook does not block the edit. It guarantees that the information **reaches** the agent. What the agent makes of it is a matter of judgement: start from the other branch, declare a dependency, ask the user, or carry on because the two pieces of work are independent.

## Four layers, from the safest to the least safe

| Layer | Question | Who answers | Reliability |
|---|---|---|---|
| Atomicity | Who gets the tuple? | Git | A single winner |
| Triggering | When is Linda called? | The hook | On every configured event |
| Form | Does this tuple match the pattern? | `linda` | Exact comparison |
| Meaning | Does this branch really depend on that one? | The agent or a human | A judgement, which can be wrong |

Each layer relies on the ones above it. An error of meaning can produce wrong information, but never two holders of the same resource.

## Semantics: an exact type, a free content

Take this tuple:

```
("intent", "Alice", "will change the auth API")
```

The first two fields serve to **find** the tuple. They are compared exactly. The last one serves to **understand** it. `linda` carries it without interpreting it; the agent is the one who will see that "will change the auth API" also affects its own work on the login page.

One could want semantic matching, where `in` would withdraw a tuple "close enough" to the request. We rule it out for `in`:

- withdrawal is **destructive**: a misleading resemblance would take the tuple away from whoever needed it;
- the result would vary from one call to the next, and nobody could reason about a lock any more.

For **reading**, the risk is different: a bad match destroys nothing. Hence the rule:

> **Take by form, read by meaning.**

Today, reading by meaning is done simply: the `SessionStart` hook gives the tuples to the agent, which judges which ones concern it. Semantic search inside the tool is a possible evolution, useful only if the space grows too large to be read whole.

## What "deterministic" does not mean

- **You cannot predict who will win.** If two sessions reserve the same resource, one of them gets it, and you cannot tell which. What is guaranteed is that there will be only one.
- **The choice of a tuple remains arbitrary** when several match. This was already the case in Linda.
- **A hook can fail.** After a crash, `SessionEnd` does not run: this is why session tuples and reservations expire. And if the network is down, the edit goes through, with a warning.
- **A hook only sees what it is shown.** A `sed` command run by the agent does not go through `PreToolUse` as configured here.

## Where should the next rule go?

For each new idea, ask: **can a program decide without understanding?**

- **Yes**: put it in a hook. "This branch changes the `auth` zone."
- **No**: leave it to the agent. "Is this dependency real?"

Often you need both: the hook brings the fact, the agent draws a conclusion, and a human can correct it.
