# Installer dans un dépôt

**Français** · [English](../../en/how-to/install-in-a-repository.md) · [README](../../../README.md)

La commande `linda` doit être dans le `PATH`. L'espace fourni est un fichier local : il relie les sessions d'**une seule machine**. Pour une équipe, il faut [écrire un backend](ecrire-un-backend.md).

## 1. Choisir les zones

Dans `.linda.json`, à la racine :

```json
{
  "zones": [
    {"name": "auth", "paths": ["auth/"]},
    {"name": "schema", "paths": ["db/*.sql"]}
  ]
}
```

Prenez les parties du code où une décision en touche souvent une autre. Hors des zones, rien n'est suivi ni retenu.

## 2. Déclarer l'outil

Dans `.mcp.json` :

```json
{"mcpServers": {"linda": {"command": "linda", "args": ["mcp"]}}}
```

Le nom `linda` est obligatoire : le hook reconnaît l'outil grâce à lui.

## 3. Brancher les hooks

Dans `.claude/settings.json` :

```json
{
  "permissions": {"allow": ["mcp__linda"]},
  "hooks": {
    "SessionStart":     [{"hooks": [{"type": "command", "command": "linda hook", "timeout": 10}]}],
    "UserPromptSubmit": [{"hooks": [{"type": "command", "command": "linda hook", "timeout": 10}]}],
    "PreToolUse":       [{"matcher": "Edit|Write|NotebookEdit",
                          "hooks": [{"type": "command", "command": "linda hook", "timeout": 10}]}],
    "PostToolUse":      [{"hooks": [{"type": "command", "command": "linda hook", "timeout": 10}]}],
    "SessionEnd":       [{"hooks": [{"type": "command", "command": "linda hook", "timeout": 10}]}]
  }
}
```

La ligne `permissions` compte : sans elle, l'agent doit demander l'autorisation de se déclarer, et une session sans interaction s'arrête là.

## 4. Vérifier

Ouvrez Claude Code dans le dépôt, acceptez de faire confiance au dossier et d'utiliser le serveur `linda`, puis demandez une modification dans une zone. Dans un terminal :

```sh
linda ls
```

Une `intention`, puis une `modif`, doivent apparaître.

## Plusieurs copies du dépôt

Les worktrees d'un même clone partagent l'espace. Pour relier plusieurs clones de la même machine, donnez-leur le même fichier avec la variable d'environnement `LINDA_SPACE`.

## Repartir de zéro

L'espace est le fichier `.git/linda/space.jsonl`. Le supprimer efface tout ce que les sessions se sont dit. Fermez-les avant.
