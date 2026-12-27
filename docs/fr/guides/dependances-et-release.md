# Suivre les dépendances et préparer une release

**Français** · [English](../../en/how-to/dependencies-and-release.md) · [README](../../../README.md)

Linda raisonne en **branches**, car la branche existe avant la PR. Il ne lit pas encore les PR ni les issues de GitHub.

## Déclarer une dépendance

La branche `bob/login` a besoin de `alice/token` :

```sh
linda out dépend bob/login alice/token
```

Quand l'agent édite une zone qu'une autre branche modifie, le hook le lui signale et rappelle cette commande. À lui, ou à vous, de juger si la dépendance est réelle.

## Déclarer le reste

Ces tuples-là sont une convention, l'outil ne les impose pas :

```sh
linda out issue 42 alice/token
linda out bloqué 51 "attend le schéma"
linda out -ttl 48h intention Alice "va modifier l'API auth"
```

Pour que l'agent le fasse, ajoutez une consigne au `CLAUDE.md` du dépôt :

```markdown
- Quand tu commences une issue, publie `linda out issue <n> <branche>`.
- Si ta branche a besoin d'une autre, publie `linda out dépend <ta branche> <l'autre>`.
```

C'est une consigne, pas une garantie : l'agent peut l'oublier ou se tromper.

## Poser les questions utiles

```sh
linda ls dépend bob/login '?string'     # que doit attendre bob/login ?
linda ls dépend '?string' alice/token   # qui attend alice/token ?
linda ls touche auth '?' '?' '?'        # quelles branches modifient auth ?
linda ls issue 42 '?string'             # quelle branche traite l'issue 42 ?
```

Une branche qui n'attend rien peut être mergée en premier.

## Après un merge

Si la branche est supprimée du dépôt distant, il n'y a rien à faire : au prochain démarrage ou à la prochaine fin de session, tout ce qui la concerne disparaît, y compris les dépendances envers elle. Si vous gardez vos branches, dites-le :

```sh
linda done alice/token
```

⚠️ Une branche supprimée est considérée comme terminée, **mergée ou non**. Si vous abandonnez une branche dont une autre dépendait, prévenez ceux qui l'attendaient.

## Décider d'une release

```sh
linda ls dépend '?string' '?string'
linda ls bloqué '?number' '?string'
```

Deux listes vides veulent dire que **personne n'a déclaré** d'obstacle, pas qu'il n'y en a aucun. L'état de la CI et des PR se vérifie dans GitHub, et le périmètre reste une décision de l'équipe.

Pour qu'une seule session publie à la fois, voir [Réserver une ressource unique](reserver-une-ressource.md).
