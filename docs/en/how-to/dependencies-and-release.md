# Track dependencies and prepare a release

[Français](../../fr/guides/dependances-et-release.md) · **English** · [README](../../../README.en.md)

Linda does not read GitHub yet: these tuples are put down by hand or by the agent. The names used here are a convention, the tool does not impose them. The team must simply agree on the same words, since they are compared exactly.

## Declare what you are doing

```sh
linda out pr 17 "for issue" 42
linda out pr 17 "depends on" 12
linda out blocked 51 "waiting for the schema"
linda out -ttl 48h intent Alice 42 "changes the auth API"
```

`-ttl` makes an intent disappear when nobody has renewed it.

New sessions see these tuples as soon as they start, thanks to the `SessionStart` hook.

## Have the agent do it

Add an instruction to the repository's `CLAUDE.md`:

```markdown
- Before starting an issue, read `linda ls`, then publish your intent:
  `linda out -ttl 48h intent <who> <issue> "<what you will change>"`.
- When you open a PR, publish `linda out pr <n> "for issue" <issue>`, and
  `linda out pr <n> "depends on" <other PR>` for each dependency.
```

This is an instruction, not a guarantee: the agent can forget it or get a dependency wrong.

## Ask the useful questions

```sh
linda ls pr 17 "depends on" '?number'   # what is PR 17 waiting for?
linda ls pr '?number' "depends on" 12   # who is waiting for PR 12?
linda ls pr '?number' "for issue" 42    # which PRs for issue 42?
linda ls blocked '?number' '?string'    # what is blocked?
```

## After a merge

PR 12 is merged: remove the dependencies that were waiting for it. `inp` takes one at a time.

```sh
while linda inp pr '?number' "depends on" 12; do :; done
```

## Decide on a release

Check that nothing is blocked and that no PR in scope is still waiting for another:

```sh
linda ls blocked '?number' '?string'
linda ls pr '?number' "depends on" '?number'
```

Two empty lists mean that **nobody declared** an obstacle, not that there is none. The state of CI and PRs is checked in GitHub, and the scope remains the team's decision.
