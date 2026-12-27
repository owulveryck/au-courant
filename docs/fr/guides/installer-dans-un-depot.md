# Installer dans un dépôt ou un dossier

**Français** · [English](../../en/how-to/install-in-a-repository.md) · [README](../../../README.fr.md)

La commande `au-courant` doit être dans le `PATH`. L'espace fourni relie les sessions d'**une seule machine**. Pour une équipe, il faut [brancher un autre espace](brancher-un-adaptateur.md).

Un dépôt Git convient, mais n'est pas nécessaire : tout dossier avec un fichier `.au-courant.json` suffit, y compris pour ses sous-dossiers.

## 1. Choisir les sujets

Dans `.au-courant.json`, à la racine :

```json
{
  "subjects": [
    {"name": "lancement", "description": "date et périmètre de la mise sur le marché"},
    {"name": "auth", "description": "connexion et jetons", "paths": ["auth/"]}
  ]
}
```

- La **description** sert au classifieur : une phrase qui distingue ce sujet des autres.
- Les **chemins** (`paths`) sont facultatifs. Un sujet qui en a est aussi reconnu par les fichiers édités, et demande une déclaration avant la première édition. Lire un de ces fichiers suffit à suivre le sujet, sans rien déclarer.
- Les **dépendances** (`follows`) sont facultatives : avec `"follows": ["auth"]`, qui travaille sur ce sujet apprend aussi ce qui se décide sur `auth`. Utile quand un code en utilise un autre.

Pour ouvrir ou fermer un sujet en cours de route, sans toucher au fichier :

```sh
au-courant subject open salon "participation au salon de juin"
au-courant subject close salon
```

## 2. Déclarer l'outil

Dans `.mcp.json` :

```json
{"mcpServers": {"au-courant": {"command": "au-courant", "args": ["mcp"]}}}
```

Le nom `au-courant` est obligatoire : le hook reconnaît l'outil grâce à lui.

## 3. Brancher les hooks

Dans `.claude/settings.json` :

```json
{
  "env": {"AUCOURANT_CLASSIFIER": "claude"},
  "permissions": {"allow": ["mcp__au-courant__declare_intent"]},
  "hooks": {
    "SessionStart":     [{"hooks": [{"type": "command", "command": "au-courant hook", "timeout": 15}]}],
    "UserPromptSubmit": [{"hooks": [{"type": "command", "command": "au-courant hook", "timeout": 15}]}],
    "PreToolUse":       [{"matcher": "Edit|Write|NotebookEdit",
                          "hooks": [{"type": "command", "command": "au-courant hook", "timeout": 15}]}],
    "PostToolUse":      [{"hooks": [{"type": "command", "command": "au-courant hook", "timeout": 15}]}],
    "Stop":             [{"hooks": [{"type": "command", "command": "au-courant hook", "timeout": 15}]}],
    "SessionEnd":       [{"hooks": [{"type": "command", "command": "au-courant hook", "timeout": 15}]}]
  }
}
```

- **Uniquement du code ?** Retirez `AUCOURANT_CLASSIFIER`. Seuls les sujets avec des chemins seront reconnus, sans appel à un modèle.
- **Relire avant de publier.** Avec ces réglages, Claude Code vous montre chaque annonce de décision et attend votre accord. Pour vous en passer, autorisez `mcp__au-courant` en entier. C'est nécessaire pour une session sans interaction.

## 4. Vérifier

Ouvrez Claude Code dans le dossier, acceptez de lui faire confiance et d'utiliser le serveur `au-courant`, puis parlez d'un sujet. Dans un terminal :

```sh
au-courant ls
```

Un `abonnement` doit apparaître.

## Avec GitHub Copilot CLI

Copilot CLI lit lui-même `.claude/settings.json` et `.mcp.json`, une fois le dossier déclaré de confiance : la même installation sert aux deux agents, qui partagent alors le même espace. `au-courant hook` reconnaît tout seul lequel l'appelle. Essayé avec la version 1.0.129.

- **Le classifieur** : Copilot ignore le bloc `env` de ce fichier. Définissez `AUCOURANT_CLASSIFIER` dans votre shell. La valeur `claude` demande que Claude Code soit installé et connecté ; sinon, donnez [votre propre commande](brancher-un-adaptateur.md#un-classifieur).
- **L'autorisation** : lancez `copilot --allow-tool au-courant` pour que l'agent annonce sans demander à chaque fois.
- **En fin de réponse**, le message du hook apparaît dans la conversation comme si vous l'aviez tapé, précédé de `[au-courant]`.

N'ajoutez pas les mêmes hooks dans `.github/hooks/` : ils seraient lancés deux fois.

## Ce qui part vers le classifieur

À chaque message, le texte que vous écrivez, puis la réponse de l'agent, sont envoyés au classifieur (4 000 caractères au plus pour chacun : d'un texte plus long, seulement le début et la fin). Avec `claude`, ils vont au même fournisseur que la session. Avec un programme externe, c'est à vous de savoir où il les envoie. Dans l'espace, seuls entrent le sujet et les phrases déclarées.

## Plusieurs copies du dépôt

Les worktrees d'un même clone partagent l'espace. Pour relier plusieurs clones ou dossiers de la même machine, donnez-leur le même fichier avec `AUCOURANT_SPACE`.

## Repartir de zéro

L'espace est le fichier `.git/au-courant/space.jsonl`, ou `.au-courant/space.jsonl` hors de Git. Le supprimer efface tout ce que les sessions se sont dit. Fermez-les avant.
