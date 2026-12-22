---
title: API HTTP
description: Las rutas HTTP de Jellystics, cómo autenticarse, los parámetros comunes de la API de estadísticas y un script de ejemplo.
---

El panel es un cliente de la misma API HTTP que puedes llamar tú mismo. Esta página enumera las rutas del servidor,
agrupadas por finalidad, con la autenticación que necesita cada una.

::: warning No es una API pública estable
Estas rutas están hechas para el panel. Pueden cambiar entre versiones. Para integraciones duraderas, prefiere las
[métricas de Prometheus](/docs/integrations/metrics), que están pensadas para ser estables.
:::

## Autenticación

| Tipo | Cómo | Lo usa |
|---|---|---|
| **Pública** | Nada. | Comprobación de estado, inicio de sesión, pósteres. |
| **Sesión** | `Authorization: Bearer <session token>`. El token se obtiene al iniciar sesión con un administrador de Jellyfin. | Todo lo que hace el panel. |
| **Clave API** | `Authorization: Bearer <api key>` (**Ajustes → Claves API**). | Solo `/metrics`. |
| **Plugin** | Cabeceras `X-Jellystics-Secret` y `X-Jellystics-User`, que define el plugin Jellystics. | Solo `/api/me/*`. |

Una clave API **no** abre las rutas de sesión, y un token de sesión no abre `/metrics`.

### Obtener un token de sesión para un script

```bash
curl -s -X POST http://jellystics:3000/auth/jellyfin-login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"…","deviceId":"my-script","deviceName":"Stats export script"}'
```

```json
{"token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9…"}
```

- La cuenta debe ser de un administrador de Jellyfin (`403 {"error":"Admin access required"}` en caso contrario).
- Jellyfin muestra la sesión como un dispositivo con el nombre de `deviceName`. Conserva el mismo `deviceId` de una
  ejecución a otra: volver a iniciar sesión con él sustituye el token anterior en lugar de añadir un dispositivo.
- El token es válido hasta `POST /auth/logout`, hasta que Jellyfin lo revoque, o hasta pasados 400 días sin uso.
  Consulta [inicio de sesión y sesiones](/docs/administration/sign-in-and-sessions).

### Códigos de estado

| Código | Significado |
|---|---|
| `400` | Un parámetro no es válido: `{"error":"invalid from"}`, `{"error":"from must be before to"}`… |
| `401` | No hay token, o la sesión ha terminado. Los 401 del propio Jellystics llevan la cabecera `X-Jellystics-Auth: invalid`. |
| `403` | Sesión iniciada, pero sin permiso (`admin only`). |
| `404` | Id desconocido: `{"error":"not found"}`. |
| `503` | No se pudo comprobar la sesión (base de datos caída): `{"error":"session check unavailable, retry later"}`. Vuelve a intentarlo; la sesión se conserva. |

## Estadísticas: `/api/v2`

Todas las rutas necesitan una **sesión**. Responden en JSON (`history.csv` responde en CSV).

### Parámetros comunes

| Parámetro | Formato | Por defecto | Descripción |
|---|---|---|---|
| `from` | `YYYY-MM-DD` | 30 días antes de `to` | Primer día, incluido, a medianoche local (zona horaria del servidor). |
| `to` | `YYYY-MM-DD` | mañana | Último día, **excluido**. `from=2026-11-01&to=2026-12-01` es el mes de noviembre. |
| `compare` | `1`, `true` | desactivado | Añade el periodo anterior con el mismo número de días, que termina en `from`. |
| `userId` | id de usuario de Jellyfin | todos | Solo las reproducciones de este usuario. |
| `libraryId` | id de biblioteca de Jellyfin | todas | Solo las reproducciones de esta biblioteca. |
| `type` | `movie`, `series`, `music` | todos | Un solo tipo. También se aceptan `movies`, `tvshows`, `episode` y `audio`. |
| `page` | entero ≥ 1 | `1` | Página de una lista paginada. |
| `pageSize` | entero ≥ 1 | `25` | Filas por página, `200` como máximo. |
| `sort`, `desc` | según la ruta | | Columna y sentido de ordenación de una lista. |
| `q` | texto | | Filtro de texto de una lista. |

- `to` se limita a un año en el futuro, y `from` a 1970.
- Un intervalo de más de 366 días empieza en la primera reproducción registrada (para que «desde el principio» no
  devuelva décadas de días vacíos).
- Las páginas de medios (película, serie, episodio, artista, álbum, pista) solo usan el intervalo y `userId`.

### Rutas

| Grupo | Ruta | Descripción |
|---|---|---|
| Resumen | `GET /api/v2/overview` | Indicadores, series diarias (semanales a partir de 400 días), contenido más visto, usuarios principales, métodos de reproducción, cuadrícula día de la semana × hora, pico de reproducciones simultáneas, tal día como hoy. |
| | `GET /api/v2/overview/plays` | Un punto por reproducción, las 5000 más recientes del intervalo. |
| | `GET /api/v2/overview/libraries-daily` | Vistas por día (o semana) y biblioteca. |
| Historial | `GET /api/v2/history` | Reproducciones paginadas. Filtros adicionales: `seriesId`, `client`, `device`, `method` (`direct`, `stream`, `transcode`), `views=1` (solo vistas), `q`. `sort`: `startedAt` (por defecto), `watchSeconds`, `completion`; las más recientes primero salvo con `desc=0`. |
| | `GET /api/v2/history.csv` | Lo mismo, todas las filas, en CSV. |
| | `GET /api/v2/history/calendar` | `month=YYYY-MM` (por defecto: este mes): vistas y hasta 6 títulos por día. Ignora `from` / `to`. |
| Búsqueda | `GET /api/v2/search` | `q` (100 caracteres como máximo): hasta 8 títulos y 8 usuarios. |
| Medios | `GET /api/v2/movies/:id` | Página de película. |
| | `GET /api/v2/movies/:id/sittings` | Sesiones para terminar la película. |
| | `GET /api/v2/series/:id` | Página de serie. |
| | `GET /api/v2/episodes/:id` | Página de episodio. |
| | `GET /api/v2/artists/:id` | Página de artista. |
| | `GET /api/v2/albums/:id` | Página de álbum. |
| | `GET /api/v2/albums/:id/full-listens` | Álbumes escuchados completos. |
| | `GET /api/v2/tracks/:id` | Panel lateral de pista. |
| | `GET /api/v2/items/:id/route` | A qué página corresponde un id. |
| | `GET /api/v2/items/:id/marks` | «Marcado como visto» (datos del plugin). Desde el principio. |
| Bibliotecas | `GET /api/v2/libraries` | Una tarjeta por biblioteca. |
| | `GET /api/v2/libraries/:id` | Tarjeta de la biblioteca, elementos paginados (`q`; `sort`: `name`, `views`, `viewers`, `watchSeconds`), géneros, métodos, nunca vistos, tiempo hasta verlo. |
| | `GET /api/v2/libraries/:id/decades` | Décadas vistas vs catálogo. |
| | `GET /api/v2/libraries/:id/growth` | Crecimiento vs consumo. |
| | `GET /api/v2/libraries/:id/first-view-delay` | Plazo entre la incorporación y la primera vista (datos del plugin). |
| Usuarios | `GET /api/v2/users` | Todos los usuarios con sus totales. |
| | `GET /api/v2/users/:id` | Página de usuario. |
| | `GET /api/v2/users/retention` | Retención semanal. |
| | `GET /api/v2/users/share` | Parte del tiempo de reproducción a lo largo del tiempo. |
| | `GET /api/v2/users/:id/languages` | VO o doblaje. |
| | `GET /api/v2/users/:id/logins` | Inicios de sesión (datos del plugin). |
| | `GET /api/v2/concurrency` | `date=YYYY-MM-DD` (por defecto, hoy): sesiones del día y reproducciones simultáneas por franja de 15 minutos. |
| | `GET /api/v2/recap/:userId/:period` | Resumen; `period` es `YYYY` o `YYYY-MM`. |
| Análisis | `GET /api/v2/insights/completion`, `sessions`, `resumes`, `rewatches`, `genres`, `moments`, `pauses`, `binges`, `rhythm`, `skips` | Una ruta por tarjeta de la [página Análisis](/docs/dashboard/insights). |
| Descubrir | `GET /api/v2/discover/unwatched`, `abandoned`, `added`, `storage` | Una ruta por tarjeta de la [página Descubrir](/docs/dashboard/discover). |
| Reproducción | `GET /api/v2/playback/methods`, `clients`, `quality`, `network` | La [página Reproducción](/docs/dashboard/playback). |
| Fuentes | `GET /api/v2/data-quality` | Fuentes de las reproducciones y detalles capturados. |

### Ejemplo

```bash
TOKEN="eyJhbGciOi…"

# Noviembre de 2026, comparado con octubre
curl -s -H "Authorization: Bearer $TOKEN" \
  "http://jellystics:3000/api/v2/overview?from=2026-11-01&to=2026-12-01&compare=1"

# Todas las vistas de un usuario en 2026, en CSV
curl -s -H "Authorization: Bearer $TOKEN" -o alice-2026.csv \
  "http://jellystics:3000/api/v2/history.csv?from=2026-01-01&to=2027-01-01&userId=<id>&views=1"
```

## Prometheus: `/metrics`

`GET /metrics` con una **clave API**. Consulta [Prometheus](/docs/integrations/prometheus) y la
[referencia de métricas](/docs/integrations/metrics).

## Rutas de autenticación

| Ruta | Autenticación | Descripción |
|---|---|---|
| `GET /auth/isConfigured` | Pública | `{"state":0}` antes de la configuración, `{"state":1,"jellyfinUrl":…,"timezone":…}` después; `503` cuando la base de datos está caída. La usa la comprobación de estado del contenedor. |
| `POST /auth/check-server` | Pública | Hace ping a Jellyfin y devuelve su nombre. Antes de la configuración hace ping a la `url` del cuerpo; después, solo al servidor configurado. |
| `POST /auth/configSetup` | Pública antes de la configuración, administrador después | Guarda la URL y la clave API de Jellyfin (`JF_HOST`, `JF_API_KEY`). |
| `POST /auth/jellyfin-login` | Pública | Inicia sesión: `username`, `password`, `deviceId`, `deviceName`. Devuelve `token`. |
| `GET /auth/session` | Token o cookie | Devuelve el token (restaurado desde la cookie HttpOnly si el navegador lo perdió) y renueva la cookie. |
| `GET /auth/me` | Sesión | `userId`, `userName`, `isAdmin`. |
| `POST /auth/logout` | Sesión | Termina la sesión y revoca su token de Jellyfin. `204`. |

## Rutas de administración

Todas necesitan una **sesión**.

| Grupo | Rutas |
|---|---|
| Configuración | `GET /api/getconfig`, `POST /api/setconfig`, `GET /api/TrackedLibraries`, `POST /api/setExcludedLibraries`, `GET /api/UntrackedUsers`, `POST /api/setUntrackedUsers`, `GET /api/CheckForUpdates` (`check_failed: true` cuando no se puede llegar a GitHub) |
| Claves API | `GET /api/keys`, `POST /api/keys` (`{"name":…}`), `DELETE /api/keys` (`{"key":…}`) |
| Tareas | `GET /api/getTasks`, `POST /api/runTask/:name` (nombre de la tarea, p. ej. `Full%20Jellyfin%20Sync`), `GET /api/getTaskSettings`, `POST /api/setTaskSettings` (`taskname`, `cronExpression`, `enabled`) (`409` mientras una tarea se ejecuta o espera) |
| Sincronización | `POST /sync/full`, `POST /sync/libraries`, `POST /sync/users`, `GET /sync/status`, `POST /sync/fetchItem`, `POST /sync/importPlaybackBackup` (`file` multipart, TSV de Playback Reporting) (`full` y `libraries` responden `409` mientras una tarea se ejecuta o espera) |
| Plugin (administrador) | `GET /api/plugin/status`, `POST /api/plugin/push-history`, `GET /api/plugin/push-history/status`, `POST /api/plugin/resync` |
| Copias de seguridad | `GET /backup/files`, `GET /backup/files/:name` (descarga), `GET /backup/beginBackup` (creación), `GET /backup/restore/:filename`, `POST /backup/upload` (`file` multipart), `DELETE /backup/files/:name`, `GET /api/getBackupTables`, `POST /api/setExcludedBackupTable` (`{"table": …}`, la activa o desactiva) |
| Datos | `POST /api/deletePlaybackActivity` (`{"ids":[…]}`), `DELETE /api/item/purge`, `DELETE /api/library/purge`, `DELETE /api/libraryItems/purge` (`{"id":…,"withActivity":true}`) |
| Webhooks | `GET /webhooks/`, `POST /webhooks/`, `GET /webhooks/:id`, `PUT /webhooks/:id`, `DELETE /webhooks/:id`, `POST /webhooks/:id/test`, `GET /webhooks/event-status`, `POST /webhooks/toggle-event/:eventType` |
| Push | `GET /push/vapid-key`, `POST /push/subscribe`, `DELETE /push/subscribe`, `POST /push/test` |
| Registros | `GET /logs/getLogs` (las 50 últimas entradas) |
| Usuarios | `GET /api/users`, `GET /api/users/:id` |
| En directo | `GET /sessions/current` (las sesiones de Jellyfin) |

::: danger Borrar datos
`/api/deletePlaybackActivity` y las rutas `purge` borran filas definitivamente. Haz antes una
[copia de seguridad](/docs/administration/backup-restore).
:::

## Actualizaciones en directo: Socket.IO

`/socket.io/` sirve Socket.IO 4 (Engine.IO 4, polling y después WebSocket). El cliente envía su token de sesión en el
`auth` de la conexión (`{"token": "…"}`). Eventos:

| Evento | Contenido |
|---|---|
| `sessions` | Las sesiones de Jellyfin, cada 5 segundos. |
| `TaskLog` | Una línea de la salida de una tarea. |

## Imágenes: `/proxy`

`GET /proxy/Items/Images/Primary?id=<item id>` (también `Backdrop`, `Thumb`, `Logo`, `Banner`, `Art`, y
`/proxy/Users/Images/Primary`) devuelve una imagen de Jellyfin a través de Jellystics. Es pública, para que funcionen
las etiquetas `<img>`; solo se aceptan rutas de imagen e ids bien formados. Los parámetros de tamaño (`fillWidth`,
`fillHeight`, `maxWidth`, `maxHeight`, `width`, `height`, `quality`, `tag`, `format`) se transmiten tal cual.

## Mis estadísticas: `/api/me`

Solo las llama el plugin Jellystics, en nombre del usuario de Jellyfin, con las cabeceras del plugin: `health`,
`profile`, `overview`, `top`, `history`, `types`, `habits`, `devices`, `scatter`. No se aceptan las sesiones del panel.
Consulta la [API del plugin](/docs/plugin/api).

## Siguientes pasos

::: cards
- [Desarrollo](/docs/reference/development) Ejecuta Jellystics desde el código fuente.
- [Métricas](/docs/integrations/metrics) La forma estable de leer Jellystics desde otras herramientas.
:::
