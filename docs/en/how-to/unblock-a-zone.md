# Unblock a zone

[Français](../../fr/guides/debloquer-une-zone.md) · **English** · [README](../../../README.en.md)

An edit is refused and you want to take over the `auth` zone. In the tuples, `tenu` means "held" and `libre` means "free".

## See who holds it

```sh
linda ls tenu auth '?string' '?string'
```

- **A tuple appears**: the session may still be working. First ask the person named to close it.
- **Nothing appears**: the lease has run out, or the zone is free. Simply retry the edit.

## Force the release

If the session crashed and you cannot wait for the lease to run out, take the lock, then put the token back:

```sh
linda inp tenu auth '?string' '?string' && linda out libre auth
```

Do keep the `&&`: putting a token back without having taken the lock would create two of them, and two sessions could edit the zone.

⚠️ If the session was still alive, it can go on editing for up to half its lease without querying the space.

## "pas de jeton pour la zone" (no token for the zone)

1. Run `linda init`: the zone may have just been added.
2. If the message persists, the token was removed by hand. Check that `linda ls tenu auth '?string' '?string'` and `linda ls libre auth` print nothing, then run `linda out libre auth`.

## Clean up after crashes

```sh
linda gc
```

This command deletes expired tuples and frees zones whose lease has run out. It is not essential: an expired lease already stops nobody from editing.
