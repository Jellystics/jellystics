---
title: Tâches planifiées
description: Les quatre tâches de Jellystics, ce que fait chacune, comment les lancer maintenant, comment les planifier avec cron, et les traitements qui tournent toujours en arrière-plan.
---

Les tâches gardent le catalogue de Jellystics aligné sur Jellyfin et font les sauvegardes. Ouvrez
**Réglages → Tâches**.

![Réglages, tâches](shot:settings-tasks "Les quatre tâches avec leur dernière exécution, l'interrupteur de planification et l'expression cron.")

Les noms des tâches restent en anglais dans l'interface.

## Les quatre tâches

| Tâche | Ce qu'elle fait | Planification par défaut |
|---|---|---|
| **Full Jellyfin Sync** | Lit tous les utilisateurs, bibliothèques, films, séries, saisons, épisodes, albums et pistes de Jellyfin. Marque comme archivé ce qui a été supprimé de Jellyfin. L'exécution planifiée rafraîchit ensuite le cache de géolocalisation IP. | Chaque jour à minuit (`0 0 * * *`). Toujours active. |
| **Recently Added Sync** | Lit les utilisateurs, les bibliothèques et les **100 derniers contenus** de chaque bibliothèque. Rapide : utilisez-la pour voir rapidement les nouveaux titres. | Toutes les heures (`0 * * * *`), **désactivée** tant que vous ne l'activez pas. |
| **Backup** | Écrit un fichier de sauvegarde. Voir [sauvegarde et restauration](/docs/administration/backup-restore). | Chaque jour à 3 h (`0 3 * * *`), **désactivée** tant que vous ne l'activez pas. |
| **Jellyfin Playback Reporting Plugin Sync** | Importe l'historique du plugin officiel Playback Reporting via l'API Jellyfin. Ignorée quand le plugin Jellystics est détecté (le plugin importe lui-même cet historique). | Chaque jour à 4 h (`0 4 * * *`), **désactivée** tant que vous ne l'activez pas. |

Seules les bibliothèques de type films, séries et musique sont synchronisées. Les autres sont ignorées (la sortie de la
tâche indique *Skipping library … not tracked*).

::: tip La synchronisation n'enregistre pas les lectures
Les lectures sont enregistrées en continu par le [plugin](/docs/plugin/tracking) ou par le suivi intégré,
indépendamment des tâches. La synchronisation apporte le catalogue (titres, durées, genres, tailles) et les
utilisateurs. Activez **Recently Added Sync** si vous ajoutez souvent des titres et voulez des pages de bibliothèque à
jour dans l'heure.
:::

## Lancer une tâche maintenant

::: steps
### Ouvrir les tâches
**Réglages → Tâches**.

### Cliquer sur Exécuter
Cliquez sur **Exécuter** à côté de la tâche. Un message *Tâche démarrée* apparaît, et le bouton devient un badge
**En cours**.

### Suivre la sortie
La carte **Sortie des tâches**, en bas, affiche en direct ce que fait la tâche, par exemple :

```txt
[Full Jellyfin Sync] Task started
[0%] Starting full Jellyfin sync...
[5%] Syncing users...
[15%] Found 4 libraries.
[15%] Syncing library: Movies (movies)...
[92%] Refreshing statistics views...
[100%] Full sync complete in 48213ms.
[Full Jellyfin Sync] Task completed in 48220ms
```

### Vérifier le résultat
À la fin, la ligne affiche **Dernière exécution** avec la date. Une exécution en échec apparaît en rouge dans
[les journaux](/docs/administration/logs).
:::

Vous pouvez aussi lancer une **Full Jellyfin Sync** depuis n'importe où avec <kbd>Ctrl</kbd> <kbd>K</kbd> →
**Synchroniser**.

::: warning Une tâche à la fois
Jellystics exécute une seule tâche à la fois. Une tâche lancée pendant qu'une autre tourne est ignorée sans message :
attendez que le badge **En cours** disparaisse, puis relancez-la. Le badge s'affiche sur toutes les tâches tant que
l'une d'elles tourne.
:::

## Planifier une tâche

::: steps
### Activer la planification
Pour **Recently Added Sync**, **Backup** et **Jellyfin Playback Reporting Plugin Sync**, activez **Planifier**. La
**Full Jellyfin Sync** n'a pas d'interrupteur : elle est toujours planifiée.

### Écrire l'expression cron
**Expression cron** prend cinq champs : `minute heure jour mois jour_semaine`. Les heures sont dans le fuseau horaire du
serveur (`TZ`).

| Expression | S'exécute |
|---|---|
| `0 * * * *` | Toutes les heures, à l'heure pile. |
| `*/30 * * * *` | Toutes les 30 minutes. |
| `0 3 * * *` | Chaque jour à 3 h. |
| `30 2 * * 1` | Chaque lundi à 2 h 30. |
| `0 4 1 * *` | Le 1er de chaque mois à 4 h. |

### Enregistrer
Cliquez sur **Enregistrer**. *Planification enregistrée* le confirme, et le planificateur se recharge aussitôt.
:::

::: warning Nouvelle installation : enregistrez une fois la synchronisation complète
Sur une installation toute neuve, la **Full Jellyfin Sync** nocturne n'est planifiée qu'une fois qu'un réglage de tâche
a été enregistré. Ouvrez **Réglages → Tâches** et cliquez sur **Enregistrer** sur la **Full Jellyfin Sync** (la valeur
par défaut `0 0 * * *` convient).
:::

Une expression invalide est refusée par le formulaire (`5 champs attendus, ex. 0 * * * *`). Une expression que le
planificateur ne sait pas lire est ignorée, et le journal du conteneur indique `invalid cron expression`.

## Importer un fichier Playback Reporting

**Importer des données Playback Reporting** prend un fichier `.tsv` ou `.txt` exporté depuis le plugin officiel
Jellyfin Playback Reporting. Chaque ligne devient une lecture ; les lectures déjà enregistrées par une autre source sont
ignorées. Voir [importer Playback Reporting](/docs/integrations/import-playback-reporting).

## Traitements de fond

Ces traitements ne figurent pas dans la liste. Ils tournent toujours :

| Traitement | Quand | Ce qu'il fait |
|---|---|---|
| Suivi intégré | Toutes les 5 secondes | Lit les sessions Jellyfin, enregistre les lectures terminées (quand le plugin n'est pas actif) et pousse les sessions en direct vers le tableau de bord. |
| Synchronisation du plugin | Toutes les 30 secondes | Récupère les nouvelles lectures et les nouveaux événements du [plugin Jellystics](/docs/plugin/sync). Ne fait rien sans le plugin. |
| Géolocalisation IP | 2 minutes après le démarrage, puis chaque jour, et après chaque synchronisation complète planifiée | Localise les nouvelles IP distantes quand des identifiants GeoLite sont définis. |
| Nettoyage des sessions | Chaque jour | Révoque les sessions du tableau de bord inutilisées depuis 400 jours. |

## Et ensuite

::: cards
- [Journaux](/docs/administration/logs) Comprenez pourquoi une tâche a échoué.
- [Sauvegarde et restauration](/docs/administration/backup-restore) Planifiez vos sauvegardes.
:::
