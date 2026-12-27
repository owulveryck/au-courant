# Why Linda

[Français](../../fr/explication/pourquoi-linda.md) · **English** · [README](../../../README.en.md)

## The real problem is what you cannot see

GitHub shows well what has been done: commits, PRs, closed issues. It shows poorly what is **being** done. As long as a developer handled one or two topics at a time, a chat was enough to fill that gap.

Agents change the scale. One person can run several sessions at once, each one makes decisions, and each one forgets everything outside its context. There is more work in progress, and fewer people who have it in mind.

## Cards rather than messages

To warn someone, you have to know whom to warn. But a session precisely does not know who is working on the same topic.

Linda turns the problem around. You address nobody: you put down a description of what you are doing, and those it concerns find it by its content. Writer and reader need neither to know each other nor to be present at the same time. A session opened tomorrow will read what is put down today.

## Taking, not only reading

A shared document would also let everyone read. But two sessions could read "auth is free" at the same instant and both start. `in` removes the tuple as it reads it: only one of the two gets it. Locks and task queues are built with this single operation.

## Hooks rather than instructions

An instruction in a prompt is followed often, not always. A hook runs every time. Hence this split:

- **to the hook**, what is mechanical: announcing the session, taking the zone, giving it back;
- **to the agent**, what takes judgement: "this PR depends on number 12".

The first is reliable. The second can be wrong, and no hook will change that. This split is detailed in [Determinism and semantics](determinism-and-semantics.md).

## Why not something else?

- **Comments in PRs**: everyone can read them, but you cannot take something exclusively there. They are a good view for humans, not a mechanism.
- **An orchestrator**: it would have to know everyone's work, which is precisely the information that is missing.
- **etcd or a database**: faster, with real notifications, but one more service to host. That was the choice of `go-linda`, in 2017.

## What this does not solve

Conflicting priorities, a design disagreement or a release scope nobody decided remain matters for the team.

## How to tell whether the idea is good

Try it for a few weeks on one repository. It is not worth its cost if:

- refused edits get in the way more often than they prevent a conflict;
- nobody, human or agent, reads the tuples of the others;
- declared dependencies are wrong too often.

## Further reading

- Carriero and Gelernter, [Linda in Context](https://worrydream.com/refs/Carriero_1989_-_Linda_in_Context.pdf), 1989.
- Abrahamsson et al., [Unprompted coordination through shared memory in LLM agents](https://arxiv.org/abs/2611.12412), 2026: agents coordinate through a shared store without being asked to.
