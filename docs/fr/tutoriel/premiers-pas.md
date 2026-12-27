# Premiers pas

**Français** · [English](../../en/tutorial/getting-started.md) · [README](../../../README.md)

Nous allons faire travailler deux sessions sur le même dépôt et voir la seconde apprendre, avant la PR, ce que fait la première. Tout se passe dans un dossier temporaire, sans toucher à GitHub. Il faut Git et Go.

## 1. Installer la commande

Depuis le dossier `llm-linda` :

```
go install .
```

`linda` doit maintenant répondre et afficher son aide. Sinon, ajoutez `$(go env GOPATH)/bin` à votre `PATH`.

## 2. Créer un dépôt d'équipe

Un dépôt « distant », et une copie de travail :

```sh
cd "$(mktemp -d)"
git init -q --bare equipe.git
git init -q alice
cd alice
git remote add origin ../equipe.git
git config user.name Alice
git config user.email alice@example.com
git checkout -q -b main
git commit -q --allow-empty -m "premier commit"
git push -q origin main
```

## 3. Poser, lire et prendre un tuple

```sh
linda out tâche "écrire la doc"
linda rd tâche '?string'
```

`linda` affiche :

```
("tâche", "écrire la doc")
```

`'?string'` veut dire « n'importe quel texte ». Les guillemets sont nécessaires, car le shell donne un sens au `?`.

Relancez `rd` : le tuple est toujours là. Maintenant, prenez-le, deux fois de suite :

```sh
linda inp tâche '?string'
linda inp tâche '?string' || echo "déjà pris"
```

La seconde fois, il n'y a plus rien. C'est toute l'idée : ce qui est pris par l'un ne peut pas l'être par l'autre.

## 4. Attendre un tuple

`in` attend quand il n'y a rien. Lancez-le en arrière-plan, puis posez ce qu'il attend :

```sh
linda in -timeout 30s feu vert &
linda out feu vert
wait
```

Quelques secondes plus tard, `("feu", "vert")` s'affiche. Les deux commandes se sont coordonnées sans se connaître.

## 5. Déclarer une zone

Une zone est une partie du code sur laquelle on veut être prévenu. Ici, le dossier `auth/` :

```sh
echo '{"zones": [{"name": "auth", "paths": ["auth/"]}]}' > .linda.json
```

## 6. Travailler sur deux branches

En temps normal, Claude Code appelle les hooks. Ici, nous jouons son rôle avec une petite fonction. Une première session édite `auth/` sur la branche `alice/token`, puis se termine :

```sh
editer() {
  printf '{"session_id": "%s", "cwd": "%s", "tool_input": {"file_path": "%s"}}' \
    "$1" "$PWD" "$PWD/$2" | linda hook pre-tool-use
}
git checkout -q -b alice/token
editer session-1 auth/token.go
printf '{"session_id": "session-1", "cwd": "%s"}' "$PWD" | linda hook session-end
```

La session est finie, mais la branche n'est pas mergée. L'espace s'en souvient :

```sh
linda ls
```

Le tuple `("touche", "auth", "alice/token", "Alice", false)` se lit : la branche `alice/token` modifie `auth`. `false` veut dire qu'elle n'a pas encore été poussée.

Une seconde session part de `main`, sur une autre branche, et édite le même dossier :

```sh
git checkout -q -b bob/login main
editer session-2 auth/login.go
```

L'édition n'est pas bloquée. Mais le hook renvoie à l'agent un message qui dit que `alice/token`, non mergée, modifie aussi `auth`. Sans lui, on l'aurait découvert à la PR.

## 7. Déclarer la dépendance, puis merger

La seconde branche a besoin de la première. On le déclare :

```sh
linda out dépend bob/login alice/token
linda ls dépend bob/login '?string'
```

Il faudra donc merger `alice/token` d'abord. Une fois que c'est fait :

```sh
linda done alice/token
linda ls
```

Plus rien ne concerne `alice/token` : `bob/login` est libre d'avancer.

## Et ensuite

Pour l'utiliser avec de vraies sessions : [Installer Linda dans un dépôt d'équipe](../guides/installer-dans-un-depot.md).
