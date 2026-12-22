---
title: Référence des métriques
description: Chaque métrique que Jellystics expose sur /metrics, avec ses labels, sa définition et des exemples PromQL.
---

Toutes les métriques sont calculées à partir des mêmes définitions SQL que le tableau de bord (voir le
[glossaire](/docs/help/glossary)). Seules les métriques de Jellystics sont exportées : pas de métriques du runtime Go ni
du processus. Il y a deux familles :

- `jellystics_*` : les métriques actuelles, utilisées par le [tableau de bord Grafana](/docs/integrations/grafana) ;
- `jellyfin_*` : la première version de l'exporteur, toujours exportée pour que les tableaux de bord et alertes
  existants continuent de fonctionner.

## Comment les lire

- Les **vues** sont les lectures d'au moins 30 secondes regardées. Les **clics** sont toutes les tentatives de lecture.
- Le **temps de lecture** compte toutes les lectures, y compris les courtes.
- La plupart des métriques sont des totaux **depuis le début**. Elles sont recalculées depuis la base : une purge, une
  restauration ou un réimport peuvent les faire **baisser**. Pour obtenir une valeur sur une période, soustrayez :
  `métrique - métrique offset 24h`. N'utilisez ni `increase()` ni `rate()`, qui prennent une baisse pour une remise à
  zéro du compteur.
- Les valeurs sont calculées au plus une fois toutes les 30 secondes ; collecter plus souvent n'apporte rien.
- Les heures et les jours de la semaine sont dans le fuseau horaire `TZ` de Jellystics.
- Seuls les films, épisodes et pistes de musique comptent.
- Quand deux utilisateurs ou deux bibliothèques portent le même nom, chacun reçoit le début de son identifiant entre
  parenthèses, pour que leurs séries restent distinctes.

## Totaux

Toutes les métriques `jellystics_*` sont des jauges.

| Métrique | Description |
|---|---|
| `jellystics_views` | Vues, depuis le début. |
| `jellystics_clicks` | Tentatives de lecture, depuis le début. |
| `jellystics_watch_seconds` | Temps de lecture, en secondes. |
| `jellystics_paused_seconds` | Temps passé en pause, en secondes. |
| `jellystics_pauses` | Nombre de pauses. |
| `jellystics_seeks` | Nombre de sauts dans la lecture (lectures enregistrées par le plugin seulement). |
| `jellystics_last_play_timestamp_seconds` | Fin de la lecture la plus récente (temps Unix). |
| `jellystics_playback_rows` | Lignes dans l'historique de lecture. |
| `jellystics_database_size_bytes` | Taille de la base PostgreSQL. |

## Par utilisateur, bibliothèque, type, client et méthode

Chaque ligne a une métrique `_views` et une métrique `_watch_seconds`.

| Métriques | Labels | Description |
|---|---|---|
| `jellystics_user_views`, `jellystics_user_watch_seconds` | `user` | Par utilisateur (top 500). |
| `jellystics_library_views`, `jellystics_library_watch_seconds` | `library` | Par bibliothèque (top 100, bibliothèques archivées exclues). |
| `jellystics_media_type_views`, `jellystics_media_type_watch_seconds` | `type` | `Movie`, `Series` (épisodes), `Audio`. |
| `jellystics_client_views`, `jellystics_client_watch_seconds` | `client` | Par application cliente (top 50). |
| `jellystics_play_method_views`, `jellystics_play_method_watch_seconds` | `method` | `DirectPlay`, `DirectStream`, `Transcode`. |
| `jellystics_user_play_method_views` | `user`, `method` | Vues par utilisateur et méthode de lecture. |

## Qualité de lecture

Des vues, réparties selon un détail de la lecture. Les lectures enregistrées avant la capture de ces détails comptent
comme `unknown` ou `none`.

| Métrique | Labels | Description |
|---|---|---|
| `jellystics_origin_views` | `origin` | `local`, `remote` ou `unknown`. |
| `jellystics_hw_accel_views` | `hw_accel` | Accélération matérielle, `none` sans accélération. |
| `jellystics_video_range_views` | `video_range` | SDR, HDR10, Dolby Vision… |
| `jellystics_audio_language_views` | `language` | Langue audio. |
| `jellystics_subtitle_language_views` | `language` | Langue des sous-titres, `none` sans sous-titres. |
| `jellystics_transcode_reason_views` | `reason` | Une vue peut compter pour plusieurs raisons. |
| `jellystics_bitrate_avg_bps` | `play_method` | Débit moyen, en bit/s. |
| `jellystics_source_views` | `source` | Origine de la lecture : tracker, plugin ou import. |

## En direct et santé de l'exporteur

| Métrique | Labels | Description |
|---|---|---|
| `jellystics_live_sessions` | `user`, `client`, `play_method`, `state` | Sessions en cours, `state` vaut `playing` ou `paused`. Aucune série quand rien n'est lu. |
| `jellystics_exporter_cache_age_seconds` | – | Âge des valeurs servies par cette collecte. |
| `jellystics_exporter_collect_seconds` | – | Durée du dernier calcul. |
| `jellystics_exporter_query_errors` | `section` | Requêtes en échec lors du dernier calcul (0 = tout va bien). Une section en échec n'exporte aucune série. |

## Métriques de la version 1

Conservées pour la compatibilité. Les compteurs sont eux aussi recalculés depuis la base : traitez-les comme des
jauges.

| Métrique | Type | Labels | Description |
|---|---|---|---|
| `jellyfin_total_plays` | counter | – | Vues, depuis le début. |
| `jellyfin_total_duration_seconds` | counter | – | Temps de lecture de toutes les lectures, en secondes. |
| `jellyfin_total_users` | gauge | – | Nombre d'utilisateurs. |
| `jellyfin_total_libraries` | gauge | – | Nombre de bibliothèques (archivées exclues). |
| `jellyfin_plays_by_user_total`, `jellyfin_hours_by_user_total` | counter | `user` | Vues et heures de visionnage par utilisateur (top 500). |
| `jellyfin_plays_by_library_total` | counter | `library` | Vues par bibliothèque (top 100). |
| `jellyfin_plays_by_media_type_total` | counter | `type` | Vues par type : `Movie`, `Series`, `Audio`. |
| `jellyfin_plays_by_client_total` | counter | `client` | Vues par application cliente (top 50). |
| `jellyfin_plays_by_playback_method_total` | counter | `method` | Vues par méthode de lecture. |
| `jellyfin_plays_by_hour` | gauge | `hour` (0–23) | Vues par heure de la journée, depuis le début. |
| `jellyfin_plays_by_day_of_week` | gauge | `day` (0 = dimanche … 6 = samedi) | Vues par jour de la semaine, depuis le début. |
| `jellyfin_heatmap_plays` | gauge | `day`, `hour` | Vues par jour de la semaine et par heure. |
| `jellyfin_item_play_count` | gauge | `name`, `type` | Vues des 50 titres les plus vus, au niveau film, série ou album. |
| `jellyfin_items_by_type_total` | gauge | `type` | Contenus des bibliothèques : `Movie`, `Series`, `Episode`, `Audio`. |
| `jellyfin_unwatched_items_by_type` | gauge | `type` | Contenus jamais vus, par type. |
| `jellyfin_completed_plays_total` | counter | – | Unités de complétion terminées : ≥ 90 %, ou le « lu jusqu'au bout » de Jellyfin pour les lectures du plugin. Une unité = un utilisateur, un titre et un jour local. |
| `jellyfin_abandoned_plays_total` | counter | – | Unités de complétion sous 90 %. |
| `jellyfin_completion_rate_percent` | gauge | – | `completed ÷ (completed + abandoned) × 100`. |
| `jellyfin_binge_sessions_total` | counter | – | (utilisateur, série, jour) avec au moins 3 épisodes différents vus. |
| `jellyfin_active_sessions` | gauge | – | Films, épisodes et pistes en cours de lecture. |

## Exemple de sortie

```txt title="GET /metrics (extrait)"
# HELP jellystics_views Counted views (>= 30 s watched), all time
# TYPE jellystics_views gauge
jellystics_views 4507
# HELP jellystics_media_type_views Views per type
# TYPE jellystics_media_type_views gauge
jellystics_media_type_views{type="Audio"} 612
jellystics_media_type_views{type="Movie"} 980
jellystics_media_type_views{type="Series"} 2915
```

## Exemples PromQL

```txt title="PromQL"
# Vues sur les dernières 24 heures
jellystics_views - jellystics_views offset 24h

# Heures regardées sur les 7 derniers jours, par utilisateur
(jellystics_user_watch_seconds - jellystics_user_watch_seconds offset 7d) / 3600

# Top 5 des utilisateurs par vues
topk(5, jellystics_user_views)

# Part des vues transcodées (%)
100 * jellystics_play_method_views{method="Transcode"}
  / ignoring(method) sum without(method) (jellystics_play_method_views)

# Part du catalogue jamais regardée, par type (%)
100 * jellyfin_unwatched_items_by_type / jellyfin_items_by_type_total

# Lectures en cours
sum(jellystics_live_sessions{state="playing"})
```

## Et ensuite

::: cards
- [Grafana](/docs/integrations/grafana) Le tableau de bord prêt à l'emploi.
- [Glossaire](/docs/help/glossary) La définition exacte de chaque notion.
:::
