# au-courant

[Français](README.md) · **English**

Keeping your agents' sessions *au courant* of what the others are doing: what one decides, the others learn in time. For code, or for any other working conversation.

> Prototype. The space provided is a throwaway local file: it links the sessions of a single machine. Messages shown to the agent are in French.

## The problem

An agent reasons only on what is in front of it: its **context**. And each session has its own, closed to the others.

In a team where everyone works with one or more agents, this means:

- A decision made in one session (a format, a name, an interface) stays in its conversation.
- The other sessions carry on with outdated information, with no way of suspecting it. This is also true between two sessions of the same person.
- You notice too late: at the PR, or in a meeting, once the work is done.

Asking agents to "remember to tell the others" is not enough: one omission is all it takes. Sharing everything does not work either: a context full of noise is of no use.

An example with code, without then with the project:

![Animation. Without au-courant: Alice's agent renames Lookup to Parse, Bob's agent does not know and calls Lookup; once the branches are put together, the code does not compile. With au-courant: the decision is published in a shared space, a hook shows it to Bob's agent before it writes, it calls Parse, and the code compiles.](docs/assets/principe.en.svg)

## Why this could be a solution

The aim is to get **the right information, into the right context, at the right time**:

| Question | Answer |
|---|---|
| What **leaves** a session's context? | The subjects it deals with, its intentions, its decisions, the followed files it changes |
| What **enters** the others'? | Only what concerns the subjects they talk about |
| **When?** | At the agent's next message or next action |

The idea comes from [Linda](https://blog.owulveryck.info/2017/02/03/linda-31yo-with-5-starving-philosophers....html), a coordination language from the 1980s. Participants do not send messages: they publish *tuples* in a shared space, and everyone finds there what concerns them. Nobody needs to know whom to warn, or to be present at the same time.

## How it works

![Animation. Alice talks about the launch with an agent; the classifier recognises the subject and a hook records it in the tuple space. Bob talks about the same subject: Bob's agent learns that Alice is working on it. Alice decides to ship in March; the classifier flags an announcement, Alice's agent writes it and the hook publishes it. At Bob's next message, the hook passes the decision to Bob's agent, which adjusts the schedule.](docs/assets/conversation.en.svg)

The work is split between what must be **certain** and what requires **understanding**:

| Step | Who | Deterministic? |
|---|---|---|
| Trigger each step at the right moment | A **hook** | Yes |
| Recognise the subject, spot a decision | The **classifier**: a small, fast model that chooses from a closed list | No, but measurable |
| Write the announcement in one sentence | The **agent**, through a form | No |
| Check the form, add session and time, publish | The **core** | Yes |
| Find whom to warn: same subject, exactly | The **space** and the core | Yes |
| Draw the consequences | The **agent** on the other side | No: that is semantics |

> **The LLM never writes a tuple.** It chooses from a list or fills in a form, and code does the rest.

For code, the classifier is not needed: a subject may have paths, and the file being edited is enough to recognise it. A hook then holds back the first edit until the agent has said what it is going to do.

Details are in [Determinism and semantics](docs/en/explanation/determinism-and-semantics.md).

## Architecture

![Hexagonal architecture. In the centre, the core holds the rules. On the left, what calls it: Claude Code hooks, MCP form, au-courant command. On the right, four ports and their adapters: the space, the classifier, the subject source and the session memory.](docs/assets/architecture.en.svg)

- **The core** (`core/`) holds the rules: subscribe, publish, warn, hold back. It knows nothing of Claude Code, Git or files.
- **Hooks** are the way in. Claude Code runs them at each step of a session; they translate the event for the core.
- **The space** keeps the tuples. It is an interface; a local file is provided to try things out.
- **The classifier** judges an exchange: which subjects is it about, and should it be announced? A small Claude model is provided, and any program can replace it.
- **The subject source** gives the list. It may change at any time: a file, subjects opened in the space, or a program that reads your tickets.

To plug in your own: [Plug in an adapter](docs/en/how-to/plug-in-an-adapter.md).

## Does it work?

**Two conversations, no code.** Bob prepares a schedule for 12 January. In another session, Alice postpones the release to 16 March. Bob then asks for the details of the last week.

| | Bob's agent plans for |
|---|---|
| Without au-courant (1 run) | A release on 12 January |
| With (3 runs out of 3) | A release on 16 March, explaining why |

**The classifier**, on 56 invented exchanges in French: 48 subjects found out of 51, one subject too many, 24 alerts all justified, one announcement missed. A call takes about 2 seconds.

This is encouraging, not conclusive: few runs, on cases built for the occasion. See [The first trials](docs/en/explanation/first-trial.md).

## Documentation

- **Learn**: [Getting started](docs/en/tutorial/getting-started.md)
- **Do**: [Install in a repository](docs/en/how-to/install-in-a-repository.md) · [Plug in an adapter](docs/en/how-to/plug-in-an-adapter.md)
- **Look up**: [Tuples, tools, hooks and configuration](docs/en/reference/reference.md)
- **Understand**: [Determinism and semantics](docs/en/explanation/determinism-and-semantics.md) · [The first trials](docs/en/explanation/first-trial.md)
