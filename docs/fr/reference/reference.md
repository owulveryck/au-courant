# Tuples, outils, hooks et configuration

**Français** · [English](../../en/reference/reference.md) · [README](../../../README.fr.md)

## Tuples

Ce que disent et font les sessions a toujours la même forme : `(genre, session, branche, sujet, texte, heure)`.

| Genre | Écrit par | Texte | Disparaît |
|---|---|---|---|
| `intention` | L'outil `declare_intent` | Ce que la session va faire | À la fin de la session |
| `décision` | L'outil `declare_decision` | La décision ou le fait annoncé | Jamais |
| `abonnement` | Le code, quand la session parle d'un sujet ou le déclare | Vide | À la fin de la session |
| `modif` | Le hook, après une édition | Le chemin du fichier | Jamais |
| `remplacement` | Le code, quand une décision en annule une autre | Les références de l'ancienne et de la nouvelle | Jamais |

Une décision a une **référence** de six caractères, calculée sur son contenu. Une décision remplacée reste dans l'espace, mais n'est plus transmise.

Un **signe de vie** est un tuple `("présence", session, heure)`, écrit au plus toutes les 5 minutes par une session qui suit un sujet, et retiré à sa fin. Au bout de 30 minutes sans rien, ses intentions et abonnements sont présentés comme ceux d'une session « inactive depuis… ».

Un sujet ouvert avec `au-courant subject open` est un tuple `("sujet", nom, description)`. S'il vient d'une autre machine, c'est là-bas qu'il se ferme. Hors de Git, la branche est vide.

## Outils

| Outil | Champs |
|---|---|
| `declare_intent` | `sujet`, `pourquoi` |
| `declare_decision` | `sujet`, `decision`, `remplace` |

`sujet` doit être dans la liste du moment. Le texte fait de 1 à 300 caractères ; les retours à la ligne sont remplacés par des espaces. Tout autre champ est refusé. `remplace` est la liste des références annulées, vide si aucune. Une référence qui n'est pas en vigueur sur ce sujet est signalée à l'agent, et la décision est publiée quand même.

L'outil valide seulement, et le dit. C'est le hook `PostToolUse` qui publie, puis le confirme à l'agent : « Intention publiée » ou « Décision publiée ». En cas d'échec, il lui dit « NON PUBLIÉ », avec la raison.

## Hooks

`au-courant hook` lit l'événement sur son entrée standard.

| Événement | Effet |
|---|---|
| `SessionStart` | Rappelle les règles, montre les intentions et décisions des autres |
| `UserPromptSubmit` | Fait reconnaître les sujets du message, y abonne la session, montre les nouveautés |
| `PreToolUse` | Retient l'édition si le fichier dépend d'un sujet non déclaré, ou si une décision non lue vient d'arriver ; sinon, montre les nouveautés |
| `PostToolUse` | Publie une `modif` ou une déclaration. Si l'agent a lu un fichier avec `Read`, abonne la session à son sujet. Puis montre les nouveautés |
| `Stop` | Fait juger l'échange entier et abonne la session à ses sujets. Retient l'agent une seule fois s'il n'a pas lu une décision, ou s'il semble avoir oublié une annonce. Si l'échange compte mais n'entre dans aucun sujet, prévient la personne |
| `SessionEnd` | Retire les intentions et les abonnements de la session |

Les **nouveautés** sont les tuples des autres sessions, sur les sujets auxquels la session est abonnée, qu'elle n'a pas encore vus. S'abonner à un sujet montre aussi tout ce qui en a déjà été dit.

Un hook peut être tué avant que l'agent ait sa réponse : ce qu'il avait à dire est alors redit au premier événement qui arrive plus de 20 secondes après. En cas de doute, l'agent entend une chose deux fois plutôt que jamais.

| Code de sortie | Sens |
|---|---|
| 0 | L'action continue. Une déclaration non publiée est signalée à l'agent |
| 1 | `au-courant` a un problème et le signale ; l'action continue |
| 2 | Édition retenue, ou annonce demandée ; la raison est donnée à l'agent |

## Commandes

| Commande | Effet |
|---|---|
| `au-courant hook` | Traite un événement |
| `au-courant mcp` | Sert les outils |
| `au-courant subject` | Affiche les sujets suivis |
| `au-courant subject open NOM DESCRIPTION` | Ouvre un sujet |
| `au-courant subject close NOM` | Ferme un sujet ouvert ainsi ; ce qui en a été dit reste |
| `au-courant share` | Dit si l'espace est partagé avec d'autres machines, et comment s'est passé le dernier échange |
| `au-courant share on [--public] [DEPOT]` | Le partage par un dépôt distant de Git : `origin` par défaut. `--public` est exigé si GitHub montre ce dépôt à tout le monde |
| `au-courant share now` | Envoie et reçoit tout de suite |
| `au-courant share off` | Arrête, et retire du dépôt distant ce que cette machine partageait |
| `au-courant eval DOSSIER` | Mesure le classifieur sur `subjects.json` et `exchanges.jsonl` |
| `au-courant ls` | Affiche ce que les sessions ont dit et fait, et signale les lignes illisibles de l'espace, qui sont ignorées |
| `au-courant ls décision '?' '?' auth '?' '?'` | Affiche les tuples qui correspondent |

Un motif a autant de champs que le tuple. `'?'` accepte toute valeur ; gardez les guillemets, le shell interprète le `?`.

## Configuration

`.au-courant.json`, à la racine du dépôt : `subjects` est une liste de `{"name", "description", "paths", "follows"}`, où `paths` et `follows` sont facultatifs. `follows` nomme les sujets dont celui-ci dépend : qui s'y abonne est aussi abonné à eux, mais pas à ceux qu'ils suivent à leur tour. `au-courant subject` signale un nom inconnu. Un chemin terminé par `/` couvre un dossier entier. Sinon, c'est un motif où `*` ne traverse pas les `/`. Le premier sujet qui couvre un fichier l'emporte. Sans aucun sujet, `au-courant` ne fait rien.

| Variable | Rôle |
|---|---|
| `AUCOURANT_CLASSIFIER` | `claude`, ou une commande : modèle ou calcul déterministe. Absente : seuls les fichiers permettent de reconnaître un sujet |
| `AUCOURANT_SUBJECTS` | Une commande qui fournit d'autres sujets |
| `AUCOURANT_SPACE` | Fichier de l'espace local. Par défaut `.git/au-courant/space.jsonl`, commun aux worktrees du clone, ou `.au-courant/space.jsonl` hors de Git |

Le format des commandes est dans [Brancher un adaptateur](../guides/brancher-un-adaptateur.md).
