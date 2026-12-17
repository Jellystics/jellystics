---
title: Referencia de métricas
description: Todas las métricas que Jellystics expone en /metrics, con su tipo, sus etiquetas, su definición y ejemplos de PromQL.
---

Todas las métricas se calculan con las mismas definiciones SQL que el panel (consulta el
[glosario](/docs/help/glossary)). Los nombres empiezan por `jellyfin_`. Solo se exportan métricas de Jellystics: ni
métricas del runtime de Go ni del proceso.

## Cómo leerlas

- Las **vistas** son reproducciones con al menos 30 segundos vistos. Los recuentos de reproducciones son recuentos de
  vistas, salvo que se indique lo contrario.
- El **tiempo de reproducción** cuenta todas las reproducciones, incluidas las cortas.
- La mayoría de las métricas son totales **históricos**. Para obtener un valor por periodo, usa `increase()` o
  `delta()` sobre un intervalo.
- Las horas y los días de la semana están en la zona horaria `TZ` de Jellystics.
- Solo cuentan las películas, los episodios y las pistas de música.

## Totales

| Métrica | Tipo | Etiquetas | Descripción |
|---|---|---|---|
| `jellyfin_total_plays` | counter | – | Vistas, desde el principio. |
| `jellyfin_total_duration_seconds` | counter | – | Tiempo de reproducción de todas las reproducciones, en segundos. |
| `jellyfin_total_users` | gauge | – | Número de usuarios. |
| `jellyfin_total_libraries` | gauge | – | Número de bibliotecas (sin contar las archivadas). |

## Por usuario, biblioteca, tipo, cliente y método

| Métrica | Tipo | Etiquetas | Descripción |
|---|---|---|---|
| `jellyfin_plays_by_user_total` | counter | `user` | Vistas por usuario (500 primeros). |
| `jellyfin_hours_by_user_total` | counter | `user` | Horas vistas por usuario, todas las reproducciones (500 primeros). |
| `jellyfin_plays_by_library_total` | counter | `library` | Vistas por biblioteca (100 primeras, sin contar las archivadas). |
| `jellyfin_plays_by_media_type_total` | counter | `type` | Vistas por tipo: `Movie`, `Series` (episodios), `Audio`. |
| `jellyfin_plays_by_client_total` | counter | `client` | Vistas por aplicación cliente (50 primeras). |
| `jellyfin_plays_by_playback_method_total` | counter | `method` | Vistas por método de reproducción, por ejemplo `DirectPlay`, `DirectStream`, `Transcode`. |

Cuando dos usuarios o dos bibliotecas comparten nombre, el segundo recibe el sufijo ` (2)`, para que sus series
temporales sigan siendo distintas.

## Patrones horarios

| Métrica | Tipo | Etiquetas | Descripción |
|---|---|---|---|
| `jellyfin_plays_by_hour` | gauge | `hour` (0–23) | Vistas por hora del día, desde el principio. |
| `jellyfin_plays_by_day_of_week` | gauge | `day` (0 = domingo … 6 = sábado) | Vistas por día de la semana, desde el principio. |
| `jellyfin_heatmap_plays` | gauge | `day`, `hour` | Vistas por día de la semana y hora, para un mapa de calor. |

## Contenido

| Métrica | Tipo | Etiquetas | Descripción |
|---|---|---|---|
| `jellyfin_item_play_count` | gauge | `name`, `type` | Vistas de los 50 títulos más vistos, a nivel de película, serie o álbum. |
| `jellyfin_items_by_type_total` | gauge | `type` | Elementos de las bibliotecas: `Movie`, `Series`, `Episode`, `Audio`. |
| `jellyfin_unwatched_items_by_type` | gauge | `type` | Elementos nunca vistos, por tipo. |

## Finalización y hábitos

| Métrica | Tipo | Etiquetas | Descripción |
|---|---|---|---|
| `jellyfin_completed_plays_total` | counter | – | Unidades de finalización terminadas: ≥ 90 %, o el «reproducido hasta el final» de Jellyfin para las reproducciones del plugin. Una unidad = un usuario, un título y un día local. |
| `jellyfin_abandoned_plays_total` | counter | – | Unidades de finalización por debajo del 90 %. |
| `jellyfin_completion_rate_percent` | gauge | – | `completed ÷ (completed + abandoned) × 100`. |
| `jellyfin_binge_sessions_total` | counter | – | (usuario, serie, día) con al menos 3 episodios distintos vistos. |

## En directo

| Métrica | Tipo | Etiquetas | Descripción |
|---|---|---|---|
| `jellyfin_active_sessions` | gauge | – | Películas, episodios y pistas que se están reproduciendo ahora mismo. |

## Ejemplo de salida

```txt title="GET /metrics (extracto)"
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

## Ejemplos de PromQL

```txt title="PromQL"
# Vistas de las últimas 24 horas
increase(jellyfin_total_plays[24h])

# Horas vistas por día, por usuario
increase(jellyfin_hours_by_user_total[1d])

# Los 5 usuarios con más vistas
topk(5, jellyfin_plays_by_user_total)

# Parte de vistas transcodificadas (%)
100 * jellyfin_plays_by_playback_method_total{method="Transcode"}
  / ignoring(method) sum without(method) (jellyfin_plays_by_playback_method_total)

# Parte del catálogo nunca vista, por tipo (%)
100 * jellyfin_unwatched_items_by_type / jellyfin_items_by_type_total

# Hora del día con más actividad
topk(1, jellyfin_plays_by_hour)
```

::: note Los contadores pueden bajar
Los totales se recalculan a partir de la base de datos en cada scrape. Borrar reproducciones o purgar una biblioteca los hace bajar; Prometheus lo interpreta entonces como un reinicio del contador en `increase()` y `rate()`.
:::

## Siguientes pasos

::: cards
- [Grafana](/docs/integrations/grafana) El panel listo para usar.
- [Glosario](/docs/help/glossary) La definición exacta de cada noción.
:::
