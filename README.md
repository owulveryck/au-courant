# llm-linda

**Français** · [English](README.en.md)

Un espace partagé où les sessions de travail d'une équipe, humains et agents, voient ce que font les autres. Il vit dans votre dépôt Git, sans serveur à installer.

> Prototype. Testé avec un dépôt distant local, pas encore avec GitHub ni dans une vraie session Claude Code.

![Animation. Sans llm-linda, Alice et Bob modifient auth/ en même temps et découvrent le conflit à la PR. Avec llm-linda, un hook refuse l'édition de Bob tant que la session d'Alice tient la zone.](docs/assets/principe.fr.svg)

## Le problème

Dans une équipe où chacun travaille avec un agent, le code avance vite, mais **personne ne voit le travail en cours des autres**.

- **Les sessions s'ignorent.** Un développeur en ouvre plusieurs, sur le même sujet ou non. Aucune ne sait que les autres existent, même les siennes.
- **La PR arrive trop tard.** Quand elle s'ouvre, le code est écrit. Si deux sessions ont modifié la même chose, le conflit existe déjà.
- **Les dépendances restent dans les têtes.** Quelle PR attend quelle autre ? Pour quelle issue ? La réponse est dispersée entre des descriptions, des messages et des conversations avec un agent.
- **La release devient une enquête.** Pour savoir si l'on peut livrer, il faut reconstituer tout cela à la main.

Demander aux gens, ou aux agents, de « penser à prévenir » ne suffit pas : il suffit d'un oubli pour que l'information soit fausse.

## Pourquoi ce serait une solution

L'idée vient de Linda, un langage de coordination des années 1980. Les participants ne s'envoient pas de messages. Ils posent des fiches, les *tuples*, sur une table commune, et lisent ou prennent celles qui les intéressent.

| Ce qui manque | Ce que Linda apporte |
|---|---|
| Voir le travail en cours | Chaque session pose une fiche ; les autres la lisent, sans savoir à qui s'adresser |
| Ne pas se marcher dessus | Prendre une fiche la retire de la table : une seule session peut l'avoir |
| Garder une trace | Une fiche reste là après la fin de la session qui l'a posée |
| Ne dépendre de la mémoire de personne | Des hooks posent et prennent les fiches automatiquement |

Git sert de table : toute l'équipe y a déjà accès, et il sait garantir qu'une fiche n'est prise qu'une fois.

C'est une hypothèse, pas une certitude. Elle serait fausse si vos conflits viennent surtout de priorités floues ou de désaccords : un outil ne tranche pas à votre place. Voir [Pourquoi Linda](docs/fr/explication/pourquoi-linda.md).

## L'idée clé : un mécanisme déterministe, un sens laissé à l'agent

Un agent comprend, mais il oublie parfois une consigne. Un programme n'oublie rien, mais il ne comprend pas. On donne donc à chacun ce qu'il sait faire.

**Les hooks rendent la coordination déterministe.** Claude Code les lance lui-même, à des moments fixes. L'agent ne peut ni les oublier, ni décider de s'en passer.

| Hook | Quand | Ce qu'il fait dans l'espace |
|---|---|---|
| `SessionStart` | La session s'ouvre | Signale la session, montre à l'agent ce que font les autres |
| `PreToolUse` | Avant chaque édition | Prend la zone du fichier, ou **refuse l'édition** si une autre session la tient |
| `SessionEnd` | La session se ferme | Rend les zones |

**La sémantique reste à l'agent.** Dans `("intention", "Alice", 42, "modifie l'API auth")`, les premiers champs sont comparés à l'identique, pour retrouver la fiche à coup sûr. Le dernier est du texte libre, que `linda` transporte sans l'interpréter. C'est l'agent qui comprend qu'il est concerné.

```mermaid
flowchart LR
  A["Agent<br/>comprend et juge"] -->|veut éditer| H["Hook<br/>s'exécute à chaque fois"]
  H -->|prend la zone| L["linda<br/>compare à l'identique"]
  L -->|retrait atomique| G["Dépôt Git<br/>un seul gagnant"]
  H -.->|autorisé, ou refusé avec la raison| A
```

La règle tient en une phrase : **on prend par la forme, on lit par le sens.** Le détail est dans [Déterminisme et sémantique](docs/fr/explication/determinisme-et-semantique.md).

## Où en est-on

| Besoin | État |
|---|---|
| Voir les sessions en cours | Automatique, par hook |
| Empêcher deux sessions d'éditer la même zone | Automatique, par hook |
| Déclarer qu'une PR dépend d'une autre | À la main, ou par une consigne à l'agent |
| Savoir si l'on peut releaser | À la main, en lisant les tuples |
| Lire les PR et les issues de GitHub | Pas fait |

## Un aperçu

```sh
go install .

linda out pr 17 "dépend de" 12          # poser une fiche
linda rd pr '?number' "dépend de" 12    # la lire
linda in pr '?number' "dépend de" 12    # la prendre
```

## Documentation

- **Apprendre** : [Premiers pas](docs/fr/tutoriel/premiers-pas.md), deux sessions qui se coordonnent en dix minutes.
- **Faire**
  - [Installer Linda dans un dépôt d'équipe](docs/fr/guides/installer-dans-un-depot.md)
  - [Suivre les dépendances et préparer une release](docs/fr/guides/dependances-et-release.md)
  - [Débloquer une zone](docs/fr/guides/debloquer-une-zone.md)
- **Consulter**
  - [Commandes](docs/fr/reference/commandes.md)
  - [Configuration, hooks et tuples réservés](docs/fr/reference/configuration.md)
- **Comprendre**
  - [Pourquoi Linda](docs/fr/explication/pourquoi-linda.md)
  - [Déterminisme et sémantique](docs/fr/explication/determinisme-et-semantique.md)
  - [Comment ça marche, et les limites](docs/fr/explication/fonctionnement.md)
