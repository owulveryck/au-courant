# Determinism and semantics

[Français](../../fr/explication/determinisme-et-semantique.md) · **English** · [README](../../../README.en.md)

An LLM understands what it reads, but you cannot count on it to do the same thing every time. A program always does the same thing, but it understands nothing. This project is about putting the boundary between the two in the right place.

## Why not let the LLM write the tuples?

With a `publish(...)` command and an instruction in the prompt, three things vary: **whether** it does it, **when** it does it, and **in what form**. One session would write `("auth", "I am changing the tokens")`, another `("info", "auth module: JWT")`. No pattern would find both.

## What is taken away from the LLM

**The form.** The agent fills in a form with two fields. The zone comes from a closed list, and an invalid declaration is rejected with the reason. Session, branch and time are added by code: the agent can neither forget them nor get its identity wrong.

**The moment.** The hook holds back the first edit in a zone until the declaration. The agent cannot forget it: without it, there is no moving on.

**The facts.** Changed files are recorded by the hook after each edit. The LLM is not consulted.

**The reading.** What is new is added to the context at the next action. The agent does not have to remember to look.

## What is left to it

- **Writing the "why".** Code checks that it exists, not that it is right.
- **Recognising a decision** that concerns others. No program can tell an internal detail from an interface change. This is the weakest link: a decision that is not announced stays invisible.
- **Drawing conclusions.** Adapt, carry on, or ask the user.

The `modif` tuples act as a safety net: even if the agent forgets to announce a decision, the others see which files moved.

## Find by form, understand by meaning

`("décision", "a1…", "jwt", "auth", "Lookup is replaced by Parse", "…")`: the kind and the zone are compared exactly, so that the tuple is certain to reach those who declared `auth`. The sentence is carried without being interpreted.

Semantic matching could find links between two different zones. But you could no longer say why a session was warned, or why it was not.

## My intention is my subscription

Declaring `auth` means "I am working on it", and therefore also "tell me what happens there". The agent has no subscriptions to manage, and receives nothing about zones that do not concern it.

## Holding back is not locking

An edit is held back in two cases: the agent has not said what it is doing, or it has not read a recent decision. In both cases, it gets going again **by itself**, at the next action. No session waits for another. With one branch per session, a lock would be useless: nobody overwrites anybody.

## Limits

- **You cannot interrupt an LLM.** A session hears the news at its next action. If it is idle, it hears it at the next message.
- **Two sessions can decide** opposite things at the same time. Each will see it afterwards, neither will have avoided it.
- **The shell escapes the hook.** A file written by a Bash command is neither held back nor reported.
- **After a crash, the intention stays** in the space, since `SessionEnd` did not happen.
- **A tuple is text read by an agent.** It is presented as information, not as an instruction, which reduces the risk of manipulation without removing it.
- **If `linda` breaks down**, work goes on without coordination.
