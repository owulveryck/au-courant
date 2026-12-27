# Getting started

[Français](../../fr/tutoriel/premiers-pas.md) · **English** · [README](../../../README.en.md)

We will have two sessions work on the same repository and see the second one stopped before the conflict. Everything happens in a temporary folder, without touching GitHub. You need Git and Go.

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

## 5. Protect a part of the code

Let us declare that the `auth/` folder is a zone, and create its token:

```sh
echo '{"zones": [{"name": "auth", "paths": ["auth/"]}]}' > .linda.json
linda init
```

## 6. Have two sessions work

Normally, Claude Code calls the hooks. Here, we play its part with a small function:

```sh
edit() {
  printf '{"session_id": "%s", "cwd": "%s", "tool_input": {"file_path": "%s"}}' \
    "$1" "$PWD" "$PWD/$2" | linda hook pre-tool-use
}
edit session-1 auth/token.go && echo "session 1: allowed"
edit session-2 auth/login.go || echo "session 2: refused"
```

The first goes through. The second is refused ("Édition refusée"), with the name of whoever holds the zone. Look at the space:

```sh
linda ls
```

The tuple `("tenu", "auth", "session-1", "Alice")` says who is working where: `tenu` means "held".

## 7. End the first session

```sh
printf '{"session_id": "session-1", "cwd": "%s"}' "$PWD" | linda hook session-end
edit session-2 auth/login.go && echo "session 2: allowed"
```

The zone is free, session 2 can work.

## What next

To use it with real sessions: [Install Linda in a team repository](../how-to/install-in-a-repository.md).
