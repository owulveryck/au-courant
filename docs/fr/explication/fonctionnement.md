# Comment ça marche, et les limites

**Français** · [English](../../en/explanation/how-it-works.md) · [README](../../../README.md)

## Un tuple est une ref Git

Une branche est un nom qui pointe vers un commit. Un tuple est ici un nom, sous `refs/linda/`, qui pointe vers un petit fichier JSON. Ces refs ne sont pas des branches : un `git clone` ou un `git fetch` ordinaire ne les récupère pas.

## Pourquoi `in` est sûr

Pour retirer un tuple, `linda` demande au dépôt distant : « supprime cette ref, à condition qu'elle vaille toujours ceci ». Git traite les demandes sur une même ref l'une après l'autre. La première réussit ; les suivantes échouent, car la ref n'existe plus, et ces sessions cherchent un autre tuple.

## Pourquoi un crash ne perd pas une zone

Avec le Linda classique, on prendrait `("libre", "auth")`, puis on poserait `("tenu", "auth", ...)`. Un crash entre les deux ferait disparaître la zone. Ici, les deux changements partent dans un seul push atomique : soit les deux ont lieu, soit aucun.

Un crash *pendant* le travail laisse la zone tenue. C'est le rôle du bail : passé ce délai, une autre session peut la reprendre.

## Pourquoi ne pas interroger l'espace à chaque édition

Chaque consultation passe par le réseau. Une session se fie donc à son bail tant qu'il en reste plus de la moitié. En contrepartie, si quelqu'un libère sa zone de force, elle ne s'en aperçoit pas tout de suite.

## Pourquoi une panne ne bloque pas

Si le dépôt distant est injoignable, le hook avertit et laisse passer l'édition. Un conflit de temps en temps coûte moins cher qu'une équipe arrêtée. Le verrou est une aide à la coordination, pas une barrière de sécurité.

## Les limites

- **Le shell contourne le verrou.** Seuls les outils d'édition passent par le hook, pas un `sed` lancé par l'agent.
- **Le verrou porte sur l'édition, pas sur le merge.** La zone est rendue à la fin de la session, même si la PR n'est pas mergée. Une autre session peut alors partir d'une branche qui n'a pas ces changements.
- **Les horloges comptent.** Les baux comparent l'heure des machines, qui doivent être à peu près à l'heure.
- **Pas de notification.** `in` et `rd` interrogent le dépôt toutes les 5 secondes.
- **Les tuples sont lisibles** par toute personne qui peut lire le dépôt. N'y mettez aucun secret.
- **Les tuples sont du texte lu par des agents.** Le hook les présente comme des données et non comme des consignes, ce qui réduit le risque d'instructions malveillantes sans l'éliminer.
- **GitHub n'a pas été testé**, ni le comportement avec beaucoup de tuples.
