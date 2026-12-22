---
title: Referencia de métricas
description: Todas las métricas que Jellystics expone en /metrics, con sus etiquetas, su definición y ejemplos de PromQL.
---

Todas las métricas se calculan con las mismas definiciones SQL que el panel (consulta el
[glosario](/docs/help/glossary)). Solo se exportan métricas de Jellystics: ni métricas del runtime de Go ni del proceso.
Hay dos familias:

- `jellystics_*`: las métricas actuales, que usa el [panel de Grafana](/docs/integrations/grafana);
- `jellyfin_*`: la primera versión del exportador, que se sigue exportando para que los paneles y alertas existentes
  continúen funcionando.

## Cómo leerlas

- Las **vistas** son reproducciones con al menos 30 segundos vistos. Los **clics** son todos los intentos de
  reproducción.
- El **tiempo de reproducción** cuenta todas las reproducciones, incluidas las cortas.
- La mayoría de las métricas son totales **históricos**. Se recalculan a partir de la base de datos, así que una purga,
  una restauración o una reimportación pueden hacerlas **bajar**. Para obtener un valor sobre un periodo, resta:
  `métrica - métrica offset 24h`. No uses `increase()` ni `rate()`, que interpretan una bajada como un reinicio del
  contador.
- Los valores se calculan como mucho una vez cada 30 segundos; hacer scrape más a menudo no aporta nada.
- Las horas y los días de la semana están en la zona horaria `TZ` de Jellystics.
- Solo cuentan las películas, los episodios y las pistas de música.
- Cuando dos usuarios o dos bibliotecas tienen el mismo nombre, cada uno recibe el principio de su id entre paréntesis,
  para que sus series sigan siendo distintas.

## Totales

Todas las métricas `jellystics_*` son gauges.

| Métrica | Descripción |
|---|---|
| `jellystics_views` | Vistas, desde el principio. |
| `jellystics_clicks` | Intentos de reproducción, desde el principio. |
| `jellystics_watch_seconds` | Tiempo de reproducción, en segundos. |
| `jellystics_paused_seconds` | Tiempo en pausa, en segundos. |
| `jellystics_pauses` | Número de pausas. |
| `jellystics_seeks` | Número de saltos en la reproducción (solo las reproducciones registradas por el plugin). |
| `jellystics_last_play_timestamp_seconds` | Fin de la reproducción más reciente (tiempo Unix). |
| `jellystics_playback_rows` | Filas del historial de reproducción. |
| `jellystics_database_size_bytes` | Tamaño de la base de datos PostgreSQL. |

## Por usuario, biblioteca, tipo, cliente y método

Cada línea tiene una métrica `_views` y una métrica `_watch_seconds`.

| Métricas | Etiquetas | Descripción |
|---|---|---|
| `jellystics_user_views`, `jellystics_user_watch_seconds` | `user` | Por usuario (los 500 primeros). |
| `jellystics_library_views`, `jellystics_library_watch_seconds` | `library` | Por biblioteca (las 100 primeras, sin las archivadas). |
| `jellystics_media_type_views`, `jellystics_media_type_watch_seconds` | `type` | `Movie`, `Series` (episodios), `Audio`. |
| `jellystics_client_views`, `jellystics_client_watch_seconds` | `client` | Por aplicación cliente (las 50 primeras). |
| `jellystics_play_method_views`, `jellystics_play_method_watch_seconds` | `method` | `DirectPlay`, `DirectStream`, `Transcode`. |
| `jellystics_user_play_method_views` | `user`, `method` | Vistas por usuario y método de reproducción. |

## Calidad de reproducción

Vistas, repartidas según un detalle de la reproducción. Las reproducciones registradas antes de capturar estos detalles
cuentan como `unknown` o `none`.

| Métrica | Etiquetas | Descripción |
|---|---|---|
| `jellystics_origin_views` | `origin` | `local`, `remote` o `unknown`. |
| `jellystics_hw_accel_views` | `hw_accel` | Aceleración por hardware, `none` si no se usa. |
| `jellystics_video_range_views` | `video_range` | SDR, HDR10, Dolby Vision… |
| `jellystics_audio_language_views` | `language` | Idioma del audio. |
| `jellystics_subtitle_language_views` | `language` | Idioma de los subtítulos, `none` si están desactivados. |
| `jellystics_transcode_reason_views` | `reason` | Una vista puede contar en varios motivos. |
| `jellystics_bitrate_avg_bps` | `play_method` | Bitrate medio, en bit/s. |
| `jellystics_source_views` | `source` | Origen de la reproducción: tracker, plugin o importación. |

## En directo y salud del exportador

| Métrica | Etiquetas | Descripción |
|---|---|---|
| `jellystics_live_sessions` | `user`, `client`, `play_method`, `state` | Sesiones en curso, `state` es `playing` o `paused`. Sin series cuando no se reproduce nada. |
| `jellystics_exporter_cache_age_seconds` | – | Antigüedad de los valores servidos en este scrape. |
| `jellystics_exporter_collect_seconds` | – | Duración del último cálculo. |
| `jellystics_exporter_query_errors` | `section` | Consultas fallidas en el último cálculo (0 = todo bien). Una sección fallida no exporta ninguna serie. |

## Métricas de la versión 1

Se conservan por compatibilidad. Los contadores también se recalculan desde la base de datos: trátalos como gauges.

| Métrica | Tipo | Etiquetas | Descripción |
|---|---|---|---|
| `jellyfin_total_plays` | counter | – | Vistas, desde el principio. |
| `jellyfin_total_duration_seconds` | counter | – | Tiempo de todas las reproducciones, en segundos. |
| `jellyfin_total_users` | gauge | – | Número de usuarios. |
| `jellyfin_total_libraries` | gauge | – | Número de bibliotecas (sin las archivadas). |
| `jellyfin_plays_by_user_total`, `jellyfin_hours_by_user_total` | counter | `user` | Vistas y horas vistas por usuario (los 500 primeros). |
| `jellyfin_plays_by_library_total` | counter | `library` | Vistas por biblioteca (las 100 primeras). |
| `jellyfin_plays_by_media_type_total` | counter | `type` | Vistas por tipo: `Movie`, `Series`, `Audio`. |
| `jellyfin_plays_by_client_total` | counter | `client` | Vistas por aplicación cliente (las 50 primeras). |
| `jellyfin_plays_by_playback_method_total` | counter | `method` | Vistas por método de reproducción. |
| `jellyfin_plays_by_hour` | gauge | `hour` (0–23) | Vistas por hora del día, desde el principio. |
| `jellyfin_plays_by_day_of_week` | gauge | `day` (0 = domingo … 6 = sábado) | Vistas por día de la semana, desde el principio. |
| `jellyfin_heatmap_plays` | gauge | `day`, `hour` | Vistas por día de la semana y hora. |
| `jellyfin_item_play_count` | gauge | `name`, `type` | Vistas de los 50 títulos más vistos, a nivel de película, serie o álbum. |
| `jellyfin_items_by_type_total` | gauge | `type` | Elementos de las bibliotecas: `Movie`, `Series`, `Episode`, `Audio`. |
| `jellyfin_unwatched_items_by_type` | gauge | `type` | Elementos nunca vistos, por tipo. |
| `jellyfin_completed_plays_total` | counter | – | Unidades de finalización terminadas: ≥ 90 %, o el «reproducido hasta el final» de Jellyfin para las reproducciones del plugin. Una unidad = un usuario, un título y un día local. |
| `jellyfin_abandoned_plays_total` | counter | – | Unidades de finalización por debajo del 90 %. |
| `jellyfin_completion_rate_percent` | gauge | – | `completed ÷ (completed + abandoned) × 100`. |
| `jellyfin_binge_sessions_total` | counter | – | (usuario, serie, día) con al menos 3 episodios distintos vistos. |
| `jellyfin_active_sessions` | gauge | – | Películas, episodios y pistas que se están reproduciendo ahora mismo. |

## Ejemplo de salida

```txt title="GET /metrics (extracto)"
# HELP jellystics_views Counted views (>= 30 s watched), all time
# TYPE jellystics_views gauge
jellystics_views 4507
# HELP jellystics_media_type_views Views per type
# TYPE jellystics_media_type_views gauge
jellystics_media_type_views{type="Audio"} 612
jellystics_media_type_views{type="Movie"} 980
jellystics_media_type_views{type="Series"} 2915
```

## Ejemplos de PromQL

```txt title="PromQL"
# Vistas de las últimas 24 horas
jellystics_views - jellystics_views offset 24h

# Horas vistas en los últimos 7 días, por usuario
(jellystics_user_watch_seconds - jellystics_user_watch_seconds offset 7d) / 3600

# Los 5 usuarios con más vistas
topk(5, jellystics_user_views)

# Parte de vistas transcodificadas (%)
100 * jellystics_play_method_views{method="Transcode"}
  / ignoring(method) sum without(method) (jellystics_play_method_views)

# Parte del catálogo nunca vista, por tipo (%)
100 * jellyfin_unwatched_items_by_type / jellyfin_items_by_type_total

# Reproducciones en curso
sum(jellystics_live_sessions{state="playing"})
```

## Siguientes pasos

::: cards
- [Grafana](/docs/integrations/grafana) El panel listo para usar.
- [Glosario](/docs/help/glossary) La definición exacta de cada noción.
:::
