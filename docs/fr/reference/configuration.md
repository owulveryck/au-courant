# Configuration, hooks et tuples réservés

**Français** · [English](../../en/reference/configuration.md) · [README](../../../README.md)

## `.linda.json`

Placé à la racine du dépôt. Facultatif : sans lui, aucune zone n'est suivie.

| Champ | Rôle | Défaut |
|---|---|---|
| `remote` | Dépôt distant qui porte l'espace | `origin` |
| `ttl` | Durée pendant laquelle une branche reste signalée sans nouvelle édition | `336h` (14 jours) |
| `refresh` | Délai avant qu'une session consulte à nouveau l'espace pour une zone | `10m` |
| `zones` | Liste de `{"name", "paths"}` | vide |

Chaque chemin de `paths` est relatif à la racine :

- terminé par `/`, il couvre tout le dossier : `auth/` ;
- sinon, c'est un motif où `*` ne traverse pas les `/` : `db/*.sql`.

La première zone qui couvre un fichier l'emporte.

## Hooks

`linda hook <événement>` lit sur son entrée standard le JSON envoyé par Claude Code.

| Événement | Effet |
|---|---|
| `session-start` | Publie la session pour 24 h, fait le ménage, puis affiche les tuples de l'équipe, que Claude Code ajoute au contexte |
| `pre-tool-use` | Si le fichier est dans une zone : signale que la branche la modifie, et informe l'agent des autres branches qui la modifient |
| `session-end` | Retire la session et fait le ménage ; les zones modifiées restent signalées |

Aucun hook ne bloque. Le code de sortie est 0, ou 1 si un problème est signalé (réseau, configuration) ; l'action continue dans les deux cas.

Une session n'est prévenue qu'une fois de chaque branche et de chaque autre session.

Rien n'est enregistré pour la branche par défaut du dépôt ni hors de toute branche.

## Tuples réservés

| Tuple | Sens |
|---|---|
| `("session", id, utilisateur, branche)` | Une session est en cours |
| `("touche", zone, branche, utilisateur, poussée)` | Une branche non mergée modifie la zone ; `poussée` devient `true` une fois la branche vue sur le dépôt distant |
| `("dépend", branche, autre)` | La branche se merge après l'autre |
| `("ressource", nom)` | La ressource a déjà été utilisée |
| `("libre", nom)` | Personne ne tient la ressource |
| `("tenu", nom, utilisateur, branche)` | La ressource est réservée, jusqu'à la fin du bail |

`utilisateur` est la valeur de `git config user.name`. Tous les autres tuples sont libres.

## Stockage

| Où | Quoi |
|---|---|
| `refs/linda/t/<aléatoire>`, dépôt distant | Un tuple |
| `refs/linda/touche/<empreinte>`, dépôt distant | Un tuple `touche` : un seul par zone et par branche |
| `refs/linda/ressource/<empreinte>`, dépôt distant | Un tuple `ressource` |
| `.git/linda/<empreinte>.json`, local | Ce qu'une session sait déjà |

Chaque ref pointe vers un blob JSON : `{"tuple": [...], "expires": "..."}`, où `expires` est facultatif.
