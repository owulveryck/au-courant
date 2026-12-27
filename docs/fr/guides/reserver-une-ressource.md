# Réserver une ressource unique

**Français** · [English](../../en/how-to/reserve-a-resource.md) · [README](../../../README.md)

Les branches isolent le code, pas tout le reste. Une issue, le prochain numéro de migration, un environnement de test ou une release ne peuvent aller qu'à une session à la fois.

## Réserver, puis rendre

```sh
linda lock migration
linda unlock migration
```

Le nom est libre : la ressource est créée à sa première utilisation. Si elle est déjà prise, `lock` affiche par qui et sort avec le code 1.

La réservation dure une heure. Pour changer cette durée :

```sh
linda lock -ttl 4h env-test
```

Passé ce délai, quelqu'un d'autre peut la prendre : un crash ne bloque donc personne indéfiniment.

## Protéger une commande

```sh
linda lock release && { echo "je publie la version"; linda unlock release; }
```

## Voir ce qui est réservé

```sh
linda ls tenu '?string' '?string' '?string'
```

## Libérer la ressource de quelqu'un d'autre

`unlock` n'accepte que la même personne sur la même branche. Si vous ne pouvez pas attendre, demandez d'abord à la personne concernée, puis :

```sh
linda inp tenu env-test '?string' '?string' && linda out libre env-test
```

Gardez bien le `&&` : remettre un jeton sans avoir pris la réservation en créerait deux, et deux sessions pourraient se servir en même temps.
