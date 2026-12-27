# Déterminisme et sémantique

**Français** · [English](../../en/explanation/determinism-and-semantics.md) · [README](../../../README.md)

Un LLM comprend ce qu'il lit, mais il ne fait pas deux fois la même chose. Un programme fait toujours la même chose, mais il ne comprend rien. `linda` repose sur un partage net entre les deux :

> **Le mécanisme est déterministe, le sens est laissé à l'agent.**

## Le problème des consignes

On peut écrire dans un prompt : « avant de modifier `auth/`, regarde si une autre branche y touche ». L'agent le fera souvent. Puis un jour, au milieu d'une longue session, il l'oubliera.

Ce jour-là, le conflit arrive à la PR. Et l'oubli ne se voit pas : rien ne distingue « personne n'y touche » de « je n'ai pas regardé ».

## Les hooks : retirer la décision à l'agent

Un hook est une commande que Claude Code lance lui-même à un moment précis de la session. L'agent ne choisit ni de l'appeler, ni de l'ignorer.

| Moment | Hook | Dans l'espace | Ce que l'agent n'a plus à penser |
|---|---|---|---|
| La session s'ouvre | `SessionStart` | `out` de la session, lecture de l'espace | Se signaler, regarder ce que font les autres |
| Une édition dans une zone | `PreToolUse` | `out` de `touche`, lecture des autres branches | Dire ce qu'il modifie, vérifier qui d'autre le modifie |
| La session se ferme | `SessionEnd` | `in` de la session, ménage | Retirer ce qui n'est plus vrai |

Le hook ne bloque pas l'édition. Il garantit que l'information **arrive** à l'agent. Ce que l'agent en fait relève du jugement : partir de l'autre branche, déclarer une dépendance, demander à l'utilisateur, ou continuer parce que les deux travaux sont indépendants.

## Quatre couches, de la plus sûre à la moins sûre

| Couche | Question | Qui répond | Fiabilité |
|---|---|---|---|
| Atomicité | Qui obtient le tuple ? | Git | Un seul gagnant |
| Déclenchement | Quand appelle-t-on Linda ? | Le hook | À chaque événement prévu |
| Forme | Ce tuple correspond-il au motif ? | `linda` | Comparaison exacte |
| Sens | Cette branche dépend-elle vraiment de l'autre ? | L'agent ou l'humain | Un jugement, qui peut être faux |

Chaque couche s'appuie sur celles du dessus. Une erreur de sens peut produire une mauvaise information, mais jamais deux détenteurs d'une même ressource.

## La sémantique : un type exact, un contenu libre

Prenons ce tuple :

```
("intention", "Alice", "va modifier l'API auth")
```

Les deux premiers champs servent à **retrouver** le tuple. Ils sont comparés à l'identique. Le dernier sert à **comprendre**. `linda` le transporte sans l'interpréter ; c'est l'agent qui verra que « va modifier l'API auth » concerne aussi son travail sur la page de connexion.

On pourrait vouloir un matching sémantique, où `in` retirerait un tuple « assez proche » de la demande. Nous l'écartons pour `in` :

- le retrait est **destructeur** : une ressemblance trompeuse ferait perdre le tuple à celui qui en avait besoin ;
- le résultat changerait d'un appel à l'autre, et on ne pourrait plus raisonner sur un verrou.

Pour la **lecture**, le risque est différent : une mauvaise correspondance ne détruit rien. La règle est donc :

> **On prend par la forme, on lit par le sens.**

Aujourd'hui, la lecture par le sens se fait simplement : le hook `SessionStart` donne les tuples à l'agent, qui juge lesquels le concernent. Une recherche sémantique dans l'outil serait une évolution possible, utile seulement si l'espace devient trop grand pour être lu en entier.

## Ce que « déterministe » ne veut pas dire

- **On ne peut pas prédire qui gagnera.** Si deux sessions réservent la même ressource, l'une des deux l'obtient, sans qu'on sache laquelle. Ce qui est garanti, c'est qu'il n'y en aura qu'une.
- **Le choix d'un tuple reste arbitraire** quand plusieurs correspondent. C'était déjà le cas dans Linda.
- **Un hook peut échouer.** Après un crash, `SessionEnd` ne s'exécute pas : c'est pour cela que les tuples des sessions et les réservations expirent. Et si le réseau est coupé, l'édition passe, avec un avertissement.
- **Un hook ne voit que ce qu'on lui montre.** Une commande `sed` lancée par l'agent ne passe pas par `PreToolUse` tel qu'il est configuré.

## Où placer la prochaine règle ?

Pour chaque nouvelle idée, posez-vous la question : **un programme peut-il décider sans comprendre ?**

- **Oui** : mettez-la dans un hook. « Cette branche modifie la zone `auth`. »
- **Non** : laissez-la à l'agent. « Cette dépendance est-elle réelle ? »

Souvent, il faut les deux : le hook apporte le fait, l'agent en tire une conclusion, et un humain peut la corriger.
