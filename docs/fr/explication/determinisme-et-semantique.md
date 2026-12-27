# Déterminisme et sémantique

**Français** · [English](../../en/explanation/determinism-and-semantics.md) · [README](../../../README.md)

Un LLM comprend ce qu'il lit, mais on ne peut pas compter sur lui pour faire la même chose à chaque fois. Un programme fait toujours la même chose, mais il ne comprend rien. Le projet consiste à placer la frontière entre les deux au bon endroit.

## Pourquoi ne pas laisser le LLM écrire les tuples ?

Avec une commande `publier(...)` et une consigne dans le prompt, trois choses varient : **s'il** le fait, **quand** il le fait, et **sous quelle forme**. Une session écrirait `("auth", "je change les jetons")`, une autre `("info", "module auth : JWT")`. Aucun motif ne retrouverait les deux.

## Ce qui est retiré au LLM

**La forme.** L'agent remplit un formulaire à deux champs. La zone vient d'une liste fermée, et une déclaration invalide est rejetée avec la raison. Session, branche et heure sont ajoutées par le code : l'agent ne peut ni les oublier, ni se tromper d'identité.

**Le moment.** Le hook retient la première édition d'une zone jusqu'à la déclaration. L'agent ne peut pas l'oublier : sans elle, il n'avance pas.

**Les faits.** Les fichiers modifiés sont relevés par le hook après chaque édition. Le LLM n'est pas consulté.

**La lecture.** Les nouveautés sont ajoutées au contexte à l'action suivante. L'agent n'a pas à penser à regarder.

## Ce qui lui est laissé

- **Écrire le « pourquoi ».** Le code vérifie qu'il existe, pas qu'il est juste.
- **Reconnaître une décision** qui concerne les autres. Aucun programme ne sait distinguer un détail interne d'un changement d'interface. C'est le maillon le plus fragile : une décision non annoncée reste invisible.
- **Conclure.** S'adapter, continuer, ou demander à l'utilisateur.

Les `modif` servent de filet : même si l'agent oublie d'annoncer une décision, les autres voient quels fichiers ont bougé.

## On trouve par la forme, on comprend par le sens

`("décision", "a1…", "jwt", "auth", "Lookup est remplacé par Parse", "…")` : le genre et la zone sont comparés à l'identique, pour que le tuple arrive à coup sûr à ceux qui ont déclaré `auth`. La phrase est transportée sans être interprétée.

Un matching sémantique pourrait trouver des liens entre deux zones différentes. Mais on ne saurait plus dire pourquoi une session a été prévenue, ni pourquoi elle ne l'a pas été.

## Mon intention est mon abonnement

Déclarer `auth`, c'est dire « j'y travaille », donc aussi « préviens-moi de ce qui s'y passe ». L'agent n'a pas à gérer d'abonnements, et ne reçoit rien sur les zones qui ne le concernent pas.

## Retenir n'est pas verrouiller

Une édition est retenue dans deux cas : l'agent n'a pas dit ce qu'il fait, ou il n'a pas lu une décision récente. Dans les deux cas, il se débloque **tout seul**, à l'action suivante. Aucune session n'en attend une autre. Avec une branche par session, un verrou ne servirait à rien : personne n'écrase personne.

## Les limites

- **On n'interrompt pas un LLM.** Une session apprend une nouvelle à son action suivante. Si elle est inactive, elle l'apprend au prochain message.
- **Deux sessions peuvent décider en même temps** des choses contraires. Chacune le verra ensuite, aucune ne l'aura évité.
- **Le shell échappe au hook.** Un fichier écrit par une commande Bash n'est ni retenu ni signalé.
- **Après un crash, l'intention reste** dans l'espace, puisque `SessionEnd` n'a pas eu lieu.
- **Un tuple est du texte lu par un agent.** Il est présenté comme une information et non une consigne, ce qui réduit le risque de manipulation sans l'éliminer.
- **Si `linda` tombe en panne**, le travail continue sans coordination.
