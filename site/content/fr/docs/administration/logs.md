---
title: Journaux
description: Lire le journal des tâches dans les réglages et le journal du conteneur, et savoir quelles lignes comptent quand quelque chose ne va pas.
---

Jellystics a deux journaux : le **journal des tâches** dans le tableau de bord, pour les tâches et les actions que vous
lancez, et le **journal du conteneur**, pour tout ce que fait le serveur. Quand quelque chose ne va pas, commencez par le
premier et passez au second pour les détails.

## Journal des tâches

**Réglages → Journaux** liste les 50 entrées les plus récentes. Les entrées plus anciennes que la conservation des
journaux (30 jours par défaut, réglée dans **Réglages → Sauvegardes**) sont supprimées une fois par jour.

![Réglages, journaux](shot:settings-logs "Le journal des tâches avec son filtre de niveau et sa recherche.")

| Colonne | Signification |
|---|---|
| **Niveau** | **Info** (réussite), **En cours** (encore en cours, ou interrompue par un redémarrage), **Erreur** (échec). |
| **Date** | Quand elle a commencé. |
| **Tâche** | La tâche ou l'action : *Full Jellyfin Sync*, *Backup*, *Import JSON Backup* (une restauration), *Create API Key*… |
| **Message** | Le résultat, par exemple *Task completed in 48213ms* ou *Task failed after 812ms: sync users: …*. |

Utilisez **Rechercher dans les journaux** pour filtrer par texte, le sélecteur de niveau (**Tous**, **Info**,
**En cours**, **Erreur**) pour ne voir que les échecs, et **Actualiser** pour recharger.

::: tip Sortie en direct
Pendant qu'une tâche tourne, **Réglages → Tâches → Sortie des tâches** montre sa progression ligne par ligne. Le
journal des tâches ne garde que le résultat final.
:::

## Journal du conteneur

Tout le reste (démarrage, suivi, synchronisation du plugin, vérifications de connexion) part sur la sortie standard du
conteneur :

```bash
docker logs jellystics --tail 200
docker logs -f jellystics            # suivre en continu
docker logs jellystics 2>&1 | grep plugin-sync
```

Chaque ligne a un préfixe qui indique quelle partie de Jellystics l'a écrite :

| Préfixe | Partie | Lignes typiques |
|---|---|---|
| *(aucun)* | Démarrage | `Jellystics listening on :3000`, `TZ is not set: …`, `METRICS_API_KEY seeded into app_config` |
| `[scheduler]` | Planifications | `scheduled "Backup" with expression "0 3 * * *"`, `invalid cron expression …` |
| `[task]` | Exécution des tâches | `[Backup] Task started`, `[Backup] Task completed in 912ms` |
| `[sync]` | Synchronisation Jellyfin | `refreshClient: Jellyfin host not configured in DB` |
| `[tracker]` | Suivi intégré | `recorded 2 finished play(s)`, `1 finished play(s) left to the Jellystics plugin` |
| `[plugin-sync]` | Synchronisation du plugin | `Jellystics plugin 1.2.0.0 detected (schema 3)`, `Jellystics plugin no longer detected: the tracker records plays`, `sync recovered` |
| `[plugin-push]` | Sauvegarde de l'historique dans le plugin | `history push done: 1840 sent, 1812 imported, 28 skipped, 0 rejected` |
| `[auth]` | Sessions du tableau de bord | `cannot reach Jellyfin to revalidate session: …` |
| `[geo]` | Géolocalisation IP | `geolocated 12 IP(s)` |
| `[push]` | Notifications push | `push service answered 403` |
| `[ws]` | Mises à jour en direct (WebSocket) | `client connected (total=2)` |
| `api v2` | Erreurs de l'API de statistiques | `api v2 /api/v2/overview: …` |

Les requêtes HTTP sont aussi journalisées, une ligne chacune
(`[GIN] 2026/12/17 - 21:04:12 | 200 | 3.1ms | 172.18.0.1 | GET "/api/v2/overview?…"`). Un `401` sur toutes les
requêtes signifie que la session a pris fin ; un `503` sur les requêtes de l'API signifie généralement que la base est
injoignable.

## Garder un journal léger

Le fichier compose par défaut limite le journal du conteneur avec le pilote Docker `json-file` :

```yaml title="docker-compose.yml"
    logging:
      driver: "json-file"
      options:
        max-file: "5"
        max-size: "10m"
```

Au plus 5 fichiers de 10 Mo sont conservés. Ajoutez le même bloc à votre propre fichier compose s'il n'en a pas.

## Que joindre à un rapport de bug

1. La version (**Réglages → À propos**).
2. La ligne de la tâche en échec dans **Réglages → Journaux**.
3. Le journal du conteneur autour du problème : `docker logs jellystics --since 30m`.
4. Si le plugin est installé, et son état dans **Réglages → Configuration**.

Retirez les adresses IP et les noms d'utilisateur que vous ne voulez pas partager avant de publier.

## Et ensuite

::: cards
- [Dépannage](/docs/help/troubleshooting) Symptômes, causes et solutions.
- [Tâches](/docs/administration/tasks) Ce que fait chaque tâche.
:::
