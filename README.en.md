# llm-linda

[Français](README.md) · **English**

A shared space where a team's working sessions, humans and agents alike, can see what the others are doing. It lives in your Git repository, with no server to install.

> Prototype. Tested against a local remote, not yet against GitHub or in a real Claude Code session. The command's messages and its reserved tuples are in French.

![Animation. Without llm-linda, Alice and Bob change auth/ at the same time and discover the conflict at the PR. With llm-linda, a hook refuses Bob's edit as long as Alice's session holds the zone.](docs/assets/principe.en.svg)

## The problem

In a team where everyone works with an agent, code moves fast, but **nobody sees the work in progress of the others**.

- **Sessions ignore each other.** One developer opens several, on the same topic or not. None of them knows the others exist, even when they belong to the same person.
- **The PR comes too late.** By the time it opens, the code is written. If two sessions changed the same thing, the conflict is already there.
- **Dependencies stay in people's heads.** Which PR is waiting for which? For which issue? The answer is scattered across descriptions, messages and conversations with an agent.
- **Releasing becomes an investigation.** To know whether you can ship, you have to piece all of this together by hand.

Asking people, or agents, to "remember to tell the others" is not enough: one omission makes the information wrong.

## Why this could be a solution

The idea comes from Linda, a coordination language from the 1980s. Participants do not send each other messages. They put cards, called *tuples*, on a shared table, and read or take the ones they care about.

| What is missing | What Linda brings |
|---|---|
| Seeing work in progress | Each session puts down a card; others read it, and nobody needs to know whom to tell |
| Not stepping on each other | Taking a card removes it from the table: only one session can have it |
| Keeping a trace | A card stays after the session that wrote it has ended |
| Not relying on anyone's memory | Hooks put down and take cards automatically |

Git is the table: the whole team already has access to it, and it can guarantee that a card is taken only once.

This is a hypothesis, not a certainty. It would be wrong if your conflicts come mostly from unclear priorities or disagreements: a tool will not settle those for you. See [Why Linda](docs/en/explanation/why-linda.md).

## The key idea: a deterministic mechanism, with meaning left to the agent

An agent understands, but it sometimes forgets an instruction. A program forgets nothing, but it does not understand. So each one gets the part it is good at.

**Hooks make coordination deterministic.** Claude Code runs them itself, at fixed moments. The agent can neither forget them nor decide to skip them.

| Hook | When | What it does in the space |
|---|---|---|
| `SessionStart` | The session opens | Announces the session, shows the agent what others are doing |
| `PreToolUse` | Before every edit | Takes the file's zone, or **refuses the edit** if another session holds it |
| `SessionEnd` | The session closes | Gives the zones back |

**Semantics stay with the agent.** In `("intent", "Alice", 42, "changes the auth API")`, the first fields are compared exactly, so that the card can be found reliably. The last one is free text, which `linda` carries without interpreting it. The agent is the one who understands that it is concerned.

```mermaid
flowchart LR
  A["Agent<br/>understands and judges"] -->|wants to edit| H["Hook<br/>runs every time"]
  H -->|takes the zone| L["linda<br/>compares exactly"]
  L -->|atomic withdrawal| G["Git repository<br/>a single winner"]
  H -.->|allowed, or refused with the reason| A
```

The rule fits in one sentence: **take by form, read by meaning.** Details are in [Determinism and semantics](docs/en/explanation/determinism-and-semantics.md).

## Where things stand

| Need | Status |
|---|---|
| See the sessions in progress | Automatic, by hook |
| Keep two sessions from editing the same zone | Automatic, by hook |
| Declare that one PR depends on another | By hand, or through an instruction to the agent |
| Know whether you can release | By hand, by reading the tuples |
| Read PRs and issues from GitHub | Not done |

## A glimpse

```sh
go install .

linda out pr 17 "depends on" 12          # put a card down
linda rd pr '?number' "depends on" 12    # read it
linda in pr '?number' "depends on" 12    # take it
```

## Documentation

- **Learn**: [Getting started](docs/en/tutorial/getting-started.md), two sessions coordinating in ten minutes.
- **Do**
  - [Install Linda in a team repository](docs/en/how-to/install-in-a-repository.md)
  - [Track dependencies and prepare a release](docs/en/how-to/dependencies-and-release.md)
  - [Unblock a zone](docs/en/how-to/unblock-a-zone.md)
- **Look up**
  - [Commands](docs/en/reference/commands.md)
  - [Configuration, hooks and reserved tuples](docs/en/reference/configuration.md)
- **Understand**
  - [Why Linda](docs/en/explanation/why-linda.md)
  - [Determinism and semantics](docs/en/explanation/determinism-and-semantics.md)
  - [How it works, and its limits](docs/en/explanation/how-it-works.md)
