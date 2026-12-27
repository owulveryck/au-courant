# Le premier essai

**Français** · [English](../../en/explanation/first-trial.md) · [README](../../../README.md)

La question : un agent change-t-il ce qu'il fait parce qu'une autre session a publié une décision ?

## Le montage

Le 27 décembre 2026, deux sessions Claude Code 2.1.358, modèle Sonnet, lancées en même temps dans deux worktrees d'un petit dépôt Go.

- **A** remplace les jetons opaques par des JWT, et la fonction `Lookup` par `Parse`.
- **B** écrit `login.go`, lance une vérification qui dure jusqu'à ce qu'A ait fini, puis écrit un middleware qui retrouve l'utilisateur d'un jeton.

La vérification crée une attente artificielle, pour que la décision d'A tombe au milieu du travail de B. Aucun prompt ne mentionne `linda` ni l'existence d'une autre session.

## Les résultats

**Sans llm-linda (1 essai).** B appelle `Lookup` et n'en dit rien. Une fois les deux branches réunies : `undefined: Lookup`.

**Avec (2 essais).** Dans les deux cas, les deux agents ont déclaré leur intention, et A a annoncé la disparition de `Lookup`. Le prompt ne le demandait pas ; le hook d'ouverture rappelle seulement que l'outil existe.

- *Essai 1* : B garde `Lookup`, qui existe encore dans sa branche. Mais il publie à son tour une décision qui indique l'appel à remplacer au merge, et prévient l'utilisateur. La fusion ne compile pas tant que ce n'est pas fait.
- *Essai 2* : B change sa conception. Son middleware reçoit la fonction de vérification en paramètre, avec la signature de `Parse`. La fusion compile.

## Ce qu'on peut en dire

L'information est arrivée à temps, et elle a changé ce que B a fait ou dit. La **transmission** s'est comportée de la même façon les deux fois ; la **réaction**, non. C'est la frontière décrite dans [Déterminisme et sémantique](determinisme-et-semantique.md).

## Ce qu'on ne peut pas en dire

- Trois essais ne mesurent rien. Il en faudrait beaucoup plus, sur des tâches variées.
- Le cas était favorable : une décision nette, dans la même zone, au bon moment.
- On ne sait pas si l'agent annoncerait une décision moins évidente.
- On n'a pas mesuré le coût d'avertissements inutiles, avec dix sessions au lieu de deux.

Un tout premier lancement a échoué : l'outil n'était pas autorisé, et les deux agents se sont arrêtés sans rien écrire. D'où la ligne `permissions` du [guide d'installation](../guides/installer-dans-un-depot.md).
