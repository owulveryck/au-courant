# Installer Linda dans un dépôt d'équipe

**Français** · [English](../../en/how-to/install-in-a-repository.md) · [README](../../../README.md)

Chaque membre doit avoir la commande `linda` dans son `PATH` et le droit de pousser sur le dépôt.

> Commencez par un dépôt de test privé. Les tuples contiennent des noms d'utilisateur et de branche, lisibles par toute personne qui peut lire le dépôt.

## 1. Choisir les zones

À la racine du dépôt, créez `.linda.json` :

```json
{
  "zones": [
    {"name": "auth", "paths": ["auth/"]},
    {"name": "schema", "paths": ["db/*.sql"]}
  ]
}
```

Déclarez les parties où un changement en gêne souvent un autre. Des zones trop larges produiraient des avertissements que plus personne ne lit.

## 2. Supprimer les branches après le merge

Dans les réglages GitHub du dépôt, activez la suppression automatique des branches mergées. C'est ce signal qui permet à Linda d'oublier une branche terminée. Sinon, il faudra lancer `linda done <branche>` après chaque merge.

## 3. Brancher les hooks

Dans `.claude/settings.json` :

```json
{
  "hooks": {
    "SessionStart": [
      {"hooks": [{"type": "command", "command": "linda hook session-start", "timeout": 20}]}
    ],
    "PreToolUse": [
      {"matcher": "Edit|Write|NotebookEdit",
       "hooks": [{"type": "command", "command": "linda hook pre-tool-use", "timeout": 20}]}
    ],
    "SessionEnd": [
      {"hooks": [{"type": "command", "command": "linda hook session-end", "timeout": 20}]}
    ]
  }
}
```

Gardez le `timeout` de `SessionEnd` : par défaut, Claude Code n'accorde que 1,5 seconde à ce hook.

## 4. Partager

Commitez `.linda.json` et `.claude/settings.json`.

## 5. Vérifier

Ouvrez une session, puis lancez `linda ls` dans un terminal. Un tuple `("session", ...)` doit apparaître.

## Désinstaller

Retirez les hooks de `.claude/settings.json`, puis supprimez tous les tuples. **Cette commande efface l'espace pour toute l'équipe :**

```sh
git ls-remote origin 'refs/linda/*' | cut -f2 | xargs git push origin --delete
```
