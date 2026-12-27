# Comment ça marche, et les limites

**Français** · [English](../../en/explanation/how-it-works.md) · [README](../../../README.md)

## Un tuple est une ref Git

Une branche est un nom qui pointe vers un commit. Un tuple est ici un nom, sous `refs/linda/`, qui pointe vers un petit fichier JSON. Ces refs ne sont pas des branches : un `git clone` ou un `git fetch` ordinaire ne les récupère pas.

## Pourquoi `in` est sûr

Pour retirer un tuple, `linda` demande au dépôt distant : « supprime cette ref, à condition qu'elle vaille toujours ceci ». Git traite les demandes sur une même ref l'une après l'autre. La première réussit ; les suivantes échouent, car la ref n'existe plus, et ces sessions cherchent un autre tuple.

## Pourquoi suivre des branches, et pas verrouiller des fichiers

Une première version verrouillait la zone pendant l'édition. C'était inutile : avec une branche ou un worktree par session, personne n'écrase le fichier de personne. Le conflit naît au **merge**, souvent après la fin de la session, quand le verrou était déjà rendu.

Ce que les branches font mal, c'est montrer. Elles cachent le travail en cours jusqu'à la PR. Le tuple `touche` corrige ce défaut : il appartient à la branche, et reste tant qu'elle n'est pas terminée.

## Comment une branche est-elle oubliée ?

Une branche absente du dépôt distant peut être toute neuve ou déjà supprimée. Linda note donc le moment où il la voit pour la première fois sur le dépôt distant. Ensuite, son absence veut dire qu'elle a été supprimée, et tout ce qui la concerne est retiré.

Le ménage se fait au début et à la fin de chaque session. Une branche poussée puis supprimée entre deux ménages n'est jamais vue : `linda done` la retire, ou le `ttl` finit par le faire.

## Pourquoi un crash ne bloque pas une ressource

Avec le Linda classique, on prendrait `("libre", "release")`, puis on poserait `("tenu", "release", ...)`. Un crash entre les deux ferait disparaître la ressource. Ici, les deux changements partent dans un seul push atomique. Et si le crash survient plus tard, la réservation expire.

## Pourquoi une panne ne bloque pas

Si le dépôt distant est injoignable, le hook avertit et laisse passer l'édition. Linda aide à se coordonner, ce n'est pas une barrière de sécurité.

## Les limites

- **Prévenir n'est pas empêcher.** Deux branches peuvent toujours entrer en conflit si l'agent ou l'humain ignore l'avertissement.
- **L'avertissement arrive avec la première édition**, pas avant : Claude Code joint le message du hook au résultat de l'édition. Les branches déjà connues à l'ouverture sont, elles, montrées dès le début de la session.
- **La zone est une approximation.** Deux branches peuvent toucher la même zone sans se gêner, ou se gêner à travers deux zones différentes.
- **Le shell n'est pas suivi.** Un `sed` lancé par l'agent ne passe pas par le hook.
- **Supprimée veut dire terminée.** Linda ne distingue pas une branche mergée d'une branche abandonnée.
- **Les horloges comptent.** Les baux comparent l'heure des machines, qui doivent être à peu près à l'heure.
- **Pas de notification.** `in` et `rd` interrogent le dépôt toutes les 5 secondes.
- **Les tuples sont lisibles** par toute personne qui peut lire le dépôt. N'y mettez aucun secret.
- **Les tuples sont du texte lu par des agents.** Le hook les présente comme des données et non comme des consignes, ce qui réduit le risque d'instructions malveillantes sans l'éliminer.
- **GitHub n'a pas été testé**, ni le comportement avec beaucoup de tuples.
