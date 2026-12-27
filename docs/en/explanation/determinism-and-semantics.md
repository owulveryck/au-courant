# Determinism and semantics

[Français](../../fr/explication/determinisme-et-semantique.md) · **English** · [README](../../../README.md)

An LLM understands what it reads, but you cannot count on it to do the same thing every time. A program always does the same thing, but it understands nothing. This project is about putting the boundary between the two in the right place.

## Why not let the LLM write the tuples?

With a `publish(...)` command and an instruction in the prompt, three things vary: **whether** it does it, **when** it does it, and **in what form**. One session would write `("auth", "I am changing the tokens")`, another `("info", "auth module: JWT")`. No pattern would find both.

## What is taken away from the LLM

**The form.** The agent fills in a short form. The subject comes from a closed list, and an invalid declaration is rejected with the reason. Session, branch and time are added by code: the agent can neither forget them nor get its identity wrong.

**The moment.** Hooks fire at each message, each edit and the end of each answer. The agent does not have to think about it.

**The facts.** Changed files are recorded by the hook, without consulting the LLM.

**The reading.** What is new is added to the context. The agent does not have to remember to look.

## Classifier and agent, two roles

Recognising what a conversation is about takes understanding, but not long thinking. That is the role of the **classifier**: a reaction, not a line of reasoning, what Daniel Kahneman calls "System 1". It answers two closed questions:

- *Which subjects of this list are being discussed?*
- *Has something just been settled that may change the work of others?*

The **agent** knows the conversation. It writes the sentence, or judges that there is nothing to announce. The classifier draws its attention, it does not speak for it.

This role does not require an LLM. A small model will do, but so will a **deterministic** computation: keywords, or a cosine similarity between the message and each subject's description. The boundary then moves: the same message always gives the same verdict. Deterministic does not mean right, though: a computation on words misses what is said differently, and hardly tells a decision from a hypothesis. The two are compared in [Plug in an adapter](../how-to/plug-in-an-adapter.md#which-one-to-choose).

Whatever it is, the classifier can be wrong, and that is a real difference from a file path. In return, its job is simple enough to be **measured**, with `au-courant eval`.

The two errors do not cost the same. Subscribing wrongly adds a little noise for one session. Announcing wrongly adds some for all of them. That is why subscribing is automatic, while announcing goes through the agent and, if you wish, through you.

## The list is closed, but it moves

At each call, the classifier chooses from a list, or answers "none". It never creates a subject: otherwise "launch", "release" and "going live" would end up meaning the same thing without ever meeting. People open subjects, or the source they have plugged in does.

## Find by form, understand by meaning

`("décision", "a1…", "", "launch", "The release moves to 16 March", "…")`: the subject is compared exactly, so that the tuple is certain to reach those who follow it. The sentence is carried without being interpreted.

So the judgement takes place only once, on the way in. After that, you can always say why a session was warned: it was talking about that subject.

## What no longer holds

Outdated information passed on with confidence is worse than none. Two cases are dealt with.

**A decision that replaces another.** The form asks each time which decisions are cancelled, by their reference. Code checks that they still hold, then only passes on the new one. Judging that one cancels the other is left to the agent: that is meaning. To help, the hook shows it, after the announcement, what still holds on the subject.

**A session that no longer answers.** After a crash, its intention stays. The others see it marked "inactive depuis 3 jours" (idle for 3 days). Nothing is erased: the person may only be away.

## Holding back is not locking

An edit is held back in two cases: the file depends on a subject for which the agent has not said what it is doing, or it has not read a recent decision. In both cases, it gets going again **by itself**, at the next action. No session waits for another. With one branch per session, a lock would be useless: nobody overwrites anybody.

## Limits

- **You cannot interrupt an LLM.** A session hears the news at its next action, or at the latest before it ends its answer: a decision it has not read holds it back once. If it is idle, it hears it at the next message.
- **A decision outside the list reaches nobody.** If the classifier spots it, the person is told and may open a subject; none ever opens by itself, and the decision still has to be announced.
- **A message too short to be understood alone**, like "yes, do it", only subscribes at the end of the answer, when the whole exchange is read again. Until then, the agent works without the news of the subject.
- **The middle of a very long text is not read** by the classifier: beyond 4,000 characters, it only gets the beginning and the end.
- **Each message waits for the classifier**, about 2 seconds with the one provided, and so does the end of the answer.
- **Two sessions can decide** opposite things at the same time. Each will see it afterwards, neither will have avoided it.
- **Between two machines, news takes time**: about ten seconds as a rule, if sharing is on. Whoever acts in the meantime does not know it yet.
- **The shell escapes the hook.** A file written by a Bash command is neither held back nor reported, and a file read with `cat` does not subscribe the session to its subject.
- **After a crash, the intention stays**, reported as idle after 30 minutes. A session busy with a very long command is reported in the same way.
- **A decision does not expire by itself.** If nobody announces that it no longer holds, it is still passed on, with its date.
- **Sharing trusts those who can write to the repository.** Nothing proves that a decision really comes from the session it names.
- **A tuple is text read by an agent.** It is presented as information, not as an instruction, which reduces the risk of manipulation without removing it.
- **If `au-courant` breaks down**, work goes on without coordination.
