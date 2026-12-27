# llm-linda

**Français** · [English](README.en.md)

Partager le contexte entre les sessions de travail des agents : ce que l'une décide, les autres l'apprennent avant d'écrire.

> Prototype. L'espace de tuples est une interface. La seule implémentation fournie est un fichier local jetable, pour essayer sur une machine.

![Animation. Sans llm-linda : l'agent d'Alice renomme Lookup en Parse, celui de Bob l'ignore et appelle Lookup ; une fois les branches réunies, le code ne compile pas. Avec llm-linda : la décision est publiée dans un espace partagé, un hook la montre à l'agent de Bob avant qu'il écrive, il appelle Parse, et le code compile.](docs/assets/principe.fr.svg)

## Le problème

Un agent ne raisonne que sur ce qu'il a sous les yeux : son **contexte**. Et chaque session a le sien, fermé aux autres.

Dans une équipe où chacun travaille avec un ou plusieurs agents, cela donne :

- Une décision prise dans une session (un format, un nom, une interface) reste dans sa conversation.
- Les autres sessions continuent sur une information périmée, sans aucun moyen de s'en douter. C'est vrai aussi entre deux sessions d'une même personne.
- Les branches et les worktrees évitent que l'on s'écrase, mais ils cachent ce qui se fait à côté.
- On le découvre à la PR, une fois le code écrit.

Demander aux agents de « penser à prévenir les autres » ne suffit pas : il suffit d'un oubli. Et tout partager ne marche pas non plus : un contexte rempli de bruit ne sert plus à rien.

## Pourquoi ce serait une solution

Il faut donc faire passer **la bonne information, dans le bon contexte, au bon moment** :

| Question | Réponse |
|---|---|
| Qu'est-ce qui **sort** du contexte d'une session ? | Son intention, ses décisions, les fichiers qu'elle modifie |
| Qu'est-ce qui **entre** dans celui des autres ? | Seulement ce qui touche les zones du code où elles ont dit travailler |
| **Quand ?** | À leur action suivante. Une décision retient leur prochaine édition jusqu'à ce qu'elle soit lue |

L'idée vient de Linda, un langage de coordination des années 1980. Les participants ne s'envoient pas de messages : ils publient des *tuples* dans un espace commun, et chacun y trouve ce qui le concerne. Personne n'a besoin de savoir qui prévenir, ni d'être là au même moment.

Il restait à faire écrire ces tuples par un LLM de façon fiable. La réponse tient en une phrase :

> **Le LLM n'écrit jamais de tuple. Il remplit un formulaire, et le code fait le reste.**

| Question | Qui répond | Déterministe ? |
|---|---|---|
| **Quand** déclarer ? | Un hook refuse la première édition d'une zone tant que la session n'a pas déclaré son intention | Oui |
| **Sous quelle forme ?** | Un outil n'accepte qu'une zone connue et un texte court | Oui |
| **Qui parle, d'où, à quelle heure ?** | Le hook, d'après Claude Code | Oui |
| **Quels fichiers ont changé ?** | Le hook, sans passer par le LLM | Oui |
| **Quand prévenir les autres ?** | Un hook, à leur action suivante | Oui |
| **Pourquoi, et qu'en conclure ?** | Le LLM | **Non** : c'est la sémantique |

```mermaid
flowchart LR
  A["Session A"] -->|"remplit le formulaire"| F["Outil<br/>valide la forme"]
  F --> H["Hook<br/>publie"]
  A -->|"édite un fichier"| H
  H --> S["Espace de tuples<br/>(interface)"]
  S --> K["Hook<br/>à la prochaine action"]
  K -->|"montre les nouveautés"| B["Session B<br/>juge et s'adapte"]
```

Personne n'attend personne : une édition retenue l'est seulement le temps de s'expliquer, ou de lire une décision.

Le détail est dans [Déterminisme et sémantique](docs/fr/explication/determinisme-et-semantique.md).

## Est-ce que ça marche ?

Premier essai avec deux vraies sessions Claude Code simultanées : A remplace la fonction `Lookup` par `Parse`, B écrit un code qui a besoin de l'une ou de l'autre.

| | B est au courant | Fusion des deux branches |
|---|---|---|
| Sans llm-linda (1 essai) | Non | Ne compile pas |
| Avec, essai 1 | Oui, et signale la ligne à changer au merge | Ne compile pas avant ce changement |
| Avec, essai 2 | Oui, et change la conception de son code | Compile |

C'est encourageant, pas concluant : trois essais, sur un cas construit pour l'occasion. Voir [Le premier essai](docs/fr/explication/premier-essai.md).

## Documentation

- **Apprendre** : [Premiers pas](docs/fr/tutoriel/premiers-pas.md)
- **Faire** : [Installer dans un dépôt](docs/fr/guides/installer-dans-un-depot.md) · [Écrire un backend](docs/fr/guides/ecrire-un-backend.md)
- **Consulter** : [Tuples, outils, hooks et configuration](docs/fr/reference/reference.md)
- **Comprendre** : [Déterminisme et sémantique](docs/fr/explication/determinisme-et-semantique.md) · [Le premier essai](docs/fr/explication/premier-essai.md)
