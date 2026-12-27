# Commandes

**Français** · [English](../../en/reference/commands.md) · [README](../../../README.md)

Toutes les commandes se lancent depuis le dépôt Git où travaille l'équipe.

| Commande | Effet | Attend |
|---|---|---|
| `linda out [-ttl durée] champ...` | Dépose un tuple | non |
| `linda rd [-timeout durée] motif...` | Affiche un tuple correspondant | oui |
| `linda in [-timeout durée] motif...` | Retire et affiche un tuple correspondant | oui |
| `linda rdp motif...` | Comme `rd` | non |
| `linda inp motif...` | Comme `in` | non |
| `linda ls [motif...]` | Affiche tous les tuples correspondants, ou tous | non |
| `linda init` | Crée le jeton de chaque nouvelle zone | non |
| `linda gc` | Supprime les tuples expirés, libère les zones au bail expiré | non |
| `linda hook événement` | Traite un hook, voir [Configuration](configuration.md) | non |

`eval`, la quatrième primitive de Linda, n'est pas implémentée.

## Options

- `-ttl` : durée de vie du tuple. Sans elle, il n'expire jamais.
- `-timeout` : attente maximale. Sans elle, `in` et `rd` attendent indéfiniment.
- Les durées s'écrivent `30s`, `15m`, `48h`.
- Les options se placent avant les champs. Si le premier champ commence par un tiret, séparez-le par `--`.

## Champs

| Écriture | Valeur |
|---|---|
| `17`, `3.5` | nombre |
| `true`, `false` | booléen |
| `auth` | texte |
| `'"17"'` | texte `17` |

## Motifs

| Écriture | Accepte |
|---|---|
| une valeur | la même valeur, du même type |
| `'?string'` | tout texte |
| `'?number'` | tout nombre |
| `'?bool'` | tout booléen |
| `'?'` | toute valeur |

Un motif ne correspond qu'à un tuple ayant le même nombre de champs. Si plusieurs tuples correspondent, le choix est arbitraire. `out` refuse les champs en `?`.

## Codes de sortie

| Code | Sens |
|---|---|
| 0 | Réussite ; pour `ls`, même si la liste est vide |
| 1 | Aucun tuple ne correspond, ou délai dépassé |
| 2 | Erreur |

`linda hook` a ses propres codes, décrits dans [Configuration](configuration.md).
