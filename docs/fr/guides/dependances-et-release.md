# Suivre les dépendances et préparer une release

**Français** · [English](../../en/how-to/dependencies-and-release.md) · [README](../../../README.md)

Linda ne lit pas encore GitHub : ces tuples sont posés à la main ou par l'agent. Les noms utilisés ici sont une convention, l'outil ne les impose pas.

## Déclarer ce qu'on fait

```sh
linda out pr 17 "pour l'issue" 42
linda out pr 17 "dépend de" 12
linda out bloqué 51 "attend le schéma"
linda out -ttl 48h intention Alice 42 "modifie l'API auth"
```

`-ttl` fait disparaître une intention que personne n'a renouvelée.

Les nouvelles sessions voient ces tuples dès leur démarrage, grâce au hook `SessionStart`.

## Le faire faire par l'agent

Ajoutez une consigne au `CLAUDE.md` du dépôt :

```markdown
- Avant de commencer une issue, lis `linda ls`, puis publie ton intention :
  `linda out -ttl 48h intention <qui> <issue> "<ce que tu vas modifier>"`.
- Quand tu ouvres une PR, publie `linda out pr <n> "pour l'issue" <issue>`, et
  `linda out pr <n> "dépend de" <autre PR>` pour chaque dépendance.
```

C'est une consigne, pas une garantie : l'agent peut l'oublier ou se tromper de dépendance.

## Poser les questions utiles

```sh
linda ls pr 17 "dépend de" '?number'     # qu'attend la PR 17 ?
linda ls pr '?number' "dépend de" 12     # qui attend la PR 12 ?
linda ls pr '?number' "pour l'issue" 42  # quelles PR pour l'issue 42 ?
linda ls bloqué '?number' '?string'      # qu'est-ce qui est bloqué ?
```

## Après un merge

La PR 12 est mergée : retirez les dépendances qui l'attendaient. `inp` en retire une à la fois.

```sh
while linda inp pr '?number' "dépend de" 12; do :; done
```

## Décider d'une release

Vérifiez que rien ne bloque et qu'aucune PR du périmètre n'attend encore une autre :

```sh
linda ls bloqué '?number' '?string'
linda ls pr '?number' "dépend de" '?number'
```

Deux listes vides veulent dire que **personne n'a déclaré** d'obstacle, pas qu'il n'y en a aucun. L'état de la CI et des PR se vérifie dans GitHub, et le périmètre reste une décision de l'équipe.
