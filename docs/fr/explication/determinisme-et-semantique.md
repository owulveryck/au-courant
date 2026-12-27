# Déterminisme et sémantique

**Français** · [English](../../en/explanation/determinism-and-semantics.md) · [README](../../../README.md)

Un LLM comprend ce qu'il lit, mais il ne fait pas deux fois la même chose. Un programme fait toujours la même chose, mais il ne comprend rien. `linda` repose sur un partage net entre les deux :

> **Le mécanisme est déterministe, le sens est laissé à l'agent.**

## Le problème des consignes

On peut écrire dans un prompt : « avant de modifier `auth/`, vérifie que personne n'y travaille ». L'agent le fera souvent. Puis un jour, au milieu d'une longue session, il l'oubliera.

Pour la qualité d'un texte, « souvent » suffit. Pour un verrou, non : un verrou respecté neuf fois sur dix n'est pas un verrou.

## Les hooks : retirer la décision à l'agent

Un hook est une commande que Claude Code lance lui-même à un moment précis de la session. L'agent ne choisit ni de l'appeler, ni de l'ignorer.

| Moment | Hook | Primitive Linda | Ce que l'agent n'a plus à penser |
|---|---|---|---|
| La session s'ouvre | `SessionStart` | `out` de la session, lecture de l'espace | Se signaler, regarder ce que font les autres |
| Avant une édition | `PreToolUse` | `in` du jeton `libre`, `out` du verrou `tenu` | Vérifier que la zone est disponible |
| La session se ferme | `SessionEnd` | `in` du verrou, `out` du jeton | Rendre la zone |

Si la zone est prise, le hook sort avec le code 2 : Claude Code refuse l'édition et transmet la raison à l'agent. Celui-ci peut alors réfléchir à quoi faire d'autre. La règle est appliquée par la machine, la réaction est laissée à l'intelligence.

## Quatre couches, de la plus sûre à la moins sûre

| Couche | Question | Qui répond | Fiabilité |
|---|---|---|---|
| Atomicité | Qui obtient le tuple ? | Git | Un seul gagnant |
| Déclenchement | Quand appelle-t-on Linda ? | Le hook | À chaque événement prévu |
| Forme | Ce tuple correspond-il au motif ? | `linda` | Comparaison exacte |
| Sens | Cette PR dépend-elle vraiment de la 12 ? | L'agent ou l'humain | Un jugement, qui peut être faux |

Chaque couche s'appuie sur celles du dessus. Une erreur de sens peut produire une mauvaise information, mais jamais deux détenteurs d'une même zone.

## La sémantique : un type exact, un contenu libre

Prenons ce tuple :

```
("intention", "Alice", 42, "modifie l'API auth")
```

Les trois premiers champs servent à **retrouver** le tuple. Ils sont comparés à l'identique. Le dernier sert à **comprendre**. `linda` le transporte sans l'interpréter ; c'est l'agent qui verra que « modifie l'API auth » concerne aussi son travail sur la page de connexion.

On pourrait vouloir un matching sémantique, où `in` retirerait un tuple « assez proche » de la demande. Nous l'écartons pour `in` :

- le retrait est **destructeur** : une ressemblance trompeuse ferait perdre le tuple à celui qui en avait besoin ;
- le résultat changerait d'un appel à l'autre, et on ne pourrait plus raisonner sur un verrou.

Pour la **lecture**, le risque est différent : une mauvaise correspondance ne détruit rien. La règle est donc :

> **On prend par la forme, on lit par le sens.**

Aujourd'hui, la lecture par le sens se fait simplement : le hook `SessionStart` donne les tuples à l'agent, qui juge lesquels le concernent. Une recherche sémantique dans l'outil serait une évolution possible, utile seulement si l'espace devient trop grand pour être lu en entier.

## Ce que « déterministe » ne veut pas dire

- **On ne peut pas prédire qui gagnera.** Si deux sessions demandent la même zone, l'une des deux l'obtient, sans qu'on sache laquelle. Ce qui est garanti, c'est qu'il n'y en aura qu'une.
- **Le choix d'un tuple reste arbitraire** quand plusieurs correspondent. C'était déjà le cas dans Linda.
- **Un hook peut échouer.** Après un crash, `SessionEnd` ne s'exécute pas : c'est pour cela que les verrous ont un bail. Et si le réseau est coupé, l'édition passe, avec un avertissement.
- **Un hook ne voit que ce qu'on lui montre.** Une commande `sed` lancée par l'agent ne passe pas par `PreToolUse` tel qu'il est configuré.

## Où placer la prochaine règle ?

Pour chaque nouvelle idée, posez-vous la question : **un programme peut-il décider sans comprendre ?**

- **Oui** : mettez-la dans un hook. « Une PR doit déclarer ses dépendances, même pour dire qu'il n'y en a pas. »
- **Non** : laissez-la à l'agent. « Cette dépendance est-elle réelle ? »

Souvent, il faut les deux : le hook exige que la réponse existe, l'agent la fournit, et un humain peut la corriger.
