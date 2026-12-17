---
title: API del plugin
description: Las rutas HTTP que sirve el plugin Jellystics bajo /Jellystics en el servidor Jellyfin, con su autenticación, sus parámetros y sus respuestas.
---

El plugin sirve su API en el servidor Jellyfin, bajo `/Jellystics`. Jellystics la usa para sincronizar; tú puedes
usarla para leer los datos en bruto, para scripts o exportaciones.

## Autenticación

Salvo las rutas de **Mis estadísticas**, todas las rutas requieren una sesión de **administrador** de Jellyfin o una
**clave API** de Jellyfin:

```bash
curl -H 'Authorization: MediaBrowser Token="<jellyfin api key>"' \
  http://192.168.1.10:8096/Jellystics/Info
```

El JSON usa camelCase; las fechas están en ISO 8601 en UTC.

## Info

`GET /Jellystics/Info`

```json
{
  "pluginVersion": "0.2.1.0",
  "schemaVersion": 1,
  "cursor": 58231,
  "databaseId": "0d6c…",
  "firstPlayAt": "2024-03-02T19:41:07Z",
  "counts": { "plays": 1840, "libraryEvents": 3512, "userDataEvents": 412, "logins": 96 },
  "serverTimeZone": "Europe/Paris",
  "meLinked": true,
  "meReachable": true,
  "meError": null,
  "meLinkedUrl": "http://192.168.1.20:3000",
  "meSecretFingerprint": "3f9a0c2b7d1e4a65"
}
```

| Campo | Significado |
|---|---|
| `schemaVersion` | Versión de esta API. Jellystics admite `1`. |
| `cursor` | El último número de versión escrito. |
| `databaseId` | Id aleatorio de la base de datos del plugin; cambia cuando se vuelve a crear. |
| `meLinked`, `meReachable` | Si Jellystics está vinculado, y si la última comprobación de estado de `<url>/api/me/health` hecha por el plugin tuvo éxito. |
| `meError` | `null`, `unreachable` o `secretMismatch`. |
| `meSecretFingerprint` | Los 16 primeros caracteres hexadecimales del SHA-256 del secreto compartido. |

## Leer los datos

| Ruta | Contenido |
|---|---|
| `GET /Jellystics/Plays` | Reproducciones, incluidas las abiertas. |
| `GET /Jellystics/LibraryEvents` | `present`, `added`, `removed`. |
| `GET /Jellystics/UserDataEvents` | Marcas de visto y de favorito. |
| `GET /Jellystics/Logins` | Inicios de sesión, incluidos los fallidos. |

| Parámetro | Por defecto | Significado |
|---|---|---|
| `since` | `0` | Devuelve las filas con una versión mayor que este cursor. |
| `limit` | `500` | Tamaño de página, de 1 a 1000. |

```json
{ "items": [ … ], "next": 58231, "hasMore": false }
```

Pasa `next` como `since` para leer la página siguiente. Las filas purgadas no se devuelven. Los campos de cada fila se
describen en [datos recopilados](/docs/plugin/collected-data).

### Exportar todas las reproducciones

```bash title="export-plays.sh"
#!/bin/sh
# Escribe todas las reproducciones registradas por el plugin en plays.jsonl, un objeto JSON por línea.
JF=http://192.168.1.10:8096
KEY=your-jellyfin-api-key
since=0
: > plays.jsonl
while :; do
  page=$(curl -s -H "Authorization: MediaBrowser Token=\"$KEY\"" "$JF/Jellystics/Plays?since=$since&limit=1000")
  echo "$page" | jq -c '.items[]' >> plays.jsonl
  since=$(echo "$page" | jq '.next')
  [ "$(echo "$page" | jq '.hasMore')" = "true" ] || break
done
wc -l plays.jsonl
```

Necesita `curl` y `jq`.

## Vincular Jellystics

| Ruta | Cuerpo | Efecto |
|---|---|---|
| `POST /Jellystics/Link` | `{ "url": "http://…", "secret": "…" }` | Guarda la URL y el secreto de Jellystics (de 16 a 1024 caracteres, sin espacios) y después comprueba `GET <url>/api/me/health`. Responde `{ linked, reachable, error }`. |
| `POST /Jellystics/LinkOverride` | `{ "url": "http://…" }` o `{ "url": "" }` | Define o borra la URL forzada por el administrador. Responde `{ saved, effectiveUrl, linked, reachable, error }`. |

Las URL deben ser `http` o `https` absolutas, sin credenciales, parámetros de consulta ni fragmento. Jellystics llama a
`Link` por sí mismo; solo necesitas `LinkOverride` para automatizar la URL forzada.

## Importación y purga

| Ruta | Cuerpo | Respuesta |
|---|---|---|
| `POST /Jellystics/Import/Plays` | `{ "items": [ play, … ] }`, 500 como máximo | `{ received, imported, skipped, rejected }`. Las filas sin id, usuario, elemento o inicio se rechazan; los ids existentes se omiten, nunca se sobrescriben. |
| `POST /Jellystics/Import/PlaybackReporting` | – | `202 { "started": true }`; `404` si falta el archivo; `409` si ya hay una importación en curso. |
| `GET /Jellystics/Import/Status` | – | `State` (`idle`, `running`, `done`, `failed`), `Read`, `Imported`, `Skipped`, `Repaired`, `Error`, `FinishedAt`. |
| `POST /Jellystics/Purge` | `{ "before": "2025-01-01T00:00:00Z" }` | `{ "deleted": 1234 }`. Solo reproducciones cerradas. |

## Mis estadísticas

| Ruta | Autenticación | Función |
|---|---|---|
| `GET /Jellystics/Me/client.js` | Ninguna | El script que añade la entrada del menú. |
| `GET /Jellystics/Me/{path}` | Ninguna | La página y sus recursos, transmitidos desde `/me/` de Jellystics. |
| `GET /Jellystics/Me/api/{path}` | Usuario de Jellyfin | Las estadísticas del usuario conectado, transmitidas a `/api/me/{path}` de Jellystics con el secreto. |

Errores de transmisión:

| Estado | Significado |
|---|---|
| `503 notLinked` | Jellystics aún no se ha vinculado. |
| `502 unreachable` | Jellyfin no llega a la URL de Jellystics. |
| `504` | Jellystics no respondió en 15 segundos. |
| `502 secretMismatch` | Jellystics rechazó el secreto. |
| `502 badUpstream` | Jellystics respondió algo inesperado. |
| `400 badPath` | La ruta no está permitida. |
| `401 noUser` | No hay usuario de Jellyfin: las claves API no tienen usuario. |

## Del lado de Jellystics

La transmisión termina en estas rutas de Jellystics. No están pensadas para llamarse directamente:

| Ruta | Requiere |
|---|---|
| `GET /api/me/health` | La cabecera `X-Jellystics-Secret`. Responde `401` sin ella. |
| `GET /api/me/profile`, `overview`, `top`, `history`, `types`, `habits`, `devices`, `scatter` | El secreto y `X-Jellystics-User`, el id de un usuario que Jellystics conoce (`403` en caso contrario). |

La API propia del panel se describe en la [referencia de la API HTTP](/docs/reference/http-api).
