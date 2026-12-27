# au-courant

[English](README.md) · **Français**

**Alice décide. L'agent de Bob le sait. Personne n'a eu à le prévenir.**

Vos agents IA travaillent chacun dans leur bulle. Ce qu'une session décide, les autres le découvrent à la PR, une fois le travail fait. `au-courant` transmet les décisions d'une session aux autres tant qu'elles peuvent encore en tenir compte, pour du code ou toute autre conversation de travail.

## Démarrage rapide

Il faut Go, tmux et [Claude Code](https://code.claude.com/docs) connecté.

```sh
git clone https://github.com/owulveryck/au-courant && cd au-courant
make demo-team DEMO_LANG=fr
```

**Ce que vous allez voir** : trois vrais agents Claude Code écrivent du code en même temps, chacun sur sa branche.

1. Alice remplace le champ `Price` par `PriceCents`, pendant que Bob écrit un panier et Carol un export, qui lisent tous deux `Price`.
2. Des hooks transmettent la décision d'Alice à Bob et Carol pendant qu'ils travaillent.
3. La branche d'Alice est fusionnée dans les leurs, et ils adaptent leur code.
4. Les trois branches sont réunies, et la démo vérifie que le tout compile et passe ses tests.

En haut, un panneau par agent : ce qu'il fait, et ce que les hooks lui disent. En bas, le classifieur et l'espace de tuples. Il faut environ une minute, un terminal large, et il n'y a rien à accepter.

**Les autres démos** se lancent de la même façon, avec `DEMO_LANG=fr` pour le français :

| Commande | Ce qu'elle fait | À accepter |
|---|---|---|
| `make demo-team` | Alice, Bob et Carol codent en même temps, sur trois branches | Rien |
| `make demo` | Alice et Bob se parlent à tour de rôle, dans la vraie interface de Claude Code : Alice change la façon de se connecter, l'agent de Bob corrige son message d'accueil | Faire confiance au dossier |
| `make demo-auto` | La même scène sans l'interface, avec tous les hooks affichés | Rien |
| `make demo-mixte` | La même scène, avec Bob dans [GitHub Copilot CLI](https://docs.github.com/en/copilot/concepts/agents/about-copilot-cli) | Faire confiance au dossier, dans chaque agent |
| `make demo-full` | Une scène plus longue, avec Copilot, qui explique au-courant : une question qui ne publie rien, une décision qui corrige le travail de l'autre, une autre qui la remplace. En gras, ce que chaque agent dit devoir à l'autre session : un repère, pas une preuve | Faire confiance au dossier, dans chaque agent |

- **Rien n'est joué d'avance**, sauf ce que disent les personnes. Les agents peuvent donc réagir autrement d'une fois à l'autre.
- **Les appels comptent dans votre usage** de Claude Code, et de Copilot pour les démos qui l'emploient.
- **`Ctrl-q` quitte** et efface le dossier temporaire où tout se passe. Vos agents gardent leur historique habituel des sessions.

Pour l'utiliser sur votre projet : [l'installer](#installer).

![Animation. Alice parle d'authentification ; le classifieur choisit ce sujet dans une liste fermée et le code l'inscrit dans l'espace de tuples. Bob parle du même sujet, et son agent écrit un message d'accueil qui demande un mot de passe. Alice décide : compte GitHub, pas de mot de passe. Le classifieur répond « impact : oui », l'agent d'Alice remplit un formulaire dont le sujet vient de la même liste, et le code publie la décision. Au message suivant de Bob, un hook la transmet à son agent, qui corrige le message d'accueil.](docs/assets/conversation.fr.svg)

*Scène inventée : l'authentification n'existe pas encore dans au-courant. Pour voir de vrais agents se transmettre des décisions, dans une autre scène : [vidéo de Claude Code et GitHub Copilot côte à côte](docs/assets/demo-claude-copilot.fr.webm) (2 min 20, sans son).*

- **Rien à retenir.** Des hooks écoutent et préviennent, à chaque message et à chaque action.
- **Pas de bruit.** Une session n'entend parler que des sujets sur lesquels elle travaille.
- **Pas de désordre.** Le modèle n'écrit jamais dans l'espace partagé : il choisit dans une liste fermée ou remplit un formulaire, et le code fait le reste.

> **Prototype.** L'espace fourni est un fichier local : il relie les sessions d'une seule machine.

## Est-ce que ça marche ?

Bob prépare une sortie pour le 12 janvier. Dans une autre session, Alice la repousse au 16 mars. Bob demande ensuite le détail de la dernière semaine.

| | L'agent de Bob planifie |
|---|---|
| Sans au-courant (1 essai) | Le 12 janvier |
| **Avec au-courant (3 essais sur 3)** | **Le 16 mars, en expliquant pourquoi** |

C'est encourageant, pas concluant : peu d'essais, sur un cas construit pour l'occasion. [Lire les essais](docs/fr/explication/premier-essai.md), y compris ce qu'ils ne montrent pas.

## En vidéo

La scène de `make demo-full` : Alice dans Claude Code, Bob dans GitHub Copilot CLI.

[![Enregistrement de la démo. À gauche, Alice décide dans Claude Code que la démo d'au-courant se fera en direct, en 3 minutes, sans diaporama. À droite, Bob demande à GitHub Copilot CLI si l'invitation est toujours juste : l'agent la corrige, avec en gras ce qui vient d'Alice. Alice passe ensuite la durée à 5 minutes, et l'invitation finale en tient compte. En dessous, le classifieur et l'espace de tuples, où les décisions remplacées sont grisées.](docs/assets/demo-claude-copilot.fr.webp)](docs/assets/demo-claude-copilot.fr.webm)

*2 min 20, sans son. Cliquez pour la vidéo complète.*

## Installer

```sh
go install .
```

- [**Premiers pas**](docs/fr/tutoriel/premiers-pas.md) : jouez vous-même les deux sessions dans un terminal, sans lancer d'agent.
- [**Installer dans un dépôt**](docs/fr/guides/installer-dans-un-depot.md) : trois petits fichiers, puis parlez à Claude Code comme d'habitude.

## Comment ça marche

Les sessions ne s'envoient pas de messages. Elles publient des *tuples* dans un espace commun, et chacune y trouve ce qui la concerne. L'idée vient de [Linda](https://blog.owulveryck.info/2017/02/03/linda-31yo-with-5-starving-philosophers....html), un langage de coordination des années 1980.

| Étape | Qui | Déterministe ? |
|---|---|---|
| Agir au bon moment | Un **hook** | Oui |
| Reconnaître le sujet, repérer une décision | Le **classifieur**, dans une liste fermée | Selon le classifieur ; toujours mesurable |
| Écrire l'annonce en une phrase | L'**agent**, à travers un formulaire | Non |
| La vérifier, la signer, la dater, la publier | Le **cœur** | Oui |
| Trouver qui prévenir : même sujet, à l'identique | L'**espace** et le cœur | Oui |
| En tirer les conséquences | L'**agent** d'en face | Non |

**Le classifieur est un rôle, pas une technique.** Ce peut être un petit modèle « système 1 », qui réagit sans raisonner, ou un calcul déterministe : mots-clés, similarité cosinus. Claude Haiku est fourni ; sur 56 échanges inventés, il a retrouvé au moins 48 sujets sur 51 et les 25 annonces, sans fausse alerte, sur deux passages. N'importe quel programme peut le remplacer : [lequel choisir](docs/fr/guides/brancher-un-adaptateur.md#lequel-choisir).

**Pour du code, on peut s'en passer.** Un sujet peut avoir des chemins : le fichier édité suffit à le reconnaître, et la première édition est retenue jusqu'à ce que l'agent ait dit ce qu'il va faire.

## L'adapter à votre équipe

![Architecture hexagonale. Au centre, le cœur contient les règles. À gauche, ce qui l'appelle : hooks Claude Code, formulaire MCP, commande au-courant. À droite, quatre ports et leurs adaptateurs : l'espace, le classifieur, la source de sujets et la mémoire de session.](docs/assets/architecture.fr.svg)

Le cœur ne connaît ni Claude Code, ni Git, ni les fichiers. Vos tickets peuvent fournir les sujets, votre programme servir de classifieur, et votre backend relier toute une équipe : [brancher un adaptateur](docs/fr/guides/brancher-un-adaptateur.md).

## Et par rapport à AI-DLC ?

[Collaborative AI-DLC](https://github.com/aws-samples/sample-collaborative-ai-dlc), un exemple open source d'AWS, part du même constat : ce qui se décide dans une session se perd pour les autres. La réponse est différente.

| | Collaborative AI-DLC | au-courant |
|---|---|---|
| Ce que c'est | Une plateforme à déployer dans son compte AWS | Une commande et des hooks |
| Où travaillent les agents | Dans le cloud, lancés par un orchestrateur | Dans la session habituelle de chacun |
| Méthode | AI-DLC, des exigences à la PR, avec validations humaines | Aucune imposée |
| Ce qui passe d'un travail à l'autre | Des connaissances d'équipe, fournies au lancement d'une étape | Des décisions, transmises au message ou à l'action qui suit |
| Portée aujourd'hui | Une équipe | Une seule machine |

**Choisissez AI-DLC** pour faire travailler une équipe et ses agents dans un cadre commun, avec validations, traçabilité et suivi des coûts. **Choisissez au-courant** pour que des sessions indépendantes se tiennent informées pendant qu'elles travaillent, sans changer d'outil.

*D'après la documentation et le code d'AI-DLC en décembre 2026, sans l'avoir déployé.*

## Documentation

- **Apprendre** : [Premiers pas](docs/fr/tutoriel/premiers-pas.md)
- **Faire** : [Installer dans un dépôt](docs/fr/guides/installer-dans-un-depot.md) · [Brancher un adaptateur](docs/fr/guides/brancher-un-adaptateur.md)
- **Consulter** : [Tuples, outils, hooks et configuration](docs/fr/reference/reference.md)
- **Comprendre** : [Déterminisme et sémantique](docs/fr/explication/determinisme-et-semantique.md) · [Les premiers essais](docs/fr/explication/premier-essai.md)

## Licence

[MIT](LICENSE)
