# Reserve a unique resource

[Français](../../fr/guides/reserver-une-ressource.md) · **English** · [README](../../../README.en.md)

Branches isolate code, not everything else. An issue, the next migration number, a test environment or a release can only go to one session at a time.

## Reserve, then give back

```sh
linda lock migration
linda unlock migration
```

Pick any name: the resource is created the first time it is used. If it is already taken, `lock` prints by whom and exits with code 1.

The reservation lasts one hour. To change that:

```sh
linda lock -ttl 4h test-env
```

After that time, someone else can take it, so a crash never blocks people forever.

## Protect a command

```sh
linda lock release && { echo "publishing the version"; linda unlock release; }
```

## See what is reserved

In the tuples, `tenu` means "held" and `libre` means "free".

```sh
linda ls tenu '?string' '?string' '?string'
```

## Free someone else's resource

`unlock` only accepts the same person on the same branch. If you cannot wait, first ask the person concerned, then:

```sh
linda inp tenu test-env '?string' '?string' && linda out libre test-env
```

Do keep the `&&`: putting a token back without having taken the reservation would create two of them, and two sessions could help themselves at once.
