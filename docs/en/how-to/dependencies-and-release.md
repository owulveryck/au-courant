# Track dependencies and prepare a release

[Français](../../fr/guides/dependances-et-release.md) · **English** · [README](../../../README.en.md)

Linda thinks in **branches**, because the branch exists before the PR. It does not read PRs or issues from GitHub yet.

## Declare a dependency

The branch `bob/login` needs `alice/token`. The reserved word `dépend` means "depends":

```sh
linda out dépend bob/login alice/token
```

When the agent edits a zone that another branch changes, the hook says so and recalls this command. Whether the dependency is real is for the agent, or for you, to judge.

## Declare the rest

These tuples are a convention, the tool does not impose them:

```sh
linda out issue 42 alice/token
linda out blocked 51 "waiting for the schema"
linda out -ttl 48h intent Alice "will change the auth API"
```

To have the agent do it, add an instruction to the repository's `CLAUDE.md`:

```markdown
- When you start an issue, publish `linda out issue <n> <branch>`.
- If your branch needs another one, publish `linda out dépend <your branch> <the other>`.
```

This is an instruction, not a guarantee: the agent can forget it or get it wrong.

## Ask the useful questions

```sh
linda ls dépend bob/login '?string'     # what must bob/login wait for?
linda ls dépend '?string' alice/token   # who is waiting for alice/token?
linda ls touche auth '?' '?' '?'        # which branches change auth?
linda ls issue 42 '?string'             # which branch handles issue 42?
```

A branch that waits for nothing can be merged first.

## After a merge

If the branch is deleted from the remote, there is nothing to do: the next time a session starts or ends, everything about it disappears, including dependencies on it. If you keep your branches, say so:

```sh
linda done alice/token
```

⚠️ A deleted branch is considered finished, **merged or not**. If you abandon a branch that another one depended on, tell those who were waiting for it.

## Decide on a release

```sh
linda ls dépend '?string' '?string'
linda ls blocked '?number' '?string'
```

Two empty lists mean that **nobody declared** an obstacle, not that there is none. The state of CI and PRs is checked in GitHub, and the scope remains the team's decision.

To have only one session publish at a time, see [Reserve a unique resource](reserve-a-resource.md).
