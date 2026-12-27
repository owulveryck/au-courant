# Write a backend

[Français](../../fr/guides/ecrire-un-backend.md) · **English** · [README](../../../README.en.md)

The rest of the project knows only this interface, in the `tuplespace` package:

```go
type Space interface {
	Out(ctx context.Context, t Tuple) error
	Rd(ctx context.Context, p Pattern) (Tuple, error)
	In(ctx context.Context, p Pattern) (Tuple, error)
	Since(ctx context.Context, p Pattern, c Cursor) ([]Tuple, Cursor, error)
}
```

## What to guarantee

- **`In` is exclusive**: a tuple is withdrawn by a single caller, even across machines.
- **`Rd` and `In` wait** until a tuple matches, or the context ends.
- **`Since` misses nothing and repeats nothing.** This is the tricky part: if two writes cross, a tuple must never appear *before* a cursor already returned. A sequence number assigned at write time is not enough if numbers become visible out of order. Neither is a clock.
- **`Since` does not wait**: it is called at every action of the agent, so it must also be fast.

## Check it

`spacetest` checks these promises. In your package's tests:

```go
func TestSpace(t *testing.T) {
	spacetest.Run(t, func(t *testing.T) func() tuplespace.Space {
		// a new empty space
		return func() tuplespace.Space { return /* a handle on that space */ }
	})
}
```

## Plug it in

A single function chooses the backend: `openRepo`, in `repo.go`. Replace `local.Open` there.

Think about what the space contains: names of branches and files, and sentences written by agents. Access to it should be limited to those who can read the repository.
