---
title: Registros
description: Lee el registro de tareas de los ajustes y el registro del contenedor, y descubre qué líneas importan cuando algo va mal.
---

Jellystics tiene dos registros: el **registro de tareas** del panel, para las tareas y las acciones que lanzas, y el
**registro del contenedor**, para todo lo que hace el servidor. Cuando algo va mal, empieza por el primero y pasa al
segundo para ver los detalles.

## Registro de tareas

**Ajustes → Registros** muestra las 50 entradas más recientes. Las entradas más antiguas que la retención de registros
(30 días por defecto, definida en **Ajustes → Copias**) se borran una vez al día.

![Ajustes, registros](shot:settings-logs "El registro de tareas con su filtro de nivel y su búsqueda.")

| Columna | Significado |
|---|---|
| **Nivel** | **Info** (correcto), **En curso** (aún en ejecución, o interrumpida por un reinicio), **Error** (fallida). |
| **Fecha** | Cuándo empezó. |
| **Tarea** | La tarea o la acción: *Full Jellyfin Sync*, *Backup*, *Import JSON Backup* (una restauración), *Create API Key*… |
| **Mensaje** | El resultado, por ejemplo *Task completed in 48213ms* o *Task failed after 812ms: sync users: …*. |

Usa **Buscar en los registros** para filtrar por texto, el selector de nivel (**Todos**, **Info**, **En curso**,
**Error**) para ver solo los fallos, y **Actualizar** para recargar.

::: tip Salida en directo
Mientras se ejecuta una tarea, **Ajustes → Tareas → Salida de las tareas** muestra su progreso línea a línea. El
registro de tareas solo conserva el resultado final.
:::

## Registro del contenedor

Todo lo demás (arranque, seguimiento, sincronización del plugin, comprobaciones de sesión) va a la salida estándar del
contenedor:

```bash
docker logs jellystics --tail 200
docker logs -f jellystics            # seguir en directo
docker logs jellystics 2>&1 | grep plugin-sync
```

Cada línea lleva un prefijo que indica qué parte de Jellystics la escribió:

| Prefijo | Parte | Líneas típicas |
|---|---|---|
| *(ninguno)* | Arranque | `Jellystics listening on :3000`, `TZ is not set: …`, `METRICS_API_KEY seeded into app_config` |
| `[scheduler]` | Programación de tareas | `scheduled "Backup" with expression "0 3 * * *"`, `invalid cron expression …` |
| `[task]` | Ejecución de tareas | `[Backup] Task started`, `[Backup] Task completed in 912ms` |
| `[sync]` | Sincronización con Jellyfin | `refreshClient: Jellyfin host not configured in DB` |
| `[tracker]` | Seguimiento integrado | `recorded 2 finished play(s)`, `1 finished play(s) left to the Jellystics plugin` |
| `[plugin-sync]` | Sincronización del plugin | `Jellystics plugin 1.2.0.0 detected (schema 3)`, `Jellystics plugin no longer detected: the tracker records plays`, `sync recovered` |
| `[plugin-push]` | Guardado del historial en el plugin | `history push done: 1840 sent, 1812 imported, 28 skipped, 0 rejected` |
| `[auth]` | Sesiones del panel | `cannot reach Jellyfin to revalidate session: …` |
| `[geo]` | Geolocalización por IP | `geolocated 12 IP(s)` |
| `[push]` | Notificaciones push | `push service answered 403` |
| `[ws]` | Actualizaciones en directo (WebSocket) | `client connected (total=2)` |
| `api v2` | Errores de la API de estadísticas | `api v2 /api/v2/overview: …` |

Las peticiones HTTP también se registran, una línea cada una
(`[GIN] 2026/12/17 - 21:04:12 | 200 | 3.1ms | 172.18.0.1 | GET "/api/v2/overview?…"`). Un `401` en todas las
peticiones significa que la sesión ha terminado; un `503` en las peticiones de la API suele indicar que la base de
datos es inaccesible.

## Mantener el registro pequeño

El archivo compose por defecto limita el registro del contenedor con el controlador `json-file` de Docker:

```yaml title="docker-compose.yml"
    logging:
      driver: "json-file"
      options:
        max-file: "5"
        max-size: "10m"
```

Se conservan como máximo 5 archivos de 10 MB. Añade el mismo bloque a tu propio archivo compose si no lo tiene.

## Qué incluir en un informe de error

1. La versión (**Ajustes → Acerca de**).
2. La línea de la tarea fallida en **Ajustes → Registros**.
3. El registro del contenedor en torno al problema: `docker logs jellystics --since 30m`.
4. Si el plugin está instalado, y su estado en **Ajustes → Configuración**.

Quita las direcciones IP y los nombres de usuario que no quieras compartir antes de publicarlo.

## Siguientes pasos

::: cards
- [Solución de problemas](/docs/help/troubleshooting) Síntomas, causas y soluciones.
- [Tareas](/docs/administration/tasks) Qué hace cada tarea.
:::
