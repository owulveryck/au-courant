# Getting started

[Français](../../fr/tutoriel/premiers-pas.md) · **English** · [README](../../../README.en.md)

We will have two sessions work on the same repository and see the second one learn, before the PR, what the first is doing. Everything happens in a temporary folder, without touching GitHub. You need Git and Go.

The command's messages are in French; this page explains what each one means.

## 1. Install the command

From the `llm-linda` folder:

```
go install .
```

`linda` should now answer and print its help. If not, add `$(go env GOPATH)/bin` to your `PATH`.

## 2. Create a team repository

A "remote" repository, and a working copy:

```sh
cd "$(mktemp -d)"
git init -q --bare team.git
git init -q alice
cd alice
git remote add origin ../team.git
git config user.name Alice
git config user.email alice@example.com
git checkout -q -b main
git commit -q --allow-empty -m "first commit"
git push -q origin main
```

## 3. Put down, read and take a tuple

```sh
linda out task "write the docs"
linda rd task '?string'
```

`linda` prints:

```
("task", "write the docs")
```

`'?string'` means "any text". The quotes are needed, because the shell gives `?` a meaning of its own.

Run `rd` again: the tuple is still there. Now take it, twice in a row:

```sh
linda inp task '?string'
linda inp task '?string' || echo "already taken"
```

The second time, nothing is left ("aucun tuple ne correspond": no tuple matches). That is the whole idea: what one has taken, another cannot take.

## 4. Wait for a tuple

`in` waits when there is nothing. Run it in the background, then put down what it is waiting for:

```sh
linda in -timeout 30s light green &
linda out light green
wait
```

A few seconds later, `("light", "green")` appears. The two commands coordinated without knowing each other.

## 5. Declare a zone

A zone is a part of the code you want to be warned about. Here, the `auth/` folder:

```sh
echo '{"zones": [{"name": "auth", "paths": ["auth/"]}]}' > .linda.json
```

## 6. Work on two branches

Normally, Claude Code calls the hooks. Here, we play its part with a small function. A first session edits `auth/` on the branch `alice/token`, then ends:

```sh
edit() {
  printf '{"session_id": "%s", "cwd": "%s", "tool_input": {"file_path": "%s"}}' \
    "$1" "$PWD" "$PWD/$2" | linda hook pre-tool-use
}
git checkout -q -b alice/token
edit session-1 auth/token.go
printf '{"session_id": "session-1", "cwd": "%s"}' "$PWD" | linda hook session-end
```

The session is over, but the branch is not merged. The space remembers it:

```sh
linda ls
```

The tuple `("touche", "auth", "alice/token", "Alice", false)` reads: the branch `alice/token` changes (`touche`) `auth`. `false` means that it has not been pushed yet.

A second session starts from `main`, on another branch, and edits the same folder:

```sh
git checkout -q -b bob/login main
edit session-2 auth/login.go
```

The edit is not blocked. But the hook sends the agent a message, in French, saying that `alice/token`, which is not merged, also changes `auth`. Without it, you would have found out at the PR.

## 7. Declare the dependency, then merge

The second branch needs the first one. Declare it (`dépend` means "depends"):

```sh
linda out dépend bob/login alice/token
linda ls dépend bob/login '?string'
```

So `alice/token` must be merged first. Once that is done:

```sh
linda done alice/token
linda ls
```

Nothing about `alice/token` is left: `bob/login` is free to move on.

## What next

To use it with real sessions: [Install Linda in a team repository](../how-to/install-in-a-repository.md).
