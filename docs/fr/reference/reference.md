# Tuples, outils, hooks et configuration

**Français** · [English](../../en/reference/reference.md) · [README](../../../README.md)

## Tuples

Tous ont la même forme : `(genre, session, branche, zone, texte, heure)`.

| Genre | Écrit par | Texte | Disparaît |
|---|---|---|---|
| `intention` | L'outil `declare_intent` | Ce que la session va faire | À la fin de la session |
| `décision` | L'outil `declare_decision` | Le choix annoncé | Jamais |
| `modif` | Le hook, après une édition | Le chemin du fichier | Jamais |

## Outils

| Outil | Champs |
|---|---|
| `declare_intent` | `zone`, `pourquoi` |
| `declare_decision` | `zone`, `decision` |

`zone` doit être une zone de `.linda.json`. Le texte fait de 1 à 300 caractères ; les retours à la ligne sont remplacés par des espaces. Tout autre champ est refusé.

L'outil valide seulement. C'est le hook `PostToolUse` qui publie.

## Hooks

`linda hook` lit l'événement sur son entrée standard.

| Événement | Effet |
|---|---|
| `SessionStart` | Rappelle les règles, montre les intentions et décisions des autres |
| `UserPromptSubmit` | Montre les nouveautés |
| `PreToolUse` | Retient l'édition si la zone n'a pas été déclarée, ou si une décision non lue vient d'arriver ; sinon, montre les nouveautés |
| `PostToolUse` | Publie une `modif` ou une déclaration, puis montre les nouveautés |
| `SessionEnd` | Retire les intentions de la session |

Les **nouveautés** sont les tuples des autres sessions, dans les zones que la session a déclarées, qu'elle n'a pas encore vus. Une première intention dans une zone montre aussi tout ce qui y a déjà été dit.

| Code de sortie | Sens |
|---|---|
| 0 | L'action continue |
| 1 | `linda` a un problème et le signale ; l'action continue |
| 2 | Édition retenue ; la raison est donnée à l'agent |

## Commandes

| Commande | Effet |
|---|---|
| `linda hook` | Traite un événement |
| `linda mcp` | Sert les outils |
| `linda ls` | Affiche tous les tuples |
| `linda ls décision '?' '?' auth '?' '?'` | Affiche les tuples qui correspondent |

Un motif a autant de champs que le tuple. `'?'` accepte toute valeur ; gardez les guillemets, le shell interprète le `?`.

## Configuration

`.linda.json`, à la racine du dépôt : `zones` est une liste de `{"name", "paths"}`. Un chemin terminé par `/` couvre un dossier entier. Sinon, c'est un motif où `*` ne traverse pas les `/`. La première zone qui couvre un fichier l'emporte. Sans zone, `linda` ne fait rien.

`LINDA_SPACE` : chemin du fichier de l'espace local. Par défaut, `.git/linda/space.jsonl`, commun à tous les worktrees du clone.
