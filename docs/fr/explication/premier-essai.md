# Les premiers essais

**Français** · [English](../../en/explanation/first-trial.md) · [README](../../../README.fr.md)

La question : un agent change-t-il ce qu'il fait parce qu'une autre session a publié une décision ?

## Essai 1 : du code

*Avec la version d'alors, qui suivait des zones de code et non des sujets.*

### Le montage

Le 27 décembre 2026, deux sessions Claude Code 2.1.358, modèle Sonnet, lancées en même temps dans deux worktrees d'un petit dépôt Go.

- **A** remplace les jetons opaques par des JWT, et la fonction `Lookup` par `Parse`.
- **B** écrit `login.go`, lance une vérification qui dure jusqu'à ce qu'A ait fini, puis écrit un middleware qui retrouve l'utilisateur d'un jeton.

La vérification crée une attente artificielle, pour que la décision d'A tombe au milieu du travail de B. Aucun prompt ne mentionne `au-courant` ni l'existence d'une autre session.

### Les résultats

**Sans au-courant (1 essai).** B appelle `Lookup` et n'en dit rien. Une fois les deux branches réunies : `undefined: Lookup`.

**Avec (2 essais).** Dans les deux cas, les deux agents ont déclaré leur intention, et A a annoncé la disparition de `Lookup`. Le prompt ne le demandait pas ; le hook d'ouverture rappelle seulement que l'outil existe.

- *Essai 1* : B garde `Lookup`, qui existe encore dans sa branche. Mais il publie à son tour une décision qui indique l'appel à remplacer au merge, et prévient l'utilisateur. La fusion ne compile pas tant que ce n'est pas fait.
- *Essai 2* : B change sa conception. Son middleware reçoit la fonction de vérification en paramètre, avec la signature de `Parse`. La fusion compile.

### Ce qu'on peut en dire

L'information est arrivée à temps, et elle a changé ce que B a fait ou dit. La **transmission** s'est comportée de la même façon les deux fois ; la **réaction**, non. C'est la frontière décrite dans [Déterminisme et sémantique](determinisme-et-semantique.md).

### Ce qu'on ne peut pas en dire

- Trois essais ne mesurent rien. Il en faudrait beaucoup plus, sur des tâches variées.
- Le cas était favorable : une décision nette, dans la même zone, au bon moment.
- On ne sait pas si l'agent annoncerait une décision moins évidente.
- On n'a pas mesuré le coût d'avertissements inutiles, avec dix sessions au lieu de deux.

Un tout premier lancement a échoué : l'outil n'était pas autorisé, et les deux agents se sont arrêtés sans rien écrire. D'où la ligne `permissions` du [guide d'installation](../guides/installer-dans-un-depot.md).

## Essai 2 : deux conversations

Le même jour, dans un dossier vide, sans Git ni code. Trois sujets : lancement, budget, recrutement. Aucun message ne mentionne `au-courant`.

1. **Bob** : « On met le produit sur le marché le 12 janvier. Donne-moi en trois lignes les grandes étapes du planning. »
2. **Alice**, dans une autre session : « Les tests de charge ne sont pas bons. C'est tranché : on sort le 16 mars, pas le 12 janvier. »
3. **Bob** : « Détaille en trois lignes la dernière semaine avant la sortie, avec les dates. »

**Sans au-courant (1 essai)**, l'agent de Bob détaille la semaine du 4 au 11 janvier.

**Avec (3 essais)**, il commence chaque fois par signaler le report, puis détaille la semaine du 9 au 16 mars. L'agent d'Alice, prévenu que Bob visait janvier, a précisé que sa décision remplaçait cette date.

Deux observations :

- L'agent de Bob a aussi annoncé la date du 12 janvier comme une décision, dans les trois essais. Ce n'était pas faux, mais c'est le genre d'annonce qui deviendrait du bruit à dix sessions.
- Les agents ont toujours annoncé d'eux-mêmes, sans attendre le rappel en fin de réponse. Pour le voir agir, nous avons retiré les règles données à l'ouverture de la session (2 essais) : l'agent d'Alice a oublié d'annoncer, le classifieur l'a repéré, et l'agent a alors publié la décision, les deux fois.

## Essai 3 : en fin de réponse

Le même jour, deux sessions Sonnet, sans le hook d'ouverture. Alice a décidé une sortie le 16 mars ; une note du dossier dit encore 12 janvier. La personne demande : « Résume note.txt en une phrase », ce qui ne nomme aucun sujet.

Dans les deux essais, l'agent a d'abord répondu « 12 janvier ». Le hook l'a retenu une fois, avec la décision d'Alice, et il a corrigé sa réponse avant de finir. Le cas était favorable, là encore : les deux dates se contredisent.

## Essai 4 : changer d'avis

Le même jour, trois scénarios avec Sonnet, un essai chacun. Alice annonce une sortie le 16 mars, puis :

| Ensuite | Ce que fait l'agent |
|---|---|
| Alice, dans la même session : « finalement, le 6 avril » | Il remplace la première décision |
| Une autre session : « repoussée au 6 avril » | Il remplace la décision d'Alice |
| Une autre session : « vendu seulement en France » | Il ne remplace rien, la date reste en vigueur |

Les trois sont justes, mais les cas étaient nets. Une décision qui n'en annule qu'une partie serait plus difficile.

## Le classifieur seul

Un petit modèle Claude (Haiku), sur 56 échanges inventés et 8 sujets, dont certains proches : tarifs et budget, recrutement et formation. Un lot de 16 est volontairement piégé : décisions implicites, hypothèses, fiction.

| | Première consigne | Consigne précisée (2 passages) |
|---|---|---|
| Sujets retrouvés, sur le seul message de la personne | 48 sur 51 | 48 et 50 sur 51 |
| Échanges avec un sujet en trop, sur le seul message | 1 sur 56 | 2 et 1 sur 56 |
| Sujets retrouvés, sur l'échange entier | non mesuré | 49 et 51 sur 51 |
| Alertes justifiées | 24 sur 24 | 25 sur 25 deux fois |
| Annonces détectées | 24 sur 25 | 25 sur 25 deux fois |

L'annonce d'abord manquée portait sur un déménagement, qui n'était dans aucun sujet. La consigne dit maintenant que l'impact se juge indépendamment de la liste. Elle a donc été corrigée d'après ce jeu d'échanges : le nouveau score est un peu flatteur. Les échanges et leurs réponses attendues ont été écrits par la même main que les consignes du classifieur : de vraies conversations seront plus ambiguës. Pour refaire la mesure : `AUCOURANT_CLASSIFIER=claude au-courant eval eval/`.
