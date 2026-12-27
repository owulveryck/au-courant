# llm-linda

[Français](README.md) · **English**

A shared space where a team's working sessions, humans and agents alike, can see what the others are doing. It lives in your Git repository, with no server to install.

> Prototype. Tested against a local remote, not yet against GitHub or in a real Claude Code session. The command's messages and its reserved tuples are in French.

![Animation. Without llm-linda, Alice and Bob change auth/ on two branches and discover the conflict at the PR. With llm-linda, a hook warns Bob's agent, which starts from Alice's branch and declares the dependency.](docs/assets/principe.en.svg)

## The problem

In a team where everyone works with an agent, code moves fast, but **nobody sees the work in progress of the others**.

- **Sessions ignore each other.** One developer opens several, on the same topic or not. None of them knows the others exist, even when they belong to the same person.
- **Branches hide work in progress.** Branches and worktrees keep people from overwriting each other, but they delay discovery: it is at the PR, once the code is written, that you learn two branches were changing the same thing.
- **Dependencies stay in people's heads.** Which PR is waiting for which? For which issue? The answer is scattered across descriptions, messages and conversations with an agent.
- **Releasing becomes an investigation.** To know whether you can ship, you have to piece all of this together by hand.

Asking people, or agents, to "remember to tell the others" is not enough: one omission makes the information wrong.

## Why this could be a solution

The idea comes from Linda, a coordination language from the 1980s. Participants do not send each other messages. They put cards, called *tuples*, on a shared table, and read or take the ones they care about.

| What is missing | What Linda brings |
|---|---|
| Seeing work in progress | Each session puts down a card; others read it, and nobody needs to know whom to tell |
| Sharing what is unique (issue, environment, release) | Taking a card removes it from the table: only one session can have it |
| Keeping a trace | A card stays after the session has ended, until the branch is finished |
| Not relying on anyone's memory | Hooks put down and take cards automatically |

Git is the table: the whole team already has access to it, and it can guarantee that a card is taken only once.

Linda does not replace branches: it shows what they hide. It does not prevent merge conflicts, it announces them earlier.

This is a hypothesis, not a certainty. It would be wrong if your conflicts come mostly from unclear priorities or disagreements: a tool will not settle those for you. See [Why Linda](docs/en/explanation/why-linda.md).

## The key idea: a deterministic mechanism, with meaning left to the agent

An agent understands, but it sometimes forgets an instruction. A program forgets nothing, but it does not understand. So each one gets the part it is good at.

**Hooks make coordination deterministic.** Claude Code runs them itself, at fixed moments. The agent can neither forget them nor decide to skip them.

| Hook | When | What it does in the space |
|---|---|---|
| `SessionStart` | The session opens | Announces the session, shows the agent what others are doing |
| `PreToolUse` | On an edit in a followed zone | Records that the branch changes the zone, and **warns the agent** if another unmerged branch changes it too |
| `SessionEnd` | The session closes | Withdraws the session, forgets finished branches |

**Semantics stay with the agent.** The hook establishes a fact: "the branch `alice/token` also changes `auth`". The agent judges what that implies: start from that branch, declare a dependency, or carry on because the two pieces of work are independent. Likewise, `linda` compares fields exactly, and carries free text without interpreting it.

```mermaid
flowchart LR
  A["Agent<br/>understands and judges"] -->|edits auth/| H["Hook<br/>runs every time"]
  H -->|"the branch touches auth"| G["Tuple space<br/>in the Git repository"]
  G -->|other branches on auth| H
  H -.->|warns, without blocking| A
  A -->|declares a dependency| G
```

The rule fits in one sentence: **take by form, read by meaning.** Details are in [Determinism and semantics](docs/en/explanation/determinism-and-semantics.md).

## Where things stand

| Need | Status |
|---|---|
| See the sessions in progress | Automatic, by hook |
| Know that another branch changes the same zone | Automatic, by hook |
| Declare that one branch depends on another | By the agent, reminded of the command by the hook, or by hand |
| Reserve a unique resource | `linda lock` command |
| Know whether you can release | By hand, by reading the tuples |
| Read PRs and issues from GitHub | Not done |

## A glimpse

```sh
go install .

linda ls touche auth '?' '?' '?'             # which branches change auth?
linda out dépend bob/login alice/token       # this branch is merged after the other
linda lock release                           # only one release at a time
```

## Documentation

- **Learn**: [Getting started](docs/en/tutorial/getting-started.md), two branches that find out about each other before the PR.
- **Do**
  - [Install Linda in a team repository](docs/en/how-to/install-in-a-repository.md)
  - [Track dependencies and prepare a release](docs/en/how-to/dependencies-and-release.md)
  - [Reserve a unique resource](docs/en/how-to/reserve-a-resource.md)
- **Look up**
  - [Commands](docs/en/reference/commands.md)
  - [Configuration, hooks and reserved tuples](docs/en/reference/configuration.md)
- **Understand**
  - [Why Linda](docs/en/explanation/why-linda.md)
  - [Determinism and semantics](docs/en/explanation/determinism-and-semantics.md)
  - [How it works, and its limits](docs/en/explanation/how-it-works.md)
