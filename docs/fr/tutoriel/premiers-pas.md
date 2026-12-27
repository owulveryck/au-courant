# Premiers pas

**Français** · [English](../../en/tutorial/getting-started.md) · [README](../../../README.fr.md)

Nous allons faire dialoguer deux sessions, Alice et Bob, sans lancer d'agent : nous jouerons nous-mêmes le rôle de Claude Code. Il faut Git et Go, sous Linux ou macOS.

## 1. Installer la commande

Depuis le dossier `au-courant` :

```
go install .
```

Si `au-courant` n'est pas trouvé, ajoutez `$(go env GOPATH)/bin` à votre `PATH`.

## 2. Créer un dépôt avec un sujet suivi

```sh
cd "$(mktemp -d)"
git init -q .
echo '{"subjects": [{"name": "auth", "paths": ["auth/"]}]}' > .au-courant.json
```

## 3. Jouer le rôle de Claude Code

À chaque étape d'une session, Claude Code lance `au-courant hook` et lui décrit l'événement en JSON. Cette fonction fait de même :

```sh
event() {  # session, événement, outil, arguments
  printf '{"session_id": "%s", "hook_event_name": "%s", "tool_name": "%s", "tool_input": %s, "cwd": "%s"}' \
    "$1" "$2" "$3" "$4" "$PWD" | au-courant hook
}
FILE="{\"file_path\": \"$PWD/auth/token.go\"}"
```

## 4. Éditer sans prévenir

```sh
event alice PreToolUse Edit "$FILE" || echo "édition retenue"
```

Le hook refuse et explique à l'agent quoi faire. Alice déclare donc son intention, puis recommence :

```sh
event alice PostToolUse mcp__au-courant__declare_intent '{"sujet": "auth", "pourquoi": "passer les jetons en JWT"}'
event alice PreToolUse Edit "$FILE" && echo "édition acceptée"
```

## 5. Une deuxième session arrive

```sh
event bob PostToolUse mcp__au-courant__declare_intent '{"sujet": "auth", "pourquoi": "écrire la page de connexion"}'
```

En réponse, Bob apprend aussitôt ce que fait Alice. Il n'a rien demandé : déclarer un sujet, c'est s'y abonner.

## 6. Prendre une décision

```sh
event alice PostToolUse mcp__au-courant__declare_decision '{"sujet": "auth", "decision": "Lookup est remplacé par Parse"}'
event bob PreToolUse Edit "$FILE" || echo "Bob doit d'abord lire la décision"
event bob PreToolUse Edit "$FILE" && echo "Bob continue"
```

La première édition de Bob est retenue : une décision est tombée entre-temps, et le hook la lui montre. La seconde passe. Bob n'attend pas Alice, il est seulement certain d'avoir lu.

## 7. Regarder l'espace

```sh
event alice PostToolUse Edit "$FILE"
event alice SessionEnd "" '{}'
au-courant ls
```

Il reste l'intention de Bob, la décision d'Alice et le fichier qu'elle a modifié. L'intention d'Alice a disparu avec sa session.

## Et ensuite

Pour essayer avec de vrais agents : [Installer dans un dépôt](../guides/installer-dans-un-depot.md).
