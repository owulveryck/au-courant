# llm-linda

**Français** · [English](README.en.md)

Un espace partagé où les sessions de travail d'une équipe, humains et agents, voient ce que font les autres. Il vit dans votre dépôt Git, sans serveur à installer.

> Prototype. Testé avec un dépôt distant local, pas encore avec GitHub ni dans une vraie session Claude Code.

![Animation. Sans llm-linda, Alice et Bob modifient auth/ sur deux branches et découvrent le conflit à la PR. Avec llm-linda, un hook prévient l'agent de Bob, qui part de la branche d'Alice et déclare la dépendance.](docs/assets/principe.fr.svg)

## Le problème

Dans une équipe où chacun travaille avec un agent, le code avance vite, mais **personne ne voit le travail en cours des autres**.

- **Les sessions s'ignorent.** Un développeur en ouvre plusieurs, sur le même sujet ou non. Aucune ne sait que les autres existent, même les siennes.
- **Les branches cachent le travail en cours.** Branches et worktrees évitent que l'on s'écrase, mais ils retardent la découverte : c'est à la PR, une fois le code écrit, qu'on apprend que deux branches modifiaient la même chose.
- **Les dépendances restent dans les têtes.** Quelle PR attend quelle autre ? Pour quelle issue ? La réponse est dispersée entre des descriptions, des messages et des conversations avec un agent.
- **La release devient une enquête.** Pour savoir si l'on peut livrer, il faut reconstituer tout cela à la main.

Demander aux gens, ou aux agents, de « penser à prévenir » ne suffit pas : il suffit d'un oubli pour que l'information soit fausse.

## Pourquoi ce serait une solution

L'idée vient de Linda, un langage de coordination des années 1980. Les participants ne s'envoient pas de messages. Ils posent des fiches, les *tuples*, sur une table commune, et lisent ou prennent celles qui les intéressent.

| Ce qui manque | Ce que Linda apporte |
|---|---|
| Voir le travail en cours | Chaque session pose une fiche ; les autres la lisent, sans savoir à qui s'adresser |
| Partager ce qui est unique (issue, environnement, release) | Prendre une fiche la retire de la table : une seule session peut l'avoir |
| Garder une trace | Une fiche reste là après la fin de la session, jusqu'à ce que la branche soit terminée |
| Ne dépendre de la mémoire de personne | Des hooks posent et prennent les fiches automatiquement |

Git sert de table : toute l'équipe y a déjà accès, et il sait garantir qu'une fiche n'est prise qu'une fois.

Linda ne remplace pas les branches : il montre ce qu'elles cachent. Il n'empêche pas les conflits de merge, il les annonce plus tôt.

C'est une hypothèse, pas une certitude. Elle serait fausse si vos conflits viennent surtout de priorités floues ou de désaccords : un outil ne tranche pas à votre place. Voir [Pourquoi Linda](docs/fr/explication/pourquoi-linda.md).

## L'idée clé : un mécanisme déterministe, un sens laissé à l'agent

Un agent comprend, mais il oublie parfois une consigne. Un programme n'oublie rien, mais il ne comprend pas. On donne donc à chacun ce qu'il sait faire.

**Les hooks rendent la coordination déterministe.** Claude Code les lance lui-même, à des moments fixes. L'agent ne peut ni les oublier, ni décider de s'en passer.

| Hook | Quand | Ce qu'il fait dans l'espace |
|---|---|---|
| `SessionStart` | La session s'ouvre | Signale la session, montre à l'agent ce que font les autres |
| `PreToolUse` | À une édition dans une zone suivie | Signale que la branche modifie la zone, et **prévient l'agent** si une autre branche non mergée la modifie aussi |
| `SessionEnd` | La session se ferme | Retire la session, oublie les branches terminées |

**La sémantique reste à l'agent.** Le hook établit un fait : « la branche `alice/token` modifie aussi `auth` ». L'agent juge ce que cela implique : partir de cette branche, déclarer une dépendance, ou continuer parce que les deux travaux sont indépendants. De même, `linda` compare les champs à l'identique, et transporte le texte libre sans l'interpréter.

```mermaid
flowchart LR
  A["Agent<br/>comprend et juge"] -->|édite auth/| H["Hook<br/>s'exécute à chaque fois"]
  H -->|"la branche touche auth"| G["Espace de tuples<br/>dans le dépôt Git"]
  G -->|autres branches sur auth| H
  H -.->|prévient, sans bloquer| A
  A -->|déclare une dépendance| G
```

La règle tient en une phrase : **on prend par la forme, on lit par le sens.** Le détail est dans [Déterminisme et sémantique](docs/fr/explication/determinisme-et-semantique.md).

## Où en est-on

| Besoin | État |
|---|---|
| Voir les sessions en cours | Automatique, par hook |
| Savoir qu'une autre branche modifie la même zone | Automatique, par hook |
| Déclarer qu'une branche dépend d'une autre | Par l'agent, à qui le hook rappelle la commande, ou à la main |
| Réserver une ressource unique | Commande `linda lock` |
| Savoir si l'on peut releaser | À la main, en lisant les tuples |
| Lire les PR et les issues de GitHub | Pas fait |

## Un aperçu

```sh
go install .

linda ls touche auth '?' '?' '?'             # quelles branches modifient auth ?
linda out dépend bob/login alice/token       # cette branche se merge après l'autre
linda lock release                           # une seule release à la fois
```

## Documentation

- **Apprendre** : [Premiers pas](docs/fr/tutoriel/premiers-pas.md), deux branches qui se découvrent avant la PR.
- **Faire**
  - [Installer Linda dans un dépôt d'équipe](docs/fr/guides/installer-dans-un-depot.md)
  - [Suivre les dépendances et préparer une release](docs/fr/guides/dependances-et-release.md)
  - [Réserver une ressource unique](docs/fr/guides/reserver-une-ressource.md)
- **Consulter**
  - [Commandes](docs/fr/reference/commandes.md)
  - [Configuration, hooks et tuples réservés](docs/fr/reference/configuration.md)
- **Comprendre**
  - [Pourquoi Linda](docs/fr/explication/pourquoi-linda.md)
  - [Déterminisme et sémantique](docs/fr/explication/determinisme-et-semantique.md)
  - [Comment ça marche, et les limites](docs/fr/explication/fonctionnement.md)
