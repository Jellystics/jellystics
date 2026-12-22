---
title: Sauvegarde et restauration
description: Créer, planifier, télécharger et restaurer des sauvegardes Jellystics, migrer vers un nouveau serveur et faire un dump complet de la base.
---

Votre historique de visionnage est la seule chose que Jellystics ne peut pas reconstruire : le catalogue revient avec
une synchronisation, pas les lectures. Cette page présente les deux façons de le protéger :

| | Sauvegarde Jellystics (JSON) | Dump de la base (`pg_dump`) |
|---|---|---|
| Créée depuis | **Réglages → Sauvegardes**, ou la tâche **Backup** | Une commande sur l'hôte |
| Contient | Bibliothèques, titres, saisons, épisodes, musique, utilisateurs, **toutes les lectures**, événements du plugin, lignes Playback Reporting pas encore importées | **Tout** : lectures, catalogue, réglages, clés d'API, webhooks, planifications, sessions |
| Se restaure dans | N'importe quel Jellystics, même s'il contient déjà des données (fusion) | Une base vide (remplacement) |
| Lit aussi | Les anciennes sauvegardes Jellystics et les sauvegardes **Jellystat** | — |
| Idéal pour | Des sauvegardes automatiques régulières, fusionner des historiques, venir de Jellystat | Migrer vers un nouveau serveur, reprise après sinistre |

::: tip Avec le plugin, vous avez une troisième copie
Le [plugin Jellystics](/docs/plugin/sync) garde dans Jellyfin sa propre copie de chaque lecture qu'il enregistre.
Utilisez une fois **Sauvegarder l'historique dans le plugin** pour y copier aussi les lectures que Jellystics a
enregistrées lui-même (suivi, imports).
:::

## Sauvegardes Jellystics

![Réglages, sauvegardes](shot:settings-backup "La liste des sauvegardes avec le menu d'actions d'une sauvegarde.")

### Créer une sauvegarde maintenant

::: steps
### Ouvrir les sauvegardes
**Réglages → Sauvegardes**.

### Cliquer sur Créer une sauvegarde
Le bouton affiche **Création…**, puis *Sauvegarde créée*. Le nouveau fichier apparaît dans la liste avec sa date et sa
taille.

### Vérifier le fichier
Le fichier est écrit dans le conteneur sous `/app/data/backups/`, nommé d'après la date, par exemple
`backup_2026-12-17 03-00-00.json`. Listez-le depuis l'hôte :

```bash
docker exec jellystics ls -lh /app/data/backups
```
:::

Le fichier est d'abord écrit sous un nom temporaire puis renommé une fois complet : une sauvegarde qui échoue en cours
de route ne laisse jamais de fichier cassé.

### Planifier une sauvegarde quotidienne

::: steps
### Ouvrir les tâches
**Réglages → Tâches**.

### Activer la planification de Backup
Activez **Planifier** pour **Backup**. La valeur par défaut `0 3 * * *` s'exécute chaque jour à 3 h (fuseau horaire du
serveur).

### Enregistrer
Cliquez sur **Enregistrer**. Pour être prévenu quand c'est fait, ajoutez un [webhook](/docs/integrations/webhooks)
Discord avec **Sauvegarde terminée**.
:::

::: warning Seules les 5 sauvegardes les plus récentes sont conservées
Après chaque nouvelle sauvegarde, Jellystics supprime tous les fichiers `.json` de `/app/data/backups` au-delà des 5
plus récents (par date de fichier). Copiez ailleurs les sauvegardes que vous voulez garder.
:::

### Copier les sauvegardes hors du serveur

Les sauvegardes sont dans le volume `jellystics-backup-data`, sur le même disque que la base. Copiez-les ailleurs
régulièrement :

```bash
mkdir -p ~/jellystics-backups
docker cp "jellystics:/app/data/backups/." ~/jellystics-backups/
```

ou téléchargez-en une depuis **Réglages → Sauvegardes** : ouvrez le menu **⋮** de la ligne → **Télécharger**.

::: danger Gardez les sauvegardes privées
Une sauvegarde contient l'historique de visionnage complet de chaque utilisateur de votre serveur. Conservez-la comme
une donnée personnelle.
:::

### Ce qu'une sauvegarde ne contient pas

Les réglages (URL et clé d'API Jellyfin, utilisateurs et bibliothèques non suivis), les planifications des tâches, les
clés d'API, les webhooks, les abonnements push et les sessions du tableau de bord. Après une restauration dans une
nouvelle installation, redéfinissez-les et lancez une **Full Jellyfin Sync**.

Des tables peuvent aussi être exclues des nouvelles sauvegardes par l'API (`GET /api/getBackupTables`,
`POST /api/setExcludedBackupTable`). Une table exclue est réellement absente du fichier : sans la table des lectures, la
sauvegarde ne contient aucun historique.

## Restaurer une sauvegarde

Une restauration **fusionne** la sauvegarde dans la base actuelle :

- les titres, utilisateurs et lectures de la sauvegarde écrasent les lignes de même identifiant ;
- les lectures de la sauvegarde qui correspondent à une lecture déjà enregistrée par une autre source (même personne,
  même titre, début à moins de 2 minutes d'écart, durée similaire) sont ignorées : une restauration ne crée donc jamais
  de doublons ;
- rien de ce qui n'est pas dans la sauvegarde n'est supprimé.

::: steps
### Ouvrir les sauvegardes
**Réglages → Sauvegardes**.

### Choisir la sauvegarde
Ouvrez le menu **⋮** de la sauvegarde → **Restaurer**.

### Confirmer
La fenêtre indique *Restaurer « backup_….json » écrase les données actuelles.* Cliquez sur **Restaurer**.

### Attendre la fin
*N lignes restaurées* s'affiche une fois les lignes écrites. Les statistiques sont ensuite rafraîchies en arrière-plan :
comptez une minute sur un gros historique. La restauration apparaît sous **Import JSON Backup** dans
[les journaux](/docs/administration/logs).

### Relire le plugin
Si le plugin est installé, Jellystics relit tout ce qu'il a enregistré après une restauration (automatiquement). Sa
version d'une lecture remplace la version restaurée.
:::

### Restaurer un fichier venant d'une autre machine

Pour restaurer une sauvegarde faite ailleurs (un autre Jellystics, ou Jellystat), placez le fichier dans le dossier des
sauvegardes du conteneur, puis restaurez-le depuis la liste :

::: steps
### Copier le fichier dans le conteneur
```bash
docker cp "backup_2026-12-01 03-00-00.json" "jellystics:/app/data/backups/"
```

Le fichier doit être lisible par l'utilisateur du conteneur (uid `10001`) : faites un `chmod 644` avant la copie si
nécessaire.

### Actualiser la page
**Réglages → Sauvegardes** : le fichier apparaît dans la liste.

### Le restaurer
**⋮** → **Restaurer**, comme ci-dessus.
:::

::: tip Ou téléversez-le
**Téléverser une sauvegarde** dans **Réglages → Sauvegardes** accepte un fichier `.json` : il apparaît dans la liste, prêt
à être restauré, téléchargé ou supprimé. Les fichiers téléversés sont conservés dans `/app/data/imports`, n’écrasent jamais
un fichier du même nom et ne comptent pas dans les 5 sauvegardes les plus récentes.
:::

### Venir de Jellystat

Une sauvegarde Jellystat est aussi un fichier JSON. Restaurez-la de la même façon : Jellystics reconnaît le format
Jellystat et lit ses bibliothèques, titres, utilisateurs et lectures. Lancez ensuite une **Full Jellyfin Sync** pour
compléter le catalogue.

## Dump complet de la base

Pour une copie complète (réglages compris), faites un dump de la base PostgreSQL. Avec le fichier compose par défaut
(conteneur de base `jellystics-db`, utilisateur `postgres`, base `jellystics`) :

::: steps
### Faire le dump de la base
```bash
docker exec jellystics-db pg_dump -U postgres -Fc jellystics > jellystics-$(date +%F).dump
```

### Vérifier le dump
```bash
ls -lh jellystics-*.dump
```
De quelques mégaoctets à quelques centaines, selon votre historique. Un fichier vide ou minuscule signifie que la
commande a échoué : lisez son erreur.
:::

### Restaurer un dump sur un nouveau serveur

::: steps
### Démarrer uniquement la base
Sur le nouveau serveur, avec le même fichier compose :

```bash
docker compose up -d jellystics-db
```

### Restaurer le dump
```bash
docker exec -i jellystics-db pg_restore -U postgres -d jellystics --clean --if-exists < jellystics-2026-12-17.dump
```

### Démarrer Jellystics
```bash
docker compose up -d
```
Utilisez le même `JWT_SECRET` qu'avant pour conserver les sessions du tableau de bord ; avec un nouveau, tout le monde
se reconnecte.

### Vérifier
Ouvrez le tableau de bord : l'historique, les réglages et les clés d'API sont revenus. Si Jellyfin a une nouvelle
adresse, mettez-la à jour dans **Réglages → Configuration**.
:::

::: warning Arrêtez Jellystics pendant une restauration
Ne restaurez jamais un dump pendant que Jellystics tourne sur cette base. Arrêtez-le d'abord :
`docker compose stop jellystics`.
:::

## Et ensuite

::: cards
- [Tâches](/docs/administration/tasks) Planifiez la tâche de sauvegarde.
- [Webhooks](/docs/integrations/webhooks) Recevez un message Discord après chaque sauvegarde.
- [Mettre à jour Jellystics](/docs/getting-started/update) Faites une sauvegarde avant chaque mise à jour.
:::
