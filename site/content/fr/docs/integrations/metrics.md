---
title: Référence des métriques
description: Chaque métrique que Jellystics expose sur /metrics, avec son type, ses labels, sa définition et des exemples PromQL.
---

Toutes les métriques sont calculées à partir des mêmes définitions SQL que le tableau de bord (voir le
[glossaire](/docs/help/glossary)). Les noms commencent par `jellyfin_`. Seules les métriques de Jellystics sont
exportées : pas de métriques du runtime Go ni du processus.

## Comment les lire

- Les **vues** sont les lectures d'au moins 30 secondes regardées. Les décomptes de lectures sont des décomptes de vues,
  sauf mention contraire.
- Le **temps de lecture** compte toutes les lectures, y compris les courtes.
- La plupart des métriques sont des totaux **depuis le début**. Pour obtenir une valeur par période, utilisez
  `increase()` ou `delta()` sur un intervalle.
- Les heures et les jours de la semaine sont dans le fuseau horaire `TZ` de Jellystics.
- Seuls les films, épisodes et pistes de musique comptent.

## Totaux

| Métrique | Type | Labels | Description |
|---|---|---|---|
| `jellyfin_total_plays` | counter | – | Vues, depuis le début. |
| `jellyfin_total_duration_seconds` | counter | – | Temps de lecture de toutes les lectures, en secondes. |
| `jellyfin_total_users` | gauge | – | Nombre d'utilisateurs. |
| `jellyfin_total_libraries` | gauge | – | Nombre de bibliothèques (archivées exclues). |

## Par utilisateur, bibliothèque, type, client et méthode

| Métrique | Type | Labels | Description |
|---|---|---|---|
| `jellyfin_plays_by_user_total` | counter | `user` | Vues par utilisateur (top 500). |
| `jellyfin_hours_by_user_total` | counter | `user` | Heures de visionnage par utilisateur, toutes lectures (top 500). |
| `jellyfin_plays_by_library_total` | counter | `library` | Vues par bibliothèque (top 100, bibliothèques archivées exclues). |
| `jellyfin_plays_by_media_type_total` | counter | `type` | Vues par type : `Movie`, `Series` (épisodes), `Audio`. |
| `jellyfin_plays_by_client_total` | counter | `client` | Vues par application cliente (top 50). |
| `jellyfin_plays_by_playback_method_total` | counter | `method` | Vues par méthode de lecture, par exemple `DirectPlay`, `DirectStream`, `Transcode`. |

Quand deux utilisateurs ou deux bibliothèques portent le même nom, le second reçoit le suffixe ` (2)`, pour que leurs
séries restent distinctes.

## Rythmes

| Métrique | Type | Labels | Description |
|---|---|---|---|
| `jellyfin_plays_by_hour` | gauge | `hour` (0–23) | Vues par heure de la journée, depuis le début. |
| `jellyfin_plays_by_day_of_week` | gauge | `day` (0 = dimanche … 6 = samedi) | Vues par jour de la semaine, depuis le début. |
| `jellyfin_heatmap_plays` | gauge | `day`, `hour` | Vues par jour de la semaine et par heure, pour une carte de chaleur. |

## Contenus

| Métrique | Type | Labels | Description |
|---|---|---|---|
| `jellyfin_item_play_count` | gauge | `name`, `type` | Vues des 50 titres les plus vus, au niveau film, série ou album. |
| `jellyfin_items_by_type_total` | gauge | `type` | Contenus des bibliothèques : `Movie`, `Series`, `Episode`, `Audio`. |
| `jellyfin_unwatched_items_by_type` | gauge | `type` | Contenus jamais vus, par type. |

## Complétion et habitudes

| Métrique | Type | Labels | Description |
|---|---|---|---|
| `jellyfin_completed_plays_total` | counter | – | Unités de complétion terminées : ≥ 90 %, ou le « lu jusqu'au bout » de Jellyfin pour les lectures du plugin. Une unité = un utilisateur, un titre et un jour local. |
| `jellyfin_abandoned_plays_total` | counter | – | Unités de complétion sous 90 %. |
| `jellyfin_completion_rate_percent` | gauge | – | `completed ÷ (completed + abandoned) × 100`. |
| `jellyfin_binge_sessions_total` | counter | – | (utilisateur, série, jour) avec au moins 3 épisodes différents vus. |

## En direct

| Métrique | Type | Labels | Description |
|---|---|---|---|
| `jellyfin_active_sessions` | gauge | – | Films, épisodes et pistes en cours de lecture. |

## Exemple de sortie

```txt title="GET /metrics (extrait)"
# HELP jellyfin_total_plays Total number of plays all time
# TYPE jellyfin_total_plays counter
jellyfin_total_plays 4507
# HELP jellyfin_plays_by_media_type_total Total plays per media type
# TYPE jellyfin_plays_by_media_type_total counter
jellyfin_plays_by_media_type_total{type="Audio"} 612
jellyfin_plays_by_media_type_total{type="Movie"} 980
jellyfin_plays_by_media_type_total{type="Series"} 2915
# HELP jellyfin_active_sessions Number of currently active playback sessions
# TYPE jellyfin_active_sessions gauge
jellyfin_active_sessions 2
```

## Exemples PromQL

```txt title="PromQL"
# Vues sur les dernières 24 heures
increase(jellyfin_total_plays[24h])

# Heures regardées par jour, par utilisateur
increase(jellyfin_hours_by_user_total[1d])

# Top 5 des utilisateurs par vues
topk(5, jellyfin_plays_by_user_total)

# Part des vues transcodées (%)
100 * jellyfin_plays_by_playback_method_total{method="Transcode"}
  / ignoring(method) sum without(method) (jellyfin_plays_by_playback_method_total)

# Part du catalogue jamais regardée, par type (%)
100 * jellyfin_unwatched_items_by_type / jellyfin_items_by_type_total

# Heure la plus chargée de la journée
topk(1, jellyfin_plays_by_hour)
```

::: note Les compteurs peuvent baisser
Les totaux sont recalculés depuis la base à chaque collecte. Supprimer des lectures ou purger une bibliothèque les fait
baisser ; Prometheus traite alors cette baisse comme une remise à zéro du compteur dans `increase()` et `rate()`.
:::

## Et ensuite

::: cards
- [Grafana](/docs/integrations/grafana) Le tableau de bord prêt à l'emploi.
- [Glossaire](/docs/help/glossary) La définition exacte de chaque notion.
:::
