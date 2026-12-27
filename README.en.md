# llm-linda

[Français](README.md) · **English**

Sharing context between agents' working sessions: what one decides, the others learn before they write.

> Prototype. The tuple space is an interface. The only implementation provided is a throwaway local file, to try things on one machine. Messages shown to the agent are in French.

![Animation. Without llm-linda: Alice's agent renames Lookup to Parse, Bob's agent does not know and calls Lookup; once the branches are put together, the code does not compile. With llm-linda: the decision is published in a shared space, a hook shows it to Bob's agent before it writes, it calls Parse, and the code compiles.](docs/assets/principe.en.svg)

## The problem

An agent reasons only on what is in front of it: its **context**. And each session has its own, closed to the others.

In a team where everyone works with one or more agents, this means:

- A decision made in one session (a format, a name, an interface) stays in its conversation.
- The other sessions carry on with outdated information, with no way of suspecting it. This is also true between two sessions of the same person.
- Branches and worktrees keep people from overwriting each other, but they hide what is happening next door.
- You find out at the PR, once the code is written.

Asking agents to "remember to tell the others" is not enough: one omission is all it takes. Sharing everything does not work either: a context full of noise is of no use.

## Why this could be a solution

So the aim is to get **the right information, into the right context, at the right time**:

| Question | Answer |
|---|---|
| What **leaves** a session's context? | Its intention, its decisions, the files it changes |
| What **enters** the others'? | Only what concerns the zones of the code they said they are working in |
| **When?** | At their next action. A decision holds back their next edit until it has been read |

The idea comes from Linda, a coordination language from the 1980s. Participants do not send messages: they publish *tuples* in a shared space, and everyone finds there what concerns them. Nobody needs to know whom to warn, or to be present at the same time.

What remained was to have an LLM write those tuples reliably. The answer fits in one sentence:

> **The LLM never writes a tuple. It fills in a form, and code does the rest.**

| Question | Who answers | Deterministic? |
|---|---|---|
| **When** to declare? | A hook refuses the first edit in a zone until the session has declared its intention | Yes |
| **In what form?** | A tool accepts only a known zone and a short text | Yes |
| **Who is speaking, from where, at what time?** | The hook, from Claude Code | Yes |
| **Which files changed?** | The hook, without going through the LLM | Yes |
| **When to warn the others?** | A hook, at their next action | Yes |
| **Why, and what to make of it?** | The LLM | **No**: that is semantics |

```mermaid
flowchart LR
  A["Session A"] -->|"fills in the form"| F["Tool<br/>checks the form"]
  F --> H["Hook<br/>publishes"]
  A -->|"edits a file"| H
  H --> S["Tuple space<br/>(interface)"]
  S --> K["Hook<br/>at the next action"]
  K -->|"shows what is new"| B["Session B<br/>judges and adapts"]
```

Nobody waits for anybody: an edit is only held back long enough to explain oneself, or to read a decision.

Details are in [Determinism and semantics](docs/en/explanation/determinism-and-semantics.md).

## Does it work?

First trial with two real, simultaneous Claude Code sessions: A replaces the function `Lookup` with `Parse`, B writes code that needs one or the other.

| | B knows about it | Merging the two branches |
|---|---|---|
| Without llm-linda (1 run) | No | Does not compile |
| With, run 1 | Yes, and points out the line to change at the merge | Does not compile before that change |
| With, run 2 | Yes, and changes the design of its code | Compiles |

This is encouraging, not conclusive: three runs, on a case built for the occasion. See [The first trial](docs/en/explanation/first-trial.md).

## Documentation

- **Learn**: [Getting started](docs/en/tutorial/getting-started.md)
- **Do**: [Install in a repository](docs/en/how-to/install-in-a-repository.md) · [Write a backend](docs/en/how-to/write-a-backend.md)
- **Look up**: [Tuples, tools, hooks and configuration](docs/en/reference/reference.md)
- **Understand**: [Determinism and semantics](docs/en/explanation/determinism-and-semantics.md) · [The first trial](docs/en/explanation/first-trial.md)
