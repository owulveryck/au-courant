# Écrire un backend

**Français** · [English](../../en/how-to/write-a-backend.md) · [README](../../../README.md)

Le reste du projet ne connaît que cette interface, dans le paquet `tuplespace` :

```go
type Space interface {
	Out(ctx context.Context, t Tuple) error
	Rd(ctx context.Context, p Pattern) (Tuple, error)
	In(ctx context.Context, p Pattern) (Tuple, error)
	Since(ctx context.Context, p Pattern, c Cursor) ([]Tuple, Cursor, error)
}
```

## Ce qu'il faut garantir

- **`In` est exclusif** : un tuple n'est retiré que par un seul appelant, même entre machines.
- **`Rd` et `In` attendent** qu'un tuple corresponde, ou que le contexte se termine.
- **`Since` ne manque rien et ne répète rien.** C'est le point délicat : si deux écritures se croisent, un tuple ne doit jamais apparaître *avant* un curseur déjà rendu. Un numéro d'ordre attribué à l'écriture ne suffit pas s'il devient visible dans le désordre. Une horloge non plus.
- **`Since` n'attend pas** : elle est appelée à chaque action de l'agent, elle doit donc aussi être rapide.

## Le vérifier

`spacetest` contrôle ces promesses. Dans les tests de votre paquet :

```go
func TestSpace(t *testing.T) {
	spacetest.Run(t, func(t *testing.T) func() tuplespace.Space {
		// un nouvel espace vide
		return func() tuplespace.Space { return /* un accès à cet espace */ }
	})
}
```

## Le brancher

Une seule fonction choisit le backend : `openRepo`, dans `repo.go`. Remplacez-y `local.Open`.

Pensez à ce que l'espace contient : des noms de branches, de fichiers, et des phrases écrites par des agents. Son accès doit être limité à ceux qui peuvent lire le dépôt.
