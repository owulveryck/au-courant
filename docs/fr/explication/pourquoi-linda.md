# Pourquoi Linda

**Français** · [English](../../en/explanation/why-linda.md) · [README](../../../README.md)

## Le vrai problème est l'invisible

GitHub montre bien ce qui est fait : commits, PR, issues fermées. Il montre mal ce qui est **en train** de se faire. Tant qu'un développeur tenait un ou deux sujets à la fois, une discussion suffisait à combler ce trou.

Les agents changent l'échelle. Une personne peut mener plusieurs sessions de front, chacune prend des décisions, et chacune oublie tout ce qui n'est pas dans son contexte. Il y a plus de travail en cours, et moins de gens qui l'ont en tête.

## Des fiches plutôt que des messages

Pour prévenir quelqu'un, il faut savoir qui prévenir. Or une session ignore justement qui travaille sur le même sujet.

Linda retourne le problème. On ne s'adresse à personne : on pose une description de ce qu'on fait, et ceux que cela concerne la trouvent par son contenu. L'auteur et le lecteur n'ont besoin ni de se connaître, ni d'être présents en même temps. Une session ouverte demain lira ce qui est posé aujourd'hui.

## Les branches isolent, mais elles cachent

Avec une branche ou un worktree par session, personne n'écrase le travail de personne. Le prix à payer est l'invisibilité : jusqu'à la PR, rien ne dit que deux branches modifient la même partie du code, ni que l'une a besoin de l'autre.

Linda ne remplace pas cette isolation. Il rend visible ce qu'elle cache.

## Prendre, quand il n'y en a qu'un

Certaines choses ne se dupliquent pas dans une branche : une issue à traiter, un environnement de test, une release à publier. Deux sessions pourraient lire « c'est libre » au même instant et se lancer toutes les deux. `in` retire le tuple en le lisant : une seule des deux l'obtient.

## Des hooks plutôt que des consignes

Une consigne dans un prompt est suivie souvent, pas toujours. Un hook s'exécute à chaque fois. D'où ce partage :

- **au hook**, ce qui est mécanique : signaler la session et les zones que modifie la branche, prévenir les autres, faire le ménage ;
- **à l'agent**, ce qui demande du jugement : « cette branche dépend de l'autre ».

Le premier est fiable. Le second peut être faux, et aucun hook n'y changera rien. Ce partage est détaillé dans [Déterminisme et sémantique](determinisme-et-semantique.md).

## Pourquoi pas autre chose ?

- **Des commentaires dans les PR** : lisibles par tous, mais on ne peut pas y prendre quelque chose de façon exclusive. C'est une bonne vue pour les humains, pas un mécanisme.
- **Un orchestrateur** : il faudrait qu'il connaisse le travail de chacun, ce qui est précisément l'information qui manque.
- **etcd ou une base de données** : plus rapide, avec de vraies notifications, mais un service de plus à héberger. C'était le choix de `go-linda`, en 2017.

## Ce que cela ne résout pas

Des priorités contradictoires, un désaccord de conception ou un périmètre de release jamais décidé restent des sujets d'équipe.

## Comment savoir si l'idée est bonne

Essayez-la quelques semaines sur un dépôt. Elle ne vaut pas son coût si :

- les avertissements sont le plus souvent sans intérêt, et plus personne ne les lit ;
- ils ne changent jamais ce que fait l'agent ou l'humain ;
- les dépendances déclarées sont trop souvent fausses.

## Pour aller plus loin

- Carriero et Gelernter, [Linda in Context](https://worrydream.com/refs/Carriero_1989_-_Linda_in_Context.pdf), 1989.
- Abrahamsson et al., [Unprompted coordination through shared memory in LLM agents](https://arxiv.org/abs/2611.12412), 2026 : des agents se coordonnent par un stockage partagé sans qu'on le leur demande.
