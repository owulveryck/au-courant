# Configuration, hooks et tuples réservés

**Français** · [English](../../en/reference/configuration.md) · [README](../../../README.md)

## `.linda.json`

Placé à la racine du dépôt. Facultatif : sans lui, aucune zone n'est protégée.

| Champ | Rôle | Défaut |
|---|---|---|
| `remote` | Dépôt distant qui porte l'espace | `origin` |
| `lease` | Durée du bail sur une zone | `1h` |
| `zones` | Liste de `{"name", "paths"}` | vide |

Chaque chemin de `paths` est relatif à la racine :

- terminé par `/`, il couvre tout le dossier : `auth/` ;
- sinon, c'est un motif où `*` ne traverse pas les `/` : `db/*.sql`.

La première zone qui couvre un fichier l'emporte.

## Hooks

`linda hook <événement>` lit sur son entrée standard le JSON envoyé par Claude Code.

| Événement | Effet |
|---|---|
| `session-start` | Publie la session pour 24 h, puis affiche les tuples de l'équipe, que Claude Code ajoute au contexte |
| `pre-tool-use` | Prend la zone du fichier édité, ou renouvelle son bail |
| `session-end` | Retire la session et libère ses zones |

| Code | Sens |
|---|---|
| 0 | L'action continue |
| 1 | Problème signalé (réseau, configuration, jeton absent), l'action continue |
| 2 | Édition refusée : une autre session tient la zone |

L'espace n'est pas consulté tant qu'il reste à la session plus de la moitié de son bail.

## Tuples réservés

| Tuple | Sens |
|---|---|
| `("zone", nom)` | La zone a été initialisée |
| `("libre", zone)` | Personne n'édite la zone |
| `("tenu", zone, session, utilisateur)` | Une session tient la zone, jusqu'à la fin de son bail |
| `("session", id, utilisateur, branche)` | Une session est en cours |

`utilisateur` est la valeur de `git config user.name`. Tous les autres tuples sont libres.

## Stockage

| Où | Quoi |
|---|---|
| `refs/linda/t/<aléatoire>`, dépôt distant | Un tuple |
| `refs/linda/zone/<empreinte>`, dépôt distant | Une marque de zone |
| `.git/linda/<empreinte>.json`, local | Les baux connus d'une session |

Chaque ref pointe vers un blob JSON : `{"tuple": [...], "expires": "..."}`, où `expires` est facultatif.
