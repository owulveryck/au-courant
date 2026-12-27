# Brancher un adaptateur

**Français** · [English](../../en/how-to/plug-in-an-adapter.md) · [README](../../../README.md)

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
- `impact` : vrai si l'échange établit quelque chose de nouveau qui peut changer le travail des autres.

Au bout de 12 secondes, l'appel est abandonné et le travail continue.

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
