---
title: Datos recopilados
description: Dónde guarda el plugin sus datos, todos los campos de una reproducción, y los eventos de biblioteca, de datos de usuario y de inicio de sesión que registra.
---

Todo lo que registra el plugin se queda en tu servidor Jellyfin, en un único archivo SQLite. Jellystics lee una copia
a través de la API del plugin; no se envía nada a ningún otro sitio.

## Dónde se guarda

```txt
<jellyfin config>/plugins/Jellyfin.Plugin.Jellystics/jellystics.db
```

- Con la imagen Docker oficial, `<jellyfin config>` es la carpeta montada en `/config`.
- La base de datos funciona en modo WAL, así que puedes ver `jellystics.db-wal` y `jellystics.db-shm` a su lado.
- No se borra nada automáticamente. Solo la [purga](/docs/plugin/configuration#purgar-las-reproducciones-anteriores-a-purge-plays-before) manual elimina
  reproducciones. Una reproducción ocupa aproximadamente 1 KB: 10 000 reproducciones son unos 10 MB.

::: tip Haz copia de seguridad junto con Jellyfin
El archivo es una segunda copia de tu historial, independiente de Jellystics. Incluye la carpeta de configuración de
Jellyfin en tus copias de seguridad. Si pierdes la base de datos de Jellystics, una
[resincronización desde el plugin](/docs/plugin/sync#resincronizar-desde-el-plugin) recupera todas las reproducciones del
plugin.
:::

## Reproducciones

Una fila por reproducción.

| Grupo | Campos |
|---|---|
| Identidad | `Id`, `PlaySessionId`, `UserId`, `UserName`, `ItemId`, `ItemName`, `ItemType` (Movie, Episode, Audio…), `SeriesId`, `SeriesName`, `SeasonId`, `AlbumId`, `AlbumName`, `ParentIndexNumber` (temporada), `IndexNumber` (episodio o pista), `MediaSourceId`, `LibraryId` |
| Tiempo | `StartedAt`, `EndedAt` (UTC), `WatchedMs`, `PausedMs`, `PauseCount`, `SeekCount`, `SkippedMs`, `PositionStartTicks`, `PositionEndTicks`, `RunTimeTicks`, `PlayedToCompletion` |
| Contexto | `DeviceId`, `DeviceName`, `Client`, `ApplicationVersion`, `RemoteEndPoint`, `IsRemote`, `PlayMethod` (DirectPlay, DirectStream, Transcode) |
| Flujos | `AudioStreamIndex`, `AudioLanguage`, `AudioCodec`, `SubtitleStreamIndex`, `SubtitleLanguage`, `StreamChanges` (cada cambio de pista) |
| Transcodificación | `VideoCodecFrom`, `VideoCodecTo`, `AudioCodecFrom`, `AudioCodecTo`, `IsVideoDirect`, `IsAudioDirect`, `Width`, `Height`, `SourceWidth`, `SourceHeight`, `Bitrate`, `Framerate`, `HwAccel`, `TranscodeReasons`, `VideoRange`, `VideoRangeType` |
| Estado | `State` (`open`, `closed`), `LastEventAt`, `Source`, `DurationRepaired`, `Version` |

`Source` indica de dónde viene una reproducción:

| Source | Significado |
|---|---|
| `plugin` | Registrada por el plugin a partir de los eventos de Jellyfin. |
| `import-pbr` | Importada desde la base de datos de Playback Reporting. |
| `import-jellystics` | Enviada por Jellystics con [Guardar el historial en el plugin](/docs/plugin/sync#guardar-el-historial-en-el-plugin). |

Los ticks son la unidad de tiempo de Jellyfin: 10 000 000 ticks = 1 segundo.

## Eventos de biblioteca

Incorporaciones y retiradas de películas, episodios, pistas de música, series y álbumes. Los elementos virtuales
(episodios que faltan) y los extras quedan excluidos.

| Tipo | Cuándo |
|---|---|
| `present` | Instantánea del catálogo existente, tomada una vez en el primer arranque. |
| `added` | Un elemento apareció en una biblioteca, con la fecha de creación de Jellyfin. |
| `removed` | Se eliminó un elemento. |

Cada evento conserva el elemento, su tipo, su serie o álbum, su biblioteca, su duración y el tamaño del archivo.
Jellystics los usa en las estadísticas de biblioteca para las fechas reales de incorporación, las retiradas y el plazo
entre una incorporación y su primera vista.

## Eventos de datos de usuario

Cambios en las marcas de **visto** y de **favorito**, con el motivo de Jellyfin:

| Motivo | Se registra cuando |
|---|---|
| `TogglePlayed` | Se marca como visto o no visto a mano. |
| `PlaybackFinished` | Se marca como visto al terminar una reproducción. |
| `PlaybackStart` | Se marca como visto, o vuelve a no visto cuando un elemento reanudable empieza de nuevo. |
| `UpdateUserRating` | Se añade a favoritos o se quita de ellos. |
| `UpdateUserData` | Cambios de visto y de favorito desde otros clientes. |

Solo se registran los cambios reales, no cada guardado del progreso. Las páginas de películas y episodios los muestran,
por ejemplo *Marcado como visto a mano por 2 usuarios*.

## Inicios de sesión

Inicios de sesión correctos y fallidos en Jellyfin: usuario, dispositivo, cliente y su versión, dirección remota,
resultado. Las páginas de usuario los muestran en la tarjeta **Inicios de sesión**; los intentos fallidos son visibles
para los administradores.

## Versiones y cursores

Cada inserción o actualización, en cualquier tabla, toma el siguiente valor de un contador global (`Version`). Un
lector pide «todo lo posterior a la versión N» y recibe las filas en orden. Así sincroniza Jellystics sin perder ni
volver a leer datos. Las reproducciones en curso reciben una nueva versión en cada punto de control, así que se
vuelven a enviar a medida que crecen.

El esquema de la base de datos tiene versiones y se migra automáticamente cuando se actualiza el plugin. Un **id de
base de datos** aleatorio identifica el archivo: si cambia (base de datos borrada o sustituida), Jellystics vuelve a
leerlo todo.

## Privacidad

- El plugin guarda los nombres de usuario, los nombres de dispositivo y la dirección IP del cliente de cada
  reproducción e inicio de sesión. Las direcciones remotas son las que permiten a Jellystics distinguir las
  reproducciones locales de las remotas, y geolocalizar estas últimas si lo activas.
- Cada usuario de Jellyfin puede ver sus propias reproducciones en **Mis estadísticas**; solo los administradores ven
  las de todos en Jellystics.
- Purgar el plugin no elimina las reproducciones ya sincronizadas con Jellystics.

## Siguientes pasos

::: cards
- [Sincronización con Jellystics](/docs/plugin/sync) Cómo llegan estas tablas a Jellystics.
- [API del plugin](/docs/plugin/api) Lee los datos tú mismo.
:::
