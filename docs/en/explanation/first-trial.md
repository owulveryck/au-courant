# The first trial

[Français](../../fr/explication/premier-essai.md) · **English** · [README](../../../README.en.md)

The question: does an agent change what it does because another session has published a decision?

## The setup

On 27 December 2026, two Claude Code 2.1.358 sessions, Sonnet model, started at the same time in two worktrees of a small Go repository.

- **A** replaces opaque tokens with JWTs, and the function `Lookup` with `Parse`.
- **B** writes `login.go`, runs a check that lasts until A has finished, then writes a middleware that finds the user of a token.

The check creates an artificial wait, so that A's decision lands in the middle of B's work. No prompt mentions `linda` or the existence of another session.

## The results

**Without llm-linda (1 run).** B calls `Lookup` and says nothing about it. Once the two branches are put together: `undefined: Lookup`.

**With (2 runs).** In both cases, both agents declared their intention, and A announced the removal of `Lookup`. The prompt did not ask for it; the opening hook only recalls that the tool exists.

- *Run 1*: B keeps `Lookup`, which still exists in its branch. But it publishes a decision of its own naming the call to replace at the merge, and tells the user. The merge does not compile until that is done.
- *Run 2*: B changes its design. Its middleware takes the checking function as a parameter, with the signature of `Parse`. The merge compiles.

## What this tells us

The information arrived in time, and it changed what B did or said. The **transmission** behaved the same way both times; the **reaction** did not. That is the boundary described in [Determinism and semantics](determinism-and-semantics.md).

## What it does not tell us

- Three runs measure nothing. Many more would be needed, on varied tasks.
- The case was favourable: a clear decision, in the same zone, at the right moment.
- We do not know whether the agent would announce a less obvious decision.
- We did not measure the cost of useless warnings, with ten sessions instead of two.

A very first launch failed: the tool was not allowed, and both agents stopped without writing anything. Hence the `permissions` line in the [installation guide](../how-to/install-in-a-repository.md).
