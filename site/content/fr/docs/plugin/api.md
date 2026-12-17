---
title: API du plugin
description: Les routes HTTP que le plugin Jellystics sert sous /Jellystics sur le serveur Jellyfin, avec leur authentification, leurs paramètres et leurs réponses.
---

Le plugin sert son API sur le serveur Jellyfin, sous `/Jellystics`. Jellystics s'en sert pour se synchroniser ; vous
pouvez l'utiliser pour lire vous-même les données brutes, pour des scripts ou des exports.

## Authentification

À l'exception des routes **Mes statistiques**, chaque route exige une session **administrateur** Jellyfin ou une
**clé d'API** Jellyfin :

```bash
curl -H 'Authorization: MediaBrowser Token="<jellyfin api key>"' \
  http://192.168.1.10:8096/Jellystics/Info
```

Le JSON utilise le camelCase ; les dates sont en ISO 8601, en UTC.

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

| Champ | Signification |
|---|---|
| `schemaVersion` | Version de cette API. Jellystics prend en charge `1`. |
| `cursor` | Le dernier numéro de version écrit. |
| `databaseId` | Identifiant aléatoire de la base du plugin ; change quand elle est recréée. |
| `meLinked`, `meReachable` | Si Jellystics est relié, et si la dernière vérification de santé de `<url>/api/me/health` par le plugin a réussi. |
| `meError` | `null`, `unreachable` ou `secretMismatch`. |
| `meSecretFingerprint` | Les 16 premiers caractères hexadécimaux du SHA-256 du secret partagé. |

## Lire les données

| Route | Contenu |
|---|---|
| `GET /Jellystics/Plays` | Les lectures, y compris celles en cours. |
| `GET /Jellystics/LibraryEvents` | `present`, `added`, `removed`. |
| `GET /Jellystics/UserDataEvents` | Marquages vu et favori. |
| `GET /Jellystics/Logins` | Connexions, y compris les échecs. |

| Paramètre | Défaut | Signification |
|---|---|---|
| `since` | `0` | Renvoie les lignes dont la version est supérieure à ce curseur. |
| `limit` | `500` | Taille de page, de 1 à 1000. |

```json
{ "items": [ … ], "next": 58231, "hasMore": false }
```

Passez `next` comme `since` pour lire la page suivante. Les lignes purgées ne sont pas renvoyées. Les champs de chaque
ligne sont décrits dans [les données collectées](/docs/plugin/collected-data).

### Exporter toutes les lectures

```bash title="export-plays.sh"
#!/bin/sh
# Écrit toutes les lectures enregistrées par le plugin dans plays.jsonl, un objet JSON par ligne.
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

Il nécessite `curl` et `jq`.

## Relier Jellystics

| Route | Corps | Effet |
|---|---|---|
| `POST /Jellystics/Link` | `{ "url": "http://…", "secret": "…" }` | Enregistre l'URL et le secret de Jellystics (16 à 1024 caractères, sans espace), puis vérifie `GET <url>/api/me/health`. Répond `{ linked, reachable, error }`. |
| `POST /Jellystics/LinkOverride` | `{ "url": "http://…" }` ou `{ "url": "" }` | Définit ou efface la surcharge d'URL de l'administrateur. Répond `{ saved, effectiveUrl, linked, reachable, error }`. |

Les URL doivent être absolues, en `http` ou `https`, sans identifiants, paramètres ni fragment. Jellystics appelle
`Link` de lui-même ; `LinkOverride` ne vous sert que pour scripter la surcharge.

## Import et purge

| Route | Corps | Réponse |
|---|---|---|
| `POST /Jellystics/Import/Plays` | `{ "items": [ play, … ] }`, 500 au plus | `{ received, imported, skipped, rejected }`. Les lignes sans identifiant, utilisateur, contenu ou début sont rejetées ; les identifiants existants sont ignorés, jamais écrasés. |
| `POST /Jellystics/Import/PlaybackReporting` | – | `202 { "started": true }` ; `404` si le fichier est absent ; `409` si un import est en cours. |
| `GET /Jellystics/Import/Status` | – | `State` (`idle`, `running`, `done`, `failed`), `Read`, `Imported`, `Skipped`, `Repaired`, `Error`, `FinishedAt`. |
| `POST /Jellystics/Purge` | `{ "before": "2025-01-01T00:00:00Z" }` | `{ "deleted": 1234 }`. Lectures fermées uniquement. |

## Mes statistiques

| Route | Authentification | Rôle |
|---|---|---|
| `GET /Jellystics/Me/client.js` | Aucune | Le script qui ajoute l'entrée de menu. |
| `GET /Jellystics/Me/{path}` | Aucune | La page et ses ressources, relayées depuis `/me/` de Jellystics. |
| `GET /Jellystics/Me/api/{path}` | Utilisateur Jellyfin | Les statistiques de l'utilisateur connecté, relayées vers `/api/me/{path}` de Jellystics avec le secret. |

Erreurs du relais :

| Statut | Signification |
|---|---|
| `503 notLinked` | Jellystics ne s'est pas encore relié. |
| `502 unreachable` | Jellyfin ne joint pas l'URL de Jellystics. |
| `504` | Jellystics n'a pas répondu en 15 secondes. |
| `502 secretMismatch` | Jellystics a refusé le secret. |
| `502 badUpstream` | Jellystics a répondu quelque chose d'inattendu. |
| `400 badPath` | Le chemin n'est pas autorisé. |
| `401 noUser` | Pas d'utilisateur Jellyfin : les clés d'API n'ont pas d'utilisateur. |

## Côté Jellystics

Le relais aboutit sur ces routes de Jellystics. Elles ne sont pas faites pour être appelées directement :

| Route | Exige |
|---|---|
| `GET /api/me/health` | L'en-tête `X-Jellystics-Secret`. Répond `401` sans lui. |
| `GET /api/me/profile`, `overview`, `top`, `history`, `types`, `habits`, `devices`, `scatter` | Le secret et `X-Jellystics-User`, l'identifiant d'un utilisateur que Jellystics connaît (`403` sinon). |

L'API propre du tableau de bord est décrite dans la [référence de l'API HTTP](/docs/reference/http-api).
