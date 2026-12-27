# Premiers pas

**Français** · [English](../../en/tutorial/getting-started.md) · [README](../../../README.md)

Nous allons faire travailler deux sessions sur le même dépôt et voir la seconde se faire arrêter avant le conflit. Tout se passe dans un dossier temporaire, sans toucher à GitHub. Il faut Git et Go.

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

## 5. Protéger une partie du code

Déclarons que le dossier `auth/` est une zone, et créons son jeton :

```sh
echo '{"zones": [{"name": "auth", "paths": ["auth/"]}]}' > .linda.json
linda init
```

## 6. Faire travailler deux sessions

En temps normal, Claude Code appelle les hooks. Ici, nous jouons son rôle avec une petite fonction :

```sh
editer() {
  printf '{"session_id": "%s", "cwd": "%s", "tool_input": {"file_path": "%s"}}' \
    "$1" "$PWD" "$PWD/$2" | linda hook pre-tool-use
}
editer session-1 auth/token.go && echo "session 1 : autorisée"
editer session-2 auth/login.go || echo "session 2 : refusée"
```

La première passe. La seconde est refusée, avec le nom de celui qui tient la zone. Regardez l'espace :

```sh
linda ls
```

Le tuple `("tenu", "auth", "session-1", "Alice")` dit qui travaille où.

## 7. Terminer la première session

```sh
printf '{"session_id": "session-1", "cwd": "%s"}' "$PWD" | linda hook session-end
editer session-2 auth/login.go && echo "session 2 : autorisée"
```

La zone est libérée, la session 2 peut travailler.

## Et ensuite

Pour l'utiliser avec de vraies sessions : [Installer Linda dans un dépôt d'équipe](../guides/installer-dans-un-depot.md).
