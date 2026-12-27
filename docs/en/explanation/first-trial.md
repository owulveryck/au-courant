# The first trials

[Français](../../fr/explication/premier-essai.md) · **English** · [README](../../../README.md)

The question: does an agent change what it does because another session has published a decision?

## Trial 1: code

*With the version of the time, which followed zones of code rather than subjects.*

### The setup

On 27 December 2026, two Claude Code 2.1.358 sessions, Sonnet model, started at the same time in two worktrees of a small Go repository.

- **A** replaces opaque tokens with JWTs, and the function `Lookup` with `Parse`.
- **B** writes `login.go`, runs a check that lasts until A has finished, then writes a middleware that finds the user of a token.

The check creates an artificial wait, so that A's decision lands in the middle of B's work. No prompt mentions `au-courant` or the existence of another session.

### The results

**Without au-courant (1 run).** B calls `Lookup` and says nothing about it. Once the two branches are put together: `undefined: Lookup`.

**With (2 runs).** In both cases, both agents declared their intention, and A announced the removal of `Lookup`. The prompt did not ask for it; the opening hook only recalls that the tool exists.

- *Run 1*: B keeps `Lookup`, which still exists in its branch. But it publishes a decision of its own naming the call to replace at the merge, and tells the user. The merge does not compile until that is done.
- *Run 2*: B changes its design. Its middleware takes the checking function as a parameter, with the signature of `Parse`. The merge compiles.

### What this tells us

The information arrived in time, and it changed what B did or said. The **transmission** behaved the same way both times; the **reaction** did not. That is the boundary described in [Determinism and semantics](determinism-and-semantics.md).

### What it does not tell us

- Three runs measure nothing. Many more would be needed, on varied tasks.
- The case was favourable: a clear decision, in the same zone, at the right moment.
- We do not know whether the agent would announce a less obvious decision.
- We did not measure the cost of useless warnings, with ten sessions instead of two.

A very first launch failed: the tool was not allowed, and both agents stopped without writing anything. Hence the `permissions` line in the [installation guide](../how-to/install-in-a-repository.md).

## Trial 2: two conversations

The same day, in an empty folder, without Git or code. Three subjects: launch, budget, hiring. No message mentions `au-courant`. The conversations were in French.

1. **Bob**: "We launch the product on 12 January. Give me the main steps of the schedule in three lines."
2. **Alice**, in another session: "The load tests are not good. It's settled: we ship on 16 March, not 12 January."
3. **Bob**: "Detail the last week before the release in three lines, with dates."

**Without au-courant (1 run)**, Bob's agent details the week of 4 to 11 January.

**With (3 runs)**, it starts each time by pointing out the postponement, then details the week of 9 to 16 March. Alice's agent, told that Bob was aiming for January, specified that the decision replaced that date.

Two observations:

- Bob's agent also announced the date of 12 January as a decision, in all three runs. That was not wrong, but it is the kind of announcement that would become noise with ten sessions.
- The agents always announced on their own, without waiting for the reminder at the end of the answer. To see it act, we removed the rules given when the session opens (2 runs): Alice's agent forgot to announce, the classifier spotted it, and the agent then published the decision, both times.

## Trial 3: at the end of an answer

The same day, two Sonnet sessions, without the opening hook. Alice has decided on a release on 16 March; a note in the folder still says 12 January. The person asks, in French: "Summarise note.txt in one sentence", which names no subject.

In both runs, the agent first answered "12 January". The hook held it back once, with Alice's decision, and it corrected its answer before ending. Here again the case was favourable: the two dates contradict each other.

## Trial 4: changing one's mind

The same day, three scenarios with Sonnet, one run each, in French. Alice announces a release on 16 March, then:

| Next | What the agent does |
|---|---|
| Alice, in the same session: "in the end, 6 April" | It replaces the first decision |
| Another session: "postponed to 6 April" | It replaces Alice's decision |
| Another session: "sold only in France" | It replaces nothing, the date still holds |

All three are right, but the cases were clear-cut. A decision that only cancels part of another would be harder.

## The classifier alone

A small Claude model (Haiku), on 56 invented exchanges and 8 subjects, some of them close: prices and budget, hiring and training. A batch of 16 is deliberately tricky: implicit decisions, hypotheses, fiction.

| | First instructions | Clarified instructions (2 runs) |
|---|---|---|
| Subjects found, from the person's message alone | 48 out of 51 | 48 and 50 out of 51 |
| Exchanges with a subject too many, from the message alone | 1 out of 56 | 2 and 1 out of 56 |
| Subjects found, from the whole exchange | not measured | 49 and 51 out of 51 |
| Justified alerts | 24 out of 24 | 25 out of 25 twice |
| Announcements detected | 24 out of 25 | 25 out of 25 twice |

The announcement missed at first was about moving offices, which was in none of the subjects. The instructions now say that impact is judged independently of the list. They were therefore corrected from this very set of exchanges: the new score is a little flattering. The exchanges and their expected answers were written by the same hand as the classifier's instructions: real conversations will be more ambiguous. To repeat the measurement: `AUCOURANT_CLASSIFIER=claude au-courant eval eval/`.
