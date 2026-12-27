# Débloquer une zone

**Français** · [English](../../en/how-to/unblock-a-zone.md) · [README](../../../README.md)

Une édition est refusée et vous voulez reprendre la zone `auth`.

## Voir qui la tient

```sh
linda ls tenu auth '?string' '?string'
```

- **Un tuple s'affiche** : la session travaille peut-être encore. Demandez d'abord à la personne nommée de la fermer.
- **Rien ne s'affiche** : le bail a expiré, ou la zone est libre. Relancez simplement l'édition.

## Forcer la libération

Si la session a planté et que vous ne pouvez pas attendre la fin du bail, prenez le verrou, puis remettez le jeton :

```sh
linda inp tenu auth '?string' '?string' && linda out libre auth
```

Gardez bien le `&&` : remettre un jeton sans avoir pris le verrou en créerait deux, et deux sessions pourraient éditer la zone.

⚠️ Si la session était encore vivante, elle peut continuer à éditer jusqu'à la moitié de son bail, sans consulter l'espace.

## « pas de jeton pour la zone »

1. Lancez `linda init` : la zone vient peut-être d'être ajoutée.
2. Si le message persiste, le jeton a été retiré à la main. Vérifiez que `linda ls tenu auth '?string' '?string'` et `linda ls libre auth` n'affichent rien, puis lancez `linda out libre auth`.

## Nettoyer après des crashs

```sh
linda gc
```

Cette commande supprime les tuples expirés et libère les zones dont le bail est terminé. Ce n'est pas indispensable : un bail expiré n'empêche déjà plus personne d'éditer.
