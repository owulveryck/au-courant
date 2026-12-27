# How it works, and its limits

[Français](../../fr/explication/fonctionnement.md) · **English** · [README](../../../README.en.md)

## A tuple is a Git ref

A branch is a name that points to a commit. Here, a tuple is a name, under `refs/linda/`, that points to a small JSON file. These refs are not branches: an ordinary `git clone` or `git fetch` does not retrieve them.

## Why `in` is safe

To withdraw a tuple, `linda` asks the remote: "delete this ref, provided it still has this value". Git handles requests on the same ref one after the other. The first succeeds; the next ones fail, because the ref no longer exists, and those sessions look for another tuple.

## Why follow branches rather than lock files

A first version locked the zone during the edit. That was useless: with one branch or worktree per session, nobody overwrites anybody's file. The conflict is born at the **merge**, often after the session has ended, when the lock had already been given back.

What branches do badly is show. They hide work in progress until the PR. The `touche` tuple fixes that: it belongs to the branch, and stays as long as the branch is not finished.

## How is a branch forgotten?

A branch missing from the remote may be brand new or already deleted. So Linda records the moment it first sees the branch on the remote. After that, its absence means that it was deleted, and everything about it is removed.

Tidying up happens at the start and end of every session. A branch pushed then deleted between two of those moments is never seen: `linda done` removes it, or the `ttl` eventually does.

## Why a crash does not block a resource

With classic Linda, you would take `("libre", "release")`, then put down `("tenu", "release", ...)`. A crash between the two would make the resource disappear. Here, both changes go in a single atomic push. And if the crash comes later, the reservation expires.

## Why an outage does not block

If the remote is unreachable, the hook warns and lets the edit through. Linda helps people coordinate, it is not a security barrier.

## Limits

- **Warning is not preventing.** Two branches can still conflict if the agent or the human ignores the warning.
- **The warning comes with the first edit**, not before it: Claude Code attaches the hook's message to the result of the edit. Branches already known when the session opens are shown right at the start.
- **A zone is an approximation.** Two branches can touch the same zone without getting in each other's way, or clash across two different zones.
- **The shell is not followed.** A `sed` run by the agent does not go through the hook.
- **Deleted means finished.** Linda does not tell a merged branch from an abandoned one.
- **Clocks matter.** Leases compare the time of different machines, which must be roughly right.
- **No notifications.** `in` and `rd` poll the repository every 5 seconds.
- **Tuples are readable** by anyone who can read the repository. Put no secrets in them.
- **Tuples are text read by agents.** The hook presents them as data, not instructions, which reduces the risk of malicious instructions without removing it.
- **GitHub has not been tested**, nor has the behaviour with many tuples.
