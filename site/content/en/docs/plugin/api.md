---
title: Plugin API
description: The HTTP routes the Jellystics plugin serves under /Jellystics on the Jellyfin server, with their authentication, parameters and answers.
---

The plugin serves its API on the Jellyfin server, under `/Jellystics`. Jellystics uses it to sync; you can use it to
read the raw data yourself, for scripts or exports.

## Authentication

Except the **My statistics** routes, every route requires a Jellyfin **administrator** session or a Jellyfin **API
key**:

```bash
curl -H 'Authorization: MediaBrowser Token="<jellyfin api key>"' \
  http://192.168.1.10:8096/Jellystics/Info
```

JSON uses camelCase; dates are ISO 8601 in UTC.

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

| Field | Meaning |
|---|---|
| `schemaVersion` | Version of this API. Jellystics supports `1`. |
| `cursor` | The latest version number written. |
| `databaseId` | Random id of the plugin database; changes when it is recreated. |
| `meLinked`, `meReachable` | Whether Jellystics is linked, and whether the plugin's last health check of `<url>/api/me/health` succeeded. |
| `meError` | `null`, `unreachable` or `secretMismatch`. |
| `meSecretFingerprint` | The first 16 hex characters of the SHA-256 of the shared secret. |

## Reading data

| Route | Content |
|---|---|
| `GET /Jellystics/Plays` | Plays, open ones included. |
| `GET /Jellystics/LibraryEvents` | `present`, `added`, `removed`. |
| `GET /Jellystics/UserDataEvents` | Played and favourite marks. |
| `GET /Jellystics/Logins` | Sign-ins, failed ones included. |

| Parameter | Default | Meaning |
|---|---|---|
| `since` | `0` | Return rows with a version greater than this cursor. |
| `limit` | `500` | Page size, 1 to 1000. |

```json
{ "items": [ … ], "next": 58231, "hasMore": false }
```

Pass `next` as `since` to read the following page. Purged rows are not reported. The fields of each row are described
in [collected data](/docs/plugin/collected-data).

### Export every play

```bash title="export-plays.sh"
#!/bin/sh
# Writes every play recorded by the plugin to plays.jsonl, one JSON object per line.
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

It needs `curl` and `jq`.

## Linking Jellystics

| Route | Body | Effect |
|---|---|---|
| `POST /Jellystics/Link` | `{ "url": "http://…", "secret": "…" }` | Saves the Jellystics URL and secret (16 to 1024 characters, no spaces), then checks `GET <url>/api/me/health`. Answers `{ linked, reachable, error }`. |
| `POST /Jellystics/LinkOverride` | `{ "url": "http://…" }` or `{ "url": "" }` | Sets or clears the administrator URL override. Answers `{ saved, effectiveUrl, linked, reachable, error }`. |

URLs must be absolute `http` or `https`, without credentials, query or fragment. Jellystics calls `Link` by itself;
you only need `LinkOverride` to script the override.

## Import and purge

| Route | Body | Answer |
|---|---|---|
| `POST /Jellystics/Import/Plays` | `{ "items": [ play, … ] }`, at most 500 | `{ received, imported, skipped, rejected }`. Rows without id, user, item or start are rejected; existing ids are skipped, never overwritten. |
| `POST /Jellystics/Import/PlaybackReporting` | – | `202 { "started": true }`; `404` if the file is missing; `409` if an import is running. |
| `GET /Jellystics/Import/Status` | – | `State` (`idle`, `running`, `done`, `failed`), `Read`, `Imported`, `Skipped`, `Repaired`, `Error`, `FinishedAt`. |
| `POST /Jellystics/Purge` | `{ "before": "2025-01-01T00:00:00Z" }` | `{ "deleted": 1234 }`. Closed plays only. |

## My statistics

| Route | Authentication | Role |
|---|---|---|
| `GET /Jellystics/Me/client.js` | None | The script that adds the menu entry. |
| `GET /Jellystics/Me/{path}` | None | The page and its assets, relayed from Jellystics `/me/`. |
| `GET /Jellystics/Me/api/{path}` | Jellyfin user | The statistics of the signed-in user, relayed to Jellystics `/api/me/{path}` with the secret. |

Relay errors:

| Status | Meaning |
|---|---|
| `503 notLinked` | Jellystics has not linked itself yet. |
| `502 unreachable` | Jellyfin cannot reach the Jellystics URL. |
| `504` | Jellystics did not answer within 15 seconds. |
| `502 secretMismatch` | Jellystics refused the secret. |
| `502 badUpstream` | Jellystics answered something unexpected. |
| `400 badPath` | The path is not allowed. |
| `401 noUser` | No Jellyfin user: API keys have no user. |

## On the Jellystics side

The relay ends on these Jellystics routes. They are not meant to be called directly:

| Route | Requires |
|---|---|
| `GET /api/me/health` | The `X-Jellystics-Secret` header. Answers `401` without it. |
| `GET /api/me/profile`, `overview`, `top`, `history`, `types`, `habits`, `devices`, `scatter` | The secret and `X-Jellystics-User`, the id of a user Jellystics knows (`403` otherwise). |

The dashboard's own API is described in the [HTTP API reference](/docs/reference/http-api).
