---
title: Premiers pas
description: Lancer la première synchronisation complète, planifier les tâches, choisir ce qui est suivi et vérifier que les lectures sont enregistrées.
---

Jellystics est installé et vous êtes connecté. Quelques minutes de réglages maintenant vous donnent un catalogue
complet, des synchronisations et des sauvegardes chaque nuit, et des statistiques fiables.

::: steps
### Lancer la première synchronisation complète

Jellystics ne copie pas de lui-même vos bibliothèques et vos utilisateurs juste après la configuration. Lancez-la à la
main :

1. Ouvrez **Réglages → Tâches**.
2. Sur **Full Jellyfin Sync**, cliquez sur **Exécuter**.
3. Suivez l'avancement dans **Sortie des tâches**, en bas de la page.

![Réglages des tâches](shot:settings-tasks "Réglages → Tâches : lancer une tâche à la main, la planifier avec une expression cron, suivre sa sortie.")

Une grosse bibliothèque prend quelques minutes. Une fois terminé, **Bibliothèques** et **Utilisateurs** dans le menu
listent vos contenus et vos utilisateurs Jellyfin.

::: tip Plus rapide : la palette de commandes
Appuyez sur <kbd>Ctrl</kbd> <kbd>K</kbd> (<kbd>⌘</kbd> <kbd>K</kbd> sur Mac) et choisissez **Synchroniser** pour lancer
la même synchronisation complète depuis n'importe où.
:::

### Enregistrer les planifications

Les tâches sont planifiées avec des expressions cron à 5 champs (`minute heure jour mois jour_semaine`) dans votre
fuseau horaire `TZ`.

| Tâche | Planification conseillée | Pourquoi |
|---|---|---|
| **Full Jellyfin Sync** | `0 0 * * *` (chaque nuit à minuit) | Garde le catalogue et les utilisateurs à jour. |
| **Recently Added Sync** | `0 * * * *` (toutes les heures) | Les nouveautés apparaissent dans l'heure. |
| **Backup** | `0 3 * * *` (chaque nuit à 3 h) | Une sauvegarde dans `/app/data/backups` chaque nuit. |

Pour chaque tâche, activez **Planifier** si besoin, vérifiez l'**Expression cron** et cliquez sur **Enregistrer**. Vous
devez voir *Planification enregistrée*.

::: warning Enregistrez une fois la planification de la synchronisation complète
Sur une nouvelle installation, la **Full Jellyfin Sync** nocturne n'est planifiée qu'une fois qu'un réglage de tâche a
été enregistré. Cliquez une fois sur **Enregistrer** sous son expression cron, même si vous gardez `0 0 * * *`.
:::

Laissez **Jellyfin Playback Reporting Plugin Sync** désactivée, sauf si vous voulez importer l'historique du plugin
officiel Playback Reporting : voir [Importer Playback Reporting](/docs/integrations/import-playback-reporting).

### Choisir ce qui est suivi

**Réglages → Configuration → Suivi** liste vos bibliothèques et vos utilisateurs. Désactivez ceux que Jellystics doit
ignorer, par exemple un compte de test ou une bibliothèque de vidéos de famille.

::: note
Les bibliothèques et utilisateurs non suivis sont ignorés par le suivi de Jellystics. Le plugin enregistre tout côté
Jellyfin : les lectures qu'il enregistre sont donc tout de même synchronisées.
:::

### Vérifier le fuseau horaire

La carte **Fuseau horaire**, en bas de **Réglages → Configuration**, affiche le fuseau utilisé par Jellystics. Si elle
indique `UTC` alors que vous n'êtes pas en UTC, ajoutez `TZ` au fichier compose et lancez `docker compose up -d`.

### Lancer une lecture

Lancez n'importe quel film ou épisode dans Jellyfin. En moins de 5 secondes, il apparaît sur la page **En direct**, avec
l'utilisateur, l'appareil, et s'il est lu directement ou transcodé.

![Page En direct](shot:live "La page En direct : chaque flux actif, sa méthode de lecture et son débit, et les lectures simultanées du jour.")

Arrêtez-le au bout d'une minute : la lecture apparaît dans **Historique**. Les lectures de moins de 30 secondes sont des
*clics*, pas des *vues* : elles ne comptent donc pas dans la plupart des graphiques.

### Installer le plugin (recommandé)

Pour un temps de lecture exact, les génériques passés, les événements de bibliothèque et une page
**Mes statistiques** pour chaque utilisateur : [installez le plugin](/docs/getting-started/install-plugin).
:::

## Pour aller plus loin

| Pour | Aller à |
|---|---|
| Récupérer votre historique du plugin officiel Playback Reporting | [Importer Playback Reporting](/docs/integrations/import-playback-reporting) |
| Être prévenu sur Discord quand une tâche échoue ou qu'une sauvegarde est faite | [Webhooks](/docs/integrations/webhooks) |
| Recevoir une notification sur votre téléphone quand quelqu'un lance un film | [Notifications push](/docs/integrations/push-notifications) |
| Brancher Prometheus et Grafana | [Prometheus](/docs/integrations/prometheus) |
| Ouvrir le tableau de bord depuis l'extérieur | [Reverse proxy](/docs/administration/reverse-proxy) |

## Et ensuite

::: cards
- [Se repérer](/docs/dashboard/navigation) Menu, sélecteur de période, recherche et raccourcis.
- [La vue d'ensemble](/docs/dashboard/overview) Lire la page principale.
- [Sauvegardes](/docs/administration/backup-restore) Ce qui est sauvegardé et comment restaurer.
:::
