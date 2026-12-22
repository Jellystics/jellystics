---
title: Mettre à jour
description: Mettre à jour Jellystics et son plugin, figer une version, et savoir ce qu'il advient de vos données pendant une mise à jour.
---

Mettre à jour Jellystics, c'est récupérer une image plus récente et recréer le conteneur. Votre historique se trouve
dans le volume PostgreSQL et il est conservé ; les modifications de la base sont appliquées automatiquement au
démarrage de la nouvelle version.

## Savoir quand une mise à jour sort

**Réglages → À propos** affiche la **Version installée** et la **Dernière version**, avec
**Rechercher des mises à jour**. Quand une version plus récente existe, la page indique **Mise à jour disponible**, et
**Télécharger la mise à jour** ouvre la dernière version sur GitHub, avec ses notes.

![Réglages À propos](shot:settings-about "Réglages → À propos : la version installée, la dernière version publiée et des liens.")

## Mettre à jour Jellystics

::: steps
### Créer une sauvegarde

Ouvrez **Réglages → Sauvegardes** et cliquez sur **Créer une sauvegarde**. En cas de problème, vous pourrez la
restaurer. Voir [sauvegarde et restauration](/docs/administration/backup-restore) pour le contenu d'une sauvegarde.

### Récupérer la nouvelle image

Dans le dossier de votre `docker-compose.yml` :

```bash
docker compose pull
```

### Recréer les conteneurs

```bash
docker compose up -d
```

Compose ne recrée que les conteneurs dont l'image a changé. Jellystics s'arrête quelques secondes ; les lectures en
cours sont reprises au relevé suivant, ou conservées par le plugin s'il est installé.

### Vérifier les journaux et la version

```bash
docker compose logs --tail 50 jellystics
```

Les journaux se terminent par `Jellystics listening on :3000`. **Réglages → À propos** affiche la nouvelle
**Version installée** et *À jour*.

### Nettoyer les anciennes images (facultatif)

```bash
docker image prune
```
:::

## Depuis la version 1.8.0 ou antérieure

Vérifiez ces points avant de récupérer une version plus récente :

- **Le conteneur ne s'exécute plus en root.** Jellystics s'exécute désormais avec l'uid `10001` et s'approprie
  `/app/data` (volume ou montage de dossier) au premier démarrage. Les fichiers qu'il lit, comme des certificats TLS de
  base de données, doivent être lisibles par cet utilisateur. Un fichier compose avec `user:` (ou `docker run --user`)
  n'est pas modifié.
- **Un `POSTGRES_PASSWORD` vide** faisait utiliser la base portant le nom de `POSTGRES_USER` (généralement `postgres`)
  au lieu de `POSTGRES_DB`. Si votre base n'a pas de mot de passe, définissez `POSTGRES_DB: postgres`, sinon Jellystics
  démarre sur une base vide.
- **PostgreSQL 18.7** remplace 18.1 dans le fichier compose. C'est une version mineure : changez l'étiquette et lancez
  `docker compose up -d` ; les données sont conservées.
- **Le `docker-compose.yml` du dépôt** ne publie plus PostgreSQL que sur `127.0.0.1`. Modifiez cette ligne si une autre
  machine doit joindre la base.

## Étiquettes d'image

| Étiquette | Contenu | À utiliser quand |
|---|---|---|
| `latest` | La dernière version stable. | Vous voulez les mises à jour avec `docker compose pull`. |
| `v1.7.0` (toute étiquette de version) | Exactement cette version. | Vous voulez choisir quand mettre à jour. Changez l'étiquette dans le fichier compose, puis faites un pull. |
| `beta` | La dernière bêta ou release candidate. | Vous voulez tester ce qui arrive. Pas pour votre serveur principal. |

```yaml title="docker-compose.yml (version figée)"
  jellystics:
    image: ghcr.io/jellystics/jellystics:v1.7.0
```

Les versions et leurs notes sont sur [GitHub](https://github.com/Jellystics/Jellystics/releases).

::: warning Ne mettez pas PostgreSQL à jour en changeant son étiquette
L'image `postgres:18.7` est le serveur de base de données. Une nouvelle version **majeure** de PostgreSQL (19, 20…) ne
sait pas lire les fichiers de la précédente : changer l'étiquette rendrait la base illisible. Gardez l'étiquette du
fichier compose, sauf si une note de version vous dit le contraire.
:::

## Mettre à jour le plugin

Jellyfin signale les mises à jour de plugins dans **Tableau de bord → Extensions**. Installez la mise à jour, puis
redémarrez Jellyfin. Pendant le redémarrage de Jellyfin, Jellystics marque le plugin comme ne synchronisant plus au
bout de 2 minutes et enregistre lui-même les lectures ; il rebascule dès que le plugin répond. Détails :
[installer le plugin](/docs/plugin/install#mettre-a-jour-le-plugin).

::: tip Mettez à jour les deux
Les nouvelles versions de Jellystics peuvent utiliser des données que seules les versions récentes du plugin
transmettent. Quand vous mettez à jour l'un, vérifiez si l'autre a aussi une mise à jour. La carte du plugin dans
**Réglages → Configuration** affiche la version du plugin et son **Schéma d'API** ; si le schéma n'est pas pris en
charge, la carte le signale.
:::

## Et ensuite

::: cards
- [Sauvegarde et restauration](/docs/administration/backup-restore) Gardez une copie de votre historique.
- [Dépannage](/docs/help/troubleshooting) Si quelque chose semble anormal après une mise à jour.
:::
