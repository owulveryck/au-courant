# Déterminisme et sémantique

**Français** · [English](../../en/explanation/determinism-and-semantics.md) · [README](../../../README.fr.md)

Un LLM comprend ce qu'il lit, mais on ne peut pas compter sur lui pour faire la même chose à chaque fois. Un programme fait toujours la même chose, mais il ne comprend rien. Le projet consiste à placer la frontière entre les deux au bon endroit.

## Pourquoi ne pas laisser le LLM écrire les tuples ?

Avec une commande `publier(...)` et une consigne dans le prompt, trois choses varient : **s'il** le fait, **quand** il le fait, et **sous quelle forme**. Une session écrirait `("auth", "je change les jetons")`, une autre `("info", "module auth : JWT")`. Aucun motif ne retrouverait les deux.

## Ce qui est retiré au LLM

**La forme.** L'agent remplit un court formulaire. Le sujet vient d'une liste fermée, et une déclaration invalide est rejetée avec la raison. Session, branche et heure sont ajoutées par le code : l'agent ne peut ni les oublier, ni se tromper d'identité.

**Le moment.** Les hooks se déclenchent à chaque message, à chaque édition et à la fin de chaque réponse. L'agent n'a pas à y penser.

**Les faits.** Les fichiers modifiés sont relevés par le hook, sans consulter le LLM.

**La lecture.** Les nouveautés sont ajoutées au contexte. L'agent n'a pas à penser à regarder.

## Classifieur et agent, deux rôles

Reconnaître de quoi parle une conversation demande de comprendre, mais pas de réfléchir longtemps. C'est le rôle du **classifieur** : une réaction, pas un raisonnement, ce que Daniel Kahneman appelle le « système 1 ». Il répond à deux questions fermées :

- *De quels sujets de cette liste parle-t-on ?*
- *Vient-on d'établir quelque chose qui peut changer le travail des autres ?*

L'**agent**, lui, connaît la conversation. Il écrit la phrase, ou juge qu'il n'y a rien à annoncer. Le classifieur attire son attention, il ne parle pas à sa place.

Ce rôle n'impose pas un LLM. Un petit modèle convient, mais aussi un calcul **déterministe** : des mots-clés, ou une similarité cosinus entre le message et la description de chaque sujet. La frontière se déplace alors : le même message donne toujours le même verdict. Déterministe ne veut pas dire juste pour autant : un calcul sur les mots manque ce qui est dit autrement, et distingue mal une décision d'une hypothèse. Les deux se comparent dans [Brancher un adaptateur](../guides/brancher-un-adaptateur.md#lequel-choisir).

Quel qu'il soit, le classifieur peut se tromper, et c'est une vraie différence avec un chemin de fichier. En contrepartie, son travail est assez simple pour être **mesuré**, avec `au-courant eval`.

Les deux erreurs n'ont pas le même prix. S'abonner à tort ajoute un peu de bruit pour une session. Annoncer à tort en ajoute pour toutes. C'est pourquoi l'abonnement est automatique, alors que l'annonce passe par l'agent et, si vous le souhaitez, par vous.

## La liste est fermée, mais elle bouge

À chaque appel, le classifieur choisit dans une liste, ou répond « aucun ». Il ne crée jamais de sujet : sinon, « lancement », « sortie » et « mise en ligne » finiraient par désigner la même chose sans jamais se rencontrer. Ce sont les personnes qui ouvrent un sujet, ou la source qu'elles ont branchée.

## On trouve par la forme, on comprend par le sens

`("décision", "a1…", "", "lancement", "La sortie passe au 16 mars", "…")` : le sujet est comparé à l'identique, pour que le tuple arrive à coup sûr à ceux qui le suivent. La phrase est transportée sans être interprétée.

Le jugement a donc lieu une seule fois, à l'entrée. Ensuite, on peut toujours dire pourquoi une session a été prévenue : elle parlait de ce sujet.

## Ce qui ne vaut plus

Une information périmée transmise avec assurance est pire que pas d'information. Deux cas sont traités.

**Une décision qui en remplace une autre.** Le formulaire demande chaque fois quelles décisions sont annulées, par leur référence. Le code vérifie qu'elles sont en vigueur, puis ne transmet plus que la nouvelle. Juger que l'une annule l'autre reste à l'agent : c'est du sens. Pour l'aider, le hook lui montre après l'annonce ce qui vaut encore sur le sujet.

**Une session qui ne répond plus.** Après un crash, son intention reste. Les autres la voient avec la mention « inactive depuis 3 jours ». Rien n'est effacé : la personne est peut-être seulement absente.

## Retenir n'est pas verrouiller

Une édition est retenue dans deux cas : le fichier dépend d'un sujet pour lequel l'agent n'a pas dit ce qu'il fait, ou il n'a pas lu une décision récente. Dans les deux cas, il se débloque **tout seul**, à l'action suivante. Aucune session n'en attend une autre. Avec une branche par session, un verrou ne servirait à rien : personne n'écrase personne.

## Les limites

- **On n'interrompt pas un LLM.** Une session apprend une nouvelle à son action suivante, ou au plus tard avant de finir sa réponse : une décision qu'elle n'a pas lue la retient une fois. Si elle est inactive, elle l'apprend au prochain message.
- **Une décision hors de la liste n'atteint personne.** Si le classifieur la repère, la personne est prévenue et peut ouvrir un sujet ; il ne s'ouvre jamais tout seul, et la décision reste à annoncer.
- **Un message trop court pour être compris seul**, comme « oui, fais-le », n'abonne qu'à la fin de la réponse, quand l'échange entier est relu. D'ici là, l'agent travaille sans les nouvelles du sujet.
- **Le milieu d'un très long texte n'est pas lu** par le classifieur : au-delà de 4 000 caractères, il ne reçoit que le début et la fin.
- **Chaque message attend le classifieur**, environ 2 secondes avec celui qui est fourni, et la fin de la réponse aussi.
- **Deux sessions peuvent décider en même temps** des choses contraires. Chacune le verra ensuite, aucune ne l'aura évité.
- **Entre deux machines, une nouvelle met du temps** : une dizaine de secondes en général, si le partage est activé. Qui agit dans l'intervalle ne la connaît pas encore.
- **Le shell échappe au hook.** Un fichier écrit par une commande Bash n'est ni retenu ni signalé, et un fichier lu avec `cat` n'abonne pas la session à son sujet.
- **Après un crash, l'intention reste**, signalée comme inactive au bout de 30 minutes. Une session occupée par une très longue commande est signalée de la même façon.
- **Une décision ne se périme pas seule.** Si personne n'annonce qu'elle ne vaut plus, elle est toujours transmise, avec sa date.
- **Le partage fait confiance à ceux qui peuvent écrire dans le dépôt.** Rien ne prouve qu'une décision vient bien de la session qu'elle annonce.
- **Un tuple est du texte lu par un agent.** Il est présenté comme une information et non une consigne, ce qui réduit le risque de manipulation sans l'éliminer.
- **Si `au-courant` tombe en panne**, le travail continue sans coordination.
