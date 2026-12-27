# Installer dans un dépôt ou un dossier

**Français** · [English](../../en/how-to/install-in-a-repository.md) · [README](../../../README.fr.md)

La commande `au-courant` doit être dans le `PATH`. L'espace relie les sessions d'**une seule machine**, sauf si vous choisissez de [le partager par GitHub](#partager-avec-dautres-machines).

Un dépôt Git convient, mais n'est pas nécessaire : tout dossier avec un fichier `.au-courant.json` suffit, y compris pour ses sous-dossiers.

## 1. Choisir les sujets

Dans `.au-courant.json`, à la racine :

```json
{
  "subjects": [
    {"name": "lancement", "description": "date et périmètre de la mise sur le marché"},
    {"name": "auth", "description": "connexion et jetons", "paths": ["auth/"]}
  ]
}
```

- La **description** sert au classifieur : une phrase qui distingue ce sujet des autres.
- Les **chemins** (`paths`) sont facultatifs. Un sujet qui en a est aussi reconnu par les fichiers édités, et demande une déclaration avant la première édition. Lire un de ces fichiers suffit à suivre le sujet, sans rien déclarer.
- Les **dépendances** (`follows`) sont facultatives : avec `"follows": ["auth"]`, qui travaille sur ce sujet apprend aussi ce qui se décide sur `auth`. Utile quand un code en utilise un autre.

Pour ouvrir ou fermer un sujet en cours de route, sans toucher au fichier :

```sh
au-courant subject open salon "participation au salon de juin"
au-courant subject close salon
```

## 2. Déclarer l'outil

Dans `.mcp.json` :

```json
{"mcpServers": {"au-courant": {"command": "au-courant", "args": ["mcp"]}}}
```

Le nom `au-courant` est obligatoire : le hook reconnaît l'outil grâce à lui.

## 3. Brancher les hooks

Dans `.claude/settings.json` :

```json
{
  "env": {"AUCOURANT_CLASSIFIER": "claude"},
  "permissions": {"allow": ["mcp__au-courant__declare_intent"]},
  "hooks": {
    "SessionStart":     [{"hooks": [{"type": "command", "command": "au-courant hook", "timeout": 15}]}],
    "UserPromptSubmit": [{"hooks": [{"type": "command", "command": "au-courant hook", "timeout": 15}]}],
    "PreToolUse":       [{"matcher": "Edit|Write|NotebookEdit",
                          "hooks": [{"type": "command", "command": "au-courant hook", "timeout": 15}]}],
    "PostToolUse":      [{"hooks": [{"type": "command", "command": "au-courant hook", "timeout": 15}]}],
    "Stop":             [{"hooks": [{"type": "command", "command": "au-courant hook", "timeout": 15}]}],
    "SessionEnd":       [{"hooks": [{"type": "command", "command": "au-courant hook", "timeout": 15}]}]
  }
}
```

- **Uniquement du code ?** Retirez `AUCOURANT_CLASSIFIER`. Seuls les sujets avec des chemins seront reconnus, sans appel à un modèle.
- **Relire avant de publier.** Avec ces réglages, Claude Code vous montre chaque annonce de décision et attend votre accord. Pour vous en passer, autorisez `mcp__au-courant` en entier. C'est nécessaire pour une session sans interaction.

## 4. Vérifier

Ouvrez Claude Code dans le dossier, acceptez de lui faire confiance et d'utiliser le serveur `au-courant`, puis parlez d'un sujet. Dans un terminal :

```sh
au-courant ls
```

Un `abonnement` doit apparaître.

## Avec GitHub Copilot CLI

Copilot CLI lit lui-même `.claude/settings.json` et `.mcp.json`, une fois le dossier déclaré de confiance : la même installation sert aux deux agents, qui partagent alors le même espace. `au-courant hook` reconnaît tout seul lequel l'appelle. Essayé avec la version 1.0.129.

- **Le classifieur** : Copilot ignore le bloc `env` de ce fichier. Définissez `AUCOURANT_CLASSIFIER` dans votre shell. La valeur `claude` demande que Claude Code soit installé et connecté ; sinon, donnez [votre propre commande](brancher-un-adaptateur.md#un-classifieur).
- **L'autorisation** : lancez `copilot --allow-tool au-courant` pour que l'agent annonce sans demander à chaque fois.
- **En fin de réponse**, le message du hook apparaît dans la conversation comme si vous l'aviez tapé, précédé de `[au-courant]`.

N'ajoutez pas les mêmes hooks dans `.github/hooks/` : ils seraient lancés deux fois.

## Ce qui part vers le classifieur

À chaque message, le texte que vous écrivez, puis la réponse de l'agent, sont envoyés au classifieur (4 000 caractères au plus pour chacun : d'un texte plus long, seulement le début et la fin). Avec `claude`, ils vont au même fournisseur que la session. Avec un programme externe, c'est à vous de savoir où il les envoie. Dans l'espace, seuls entrent le sujet et les phrases déclarées.

## Plusieurs copies du dépôt

Les worktrees d'un même clone partagent l'espace. Pour relier plusieurs clones ou dossiers de la même machine, donnez-leur le même fichier avec `AUCOURANT_SPACE`.

## Partager avec d'autres machines

Le partage passe par le dépôt distant du projet, sur GitHub ou ailleurs. Il est **désactivé par défaut**, et chacun l'active dans son clone :

```sh
au-courant share on
```

Il n'y a ni serveur, ni compte à créer : c'est votre accès Git habituel. Il faut pouvoir pousser sur ce dépôt, et y accéder sans que Git pose de question (agent SSH ou identifiants enregistrés).

- **Ce qui part** : tout ce que les sessions disent et font ici, y compris avant l'activation : décisions, intentions, sujets, noms de fichiers et de branches. Vos messages et les réponses des agents ne partent pas.
- **Qui le lit** : tous ceux qui peuvent lire le dépôt. **Sur un dépôt public, c'est tout le monde** : `au-courant` refuse alors, sauf avec `--public`. La vérification n'a lieu qu'à l'activation, et seulement pour github.com : si vous rendez le dépôt public plus tard, pensez à `share off`.
- **Où** : une référence par machine, `refs/au-courant/v1/…`, à part des branches et des tags. Elle contient l'état présent, sans historique.
- **Quand** : une décision ou une intention part tout de suite, le reste toutes les 10 secondes environ. Chacun reçoit au même rythme, et au démarrage d'une session, qui attend cet échange (5 secondes au plus). Un petit processus s'en charge en arrière-plan, et s'arrête après 5 minutes sans action d'un agent.
- **Vos hooks Git s'appliquent.** Un `pre-push` qui contrôle ce qui sort voit aussi ces envois, et peut les refuser. S'il est lent, il ralentit le partage.
- **Hors ligne**, le travail continue, et le reste part au retour du réseau. `au-courant share` donne la dernière erreur.

`au-courant share off` retire tout du dépôt distant, et oublie ce qui venait des autres. Ce que quelqu'un a déjà lu ou copié ne se reprend pas, et GitHub peut garder quelque temps un contenu retiré : ne comptez pas dessus pour effacer un secret.

## Repartir de zéro

L'espace est le fichier `.git/au-courant/space.jsonl`, ou `.au-courant/space.jsonl` hors de Git. Le supprimer efface tout ce que les sessions se sont dit. Si l'espace est partagé, faites d'abord `au-courant share off`. Fermez-les avant.
