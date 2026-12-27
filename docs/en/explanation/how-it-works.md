# How it works, and its limits

[Français](../../fr/explication/fonctionnement.md) · **English** · [README](../../../README.en.md)

## A tuple is a Git ref

A branch is a name that points to a commit. Here, a tuple is a name, under `refs/linda/`, that points to a small JSON file. These refs are not branches: an ordinary `git clone` or `git fetch` does not retrieve them.

## Why `in` is safe

To withdraw a tuple, `linda` asks the remote: "delete this ref, provided it still has this value". Git handles requests on the same ref one after the other. The first succeeds; the next ones fail, because the ref no longer exists, and those sessions look for another tuple.

## Why a crash does not lose a zone

With classic Linda, you would take `("libre", "auth")`, then put down `("tenu", "auth", ...)`. A crash between the two would make the zone disappear. Here, both changes go in a single atomic push: either both happen, or neither does.

A crash *during* the work leaves the zone held. That is what the lease is for: once it has run out, another session can take the zone over.

## Why the space is not queried on every edit

Each query goes over the network. So a session trusts its lease as long as more than half of it is left. The downside is that if someone frees its zone by force, it does not notice right away.

## Why an outage does not block

If the remote is unreachable, the hook warns and lets the edit through. An occasional conflict costs less than a team at a standstill. The lock is a coordination aid, not a security barrier.

## Limits

- **The shell bypasses the lock.** Only the editing tools go through the hook, not a `sed` run by the agent.
- **The lock covers editing, not merging.** The zone is given back at the end of the session, even if the PR is not merged. Another session can then start from a branch without those changes.
- **Clocks matter.** Leases compare the time of different machines, which must be roughly right.
- **No notifications.** `in` and `rd` poll the repository every 5 seconds.
- **Tuples are readable** by anyone who can read the repository. Put no secrets in them.
- **Tuples are text read by agents.** The hook presents them as data, not instructions, which reduces the risk of malicious instructions without removing it.
- **GitHub has not been tested**, nor has the behaviour with many tuples.
