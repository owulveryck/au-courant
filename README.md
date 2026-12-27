# au-courant

**Français** · [English](README.en.md)

Tenir les sessions de vos agents au courant de ce que font les autres : ce que l'une décide, les autres l'apprennent à temps. Pour du code, ou pour toute autre conversation de travail.

> Prototype. L'espace fourni est un fichier local jetable : il relie les sessions d'une seule machine.

## Le problème

Un agent ne raisonne que sur ce qu'il a sous les yeux : son **contexte**. Et chaque session a le sien, fermé aux autres.

Dans une équipe où chacun travaille avec un ou plusieurs agents, cela donne :

- Une décision prise dans une session (un format, un nom, une interface) reste dans sa conversation.
- Les autres sessions continuent sur une information périmée, sans aucun moyen de s'en douter. C'est vrai aussi entre deux sessions d'une même personne.
- On s'en aperçoit trop tard : à la PR, ou en réunion, une fois le travail fait.

Demander aux agents de « penser à prévenir les autres » ne suffit pas : il suffit d'un oubli. Et tout partager ne marche pas non plus : un contexte rempli de bruit ne sert plus à rien.

Un exemple avec du code, sans puis avec le projet :

![Animation. Sans au-courant : l'agent d'Alice renomme Lookup en Parse, celui de Bob l'ignore et appelle Lookup ; une fois les branches réunies, le code ne compile pas. Avec au-courant : la décision est publiée dans un espace partagé, un hook la montre à l'agent de Bob avant qu'il écrive, il appelle Parse, et le code compile.](docs/assets/principe.fr.svg)

## Pourquoi ce serait une solution

Il faut faire passer **la bonne information, dans le bon contexte, au bon moment** :

| Question | Réponse |
|---|---|
| Qu'est-ce qui **sort** du contexte d'une session ? | Les sujets qu'elle traite, ses intentions, ses décisions, les fichiers suivis qu'elle modifie |
| Qu'est-ce qui **entre** dans celui des autres ? | Seulement ce qui touche les sujets dont elles parlent |
| **Quand ?** | Au message suivant ou à l'action suivante de l'agent |

L'idée vient de [Linda](https://blog.owulveryck.info/2017/02/03/linda-31yo-with-5-starving-philosophers....html), un langage de coordination des années 1980. Les participants ne s'envoient pas de messages : ils publient des *tuples* dans un espace commun, et chacun y trouve ce qui le concerne. Personne n'a besoin de savoir qui prévenir, ni d'être là au même moment.

## Comment ça marche

![Animation. Alice parle du lancement avec son agent ; le classifieur reconnaît le sujet et un hook l'inscrit dans l'espace de tuples. Bob parle du même sujet : son agent apprend qu'Alice travaille dessus. Alice décide de sortir en mars ; le classifieur signale une annonce, l'agent d'Alice l'écrit et le hook la publie. Au message suivant de Bob, le hook transmet la décision à son agent, qui recale le planning.](docs/assets/conversation.fr.svg)

Le travail est partagé entre ce qui doit être **sûr** et ce qui demande de **comprendre** :

| Étape | Qui | Déterministe ? |
|---|---|---|
| Déclencher chaque étape au bon moment | Un **hook** | Oui |
| Reconnaître le sujet, repérer une décision | Le **classifieur** : un petit modèle rapide, qui choisit dans une liste fermée | Non, mais mesurable |
| Écrire l'annonce en une phrase | L'**agent**, à travers un formulaire | Non |
| Vérifier la forme, ajouter la session et l'heure, publier | Le **cœur** | Oui |
| Trouver qui prévenir : même sujet, à l'identique | L'**espace** et le cœur | Oui |
| En tirer les conséquences | L'**agent** d'en face | Non : c'est la sémantique |

> **Le LLM n'écrit jamais de tuple.** Il choisit dans une liste ou remplit un formulaire, et le code fait le reste.

Pour du code, le classifieur n'est pas nécessaire : un sujet peut avoir des chemins, et le fichier édité suffit à le reconnaître. Un hook retient alors la première édition jusqu'à ce que l'agent ait dit ce qu'il va faire.

Le détail est dans [Déterminisme et sémantique](docs/fr/explication/determinisme-et-semantique.md).

## Architecture

![Architecture hexagonale. Au centre, le cœur contient les règles. À gauche, ce qui l'appelle : hooks Claude Code, formulaire MCP, commande au-courant. À droite, quatre ports et leurs adaptateurs : l'espace, le classifieur, la source de sujets et la mémoire de session.](docs/assets/architecture.fr.svg)

- **Le cœur** (`core/`) contient les règles : s'abonner, publier, prévenir, retenir. Il ne connaît ni Claude Code, ni Git, ni les fichiers.
- **Les hooks** sont l'entrée. Claude Code les lance à chaque étape d'une session ; ils traduisent l'événement pour le cœur.
- **L'espace** garde les tuples. C'est une interface ; un fichier local est fourni pour essayer.
- **Le classifieur** juge un échange : de quels sujets parle-t-il, et faut-il l'annoncer ? Un petit modèle Claude est fourni, et n'importe quel programme peut le remplacer.
- **La source de sujets** donne la liste. Elle peut changer à tout moment : un fichier, des sujets ouverts dans l'espace, ou un programme qui lit vos tickets.

Pour brancher les vôtres : [Brancher un adaptateur](docs/fr/guides/brancher-un-adaptateur.md).

## Est-ce que ça marche ?

**Deux conversations, sans code.** Bob prépare un planning pour le 12 janvier. Dans une autre session, Alice repousse la sortie au 16 mars. Bob demande ensuite le détail de la dernière semaine.

| | L'agent de Bob planifie |
|---|---|
| Sans au-courant (1 essai) | Une sortie le 12 janvier |
| Avec (3 essais sur 3) | Une sortie le 16 mars, en expliquant pourquoi |

**Le classifieur**, sur 56 échanges inventés : 48 sujets retrouvés sur 51, un sujet en trop, 24 alertes toutes justifiées, une annonce manquée. Un appel prend environ 2 secondes.

C'est encourageant, pas concluant : peu d'essais, sur des cas construits pour l'occasion. Voir [Les premiers essais](docs/fr/explication/premier-essai.md).

## Documentation

- **Apprendre** : [Premiers pas](docs/fr/tutoriel/premiers-pas.md)
- **Faire** : [Installer dans un dépôt](docs/fr/guides/installer-dans-un-depot.md) · [Brancher un adaptateur](docs/fr/guides/brancher-un-adaptateur.md)
- **Consulter** : [Tuples, outils, hooks et configuration](docs/fr/reference/reference.md)
- **Comprendre** : [Déterminisme et sémantique](docs/fr/explication/determinisme-et-semantique.md) · [Les premiers essais](docs/fr/explication/premier-essai.md)
