# Brancher un adaptateur

**Français** · [English](../../en/how-to/plug-in-an-adapter.md) · [README](../../../README.fr.md)

Le cœur ne connaît que des interfaces. Un classifieur ou une source de sujets se branche **sans écrire de Go** : n'importe quel programme convient. Un espace demande du code.

## Un classifieur

Donnez sa commande dans `AUCOURANT_CLASSIFIER`. Elle est lancée à chaque échange et reçoit sur son entrée standard :

```json
{"exchange": {"user": "On sort en mars.", "assistant": "C'est noté."},
 "subjects": [{"name": "lancement", "description": "mise sur le marché"}]}
```

`assistant` est absent quand la personne vient de parler. Elle répond sur sa sortie standard :

```json
{"subjects": ["lancement"], "impact": true}
```

- `subjects` : des noms **pris dans la liste reçue**. Tout autre nom est refusé et signalé.
- `impact` : vrai si l'échange établit quelque chose de nouveau qui peut changer le travail des autres, **même si `subjects` est vide** : la personne est alors invitée à ouvrir un sujet.

Au bout de 12 secondes, l'appel est abandonné et le travail continue.

### Lequel choisir

Le classifieur est un rôle, pas une technique. Le cœur vérifie seulement que les sujets viennent de la liste.

| Classifieur | Même message, même verdict ? | Convient quand |
|---|---|---|
| Petit modèle « système 1 » (`claude`, ou un modèle local) | Non garanti | On parle librement, avec des mots imprévus, et il faut repérer les décisions |
| Similarité cosinus entre le message et les descriptions | Oui, à modèle de vecteurs et seuil fixes | Les sujets sont bien distincts ; il faut régler un seuil |
| Mots-clés, nuage de mots | Oui | Le vocabulaire est stable et propre à chaque sujet ; rien ne doit sortir de la machine |

Un classifieur par mots communs, complet :

```python
import json, re, sys

def mots(texte):
    return set(re.findall(r"\w{5,}", texte.lower()))

entree = json.load(sys.stdin)
dit = mots(entree["exchange"]["user"])
sujets = [s["name"] for s in entree["subjects"] if dit & mots(s["name"] + " " + s.get("description", ""))]
json.dump({"subjects": sujets, "impact": False}, sys.stdout)
```

Sur les 56 échanges de `eval/`, avec le message seul pour les sujets :

| | Sujets retrouvés | Échanges avec un sujet en trop | Annonces détectées | Durée d'un appel |
|---|---|---|---|---|
| Claude Haiku (2 passages) | 48 et 50 sur 51 | 2 et 1 | 25 sur 25 | environ 2 s |
| Mots communs (ci-dessus) | 20 sur 51 | 2 | aucune | moins de 0,1 s |
| Cosinus sur des suites de 4 lettres, seuil 0,12 | 20 sur 51 | 7 | aucune | moins de 0,1 s |

Ces deux calculs sont rudimentaires, et comparent aux seules descriptions, sans vocabulaire ajouté. Une similarité sur des *embeddings* n'a pas été mesurée.

**`impact` est la partie difficile** : « on sort en mars » et « et si on sortait en mars ? » ont presque les mêmes mots. Un classifieur déterministe peut toujours répondre `false`. On perd alors le rappel en fin de réponse, pas les annonces : l'agent connaît la règle depuis l'ouverture de la session, mais rien ne rattrape son oubli.

On peut aussi les **combiner** dans un même programme : le calcul d'abord, le modèle seulement s'il ne trouve rien.

### Le mesurer

```sh
AUCOURANT_CLASSIFIER="mon-programme" au-courant eval eval/
```

La commande compare ses réponses à des échanges annotés et affiche les écarts. Le dossier `eval/` en contient 56, inventés. Ajoutez-y des cas de votre équipe : ce sont eux qui comptent. Surveillez d'abord les alertes injustifiées, elles dérangent tout le monde.

## Une source de sujets

Donnez sa commande dans `AUCOURANT_SUBJECTS`. Elle affiche la liste :

```json
[{"name": "lancement", "description": "mise sur le marché"}]
```

Par exemple, les tickets GitHub qui portent l'étiquette `sujet` :

```json
"env": {
  "AUCOURANT_SUBJECTS": "gh issue list --label sujet --json title,body --jq '[.[] | {name: .title, description: .body}]'"
}
```

Sa réponse est gardée une minute. Ces sujets s'ajoutent à ceux de `.au-courant.json` et à ceux ouverts avec `au-courant subject open`.

Les commandes viennent de l'environnement et jamais de `.au-courant.json` : ouvrir le dossier de quelqu'un d'autre ne doit pas lancer ses programmes.

## Un espace

C'est l'interface du paquet `tuplespace` :

```go
type Space interface {
	Out(ctx context.Context, t Tuple) error
	Rd(ctx context.Context, p Pattern) (Tuple, error)
	In(ctx context.Context, p Pattern) (Tuple, error)
	Since(ctx context.Context, p Pattern, c Cursor) ([]Tuple, Cursor, error)
}
```

### Ce qu'il faut garantir

- **`In` est exclusif** : un tuple n'est retiré que par un seul appelant, même entre machines.
- **`Rd` et `In` attendent** qu'un tuple corresponde, ou que le contexte se termine.
- **`Since` ne manque rien et ne répète rien.** C'est le point délicat : si deux écritures se croisent, un tuple ne doit jamais apparaître *avant* un curseur déjà rendu. Un numéro d'ordre attribué à l'écriture ne suffit pas s'il devient visible dans le désordre. Une horloge non plus.
- **`Since` n'attend pas** : elle est appelée à chaque action de l'agent, elle doit donc aussi être rapide.

`ErrElsewhere` est la seule exception admise : un espace réparti peut refuser à `In` un tuple publié sur une autre machine. C'est ce que fait [le partage par GitHub](installer-dans-un-depot.md#partager-avec-dautres-machines), qui suffit peut-être à votre besoin.

### Le vérifier

`spacetest` contrôle ces promesses. Dans les tests de votre paquet :

```go
func TestSpace(t *testing.T) {
	spacetest.Run(t, func(t *testing.T) func() tuplespace.Space {
		// un nouvel espace vide
		return func() tuplespace.Space { return /* un accès à cet espace */ }
	})
}
```

### Le brancher

Une seule fonction choisit le backend : `openWorkspace`, dans `workspace.go`. Remplacez-y `local.Open`.

Pensez à ce que l'espace contient : des noms de branches, de fichiers, et des phrases écrites par des agents. Son accès doit être limité à ceux qui peuvent lire le dépôt.
