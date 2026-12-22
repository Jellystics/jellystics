---
title: API HTTP
description: Les routes HTTP de Jellystics, comment s'authentifier, les paramètres communs de l'API de statistiques et un exemple de script.
---

Le tableau de bord est un client de la même API HTTP que celle que vous pouvez appeler vous-même. Cette page liste les
routes du serveur, regroupées par usage, avec l'authentification que chacune exige.

::: warning Pas une API publique stable
Ces routes sont faites pour le tableau de bord. Elles peuvent changer d'une version à l'autre. Pour des intégrations
durables, préférez les [métriques Prometheus](/docs/integrations/metrics), conçues pour rester stables.
:::

## Authentification

| Type | Comment | Utilisé par |
|---|---|---|
| **Public** | Rien. | Health check, connexion, affiches. |
| **Session** | `Authorization: Bearer <session token>`. Le jeton s'obtient en se connectant avec un administrateur Jellyfin. | Tout ce que fait le tableau de bord. |
| **Clé d'API** | `Authorization: Bearer <api key>` (**Réglages → Clés API**). | `/metrics` uniquement. |
| **Plugin** | En-têtes `X-Jellystics-Secret` et `X-Jellystics-User`, définis par le plugin Jellystics. | `/api/me/*` uniquement. |

Une clé d'API n'ouvre **pas** les routes de session, et un jeton de session n'ouvre pas `/metrics`.

### Obtenir un jeton de session pour un script

```bash
curl -s -X POST http://jellystics:3000/auth/jellyfin-login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"…","deviceId":"my-script","deviceName":"Stats export script"}'
```

```json
{"token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9…"}
```

- Le compte doit être administrateur Jellyfin (`403 {"error":"Admin access required"}` sinon).
- Jellyfin liste la session comme un appareil nommé d'après `deviceName`. Gardez le même `deviceId` d'une exécution à
  l'autre : se reconnecter avec lui remplace le jeton précédent au lieu d'ajouter un appareil.
- Le jeton est valable jusqu'à `POST /auth/logout`, jusqu'à ce que Jellyfin le révoque, ou après 400 jours sans
  utilisation. Voir [Connexion et sessions](/docs/administration/sign-in-and-sessions).

### Codes de statut

| Code | Signification |
|---|---|
| `400` | Un paramètre est invalide : `{"error":"invalid from"}`, `{"error":"from must be before to"}`… |
| `401` | Pas de jeton, ou la session a pris fin. Les 401 de Jellystics lui-même portent l'en-tête `X-Jellystics-Auth: invalid`. |
| `403` | Connecté, mais non autorisé (`admin only`). |
| `404` | Identifiant inconnu : `{"error":"not found"}`. |
| `503` | La session n'a pas pu être vérifiée (base indisponible) : `{"error":"session check unavailable, retry later"}`. Réessayez ; la session est conservée. |

## Statistiques : `/api/v2`

Toutes les routes exigent une **session**. Elles répondent en JSON (`history.csv` répond en CSV).

### Paramètres communs

| Paramètre | Format | Défaut | Description |
|---|---|---|---|
| `from` | `YYYY-MM-DD` | 30 jours avant `to` | Premier jour, inclus, à minuit local (fuseau horaire du serveur). |
| `to` | `YYYY-MM-DD` | demain | Dernier jour, **exclu**. `from=2026-11-01&to=2026-12-01` correspond au mois de novembre. |
| `compare` | `1`, `true` | désactivé | Ajoute la période précédente de même nombre de jours, se terminant à `from`. |
| `userId` | identifiant d'utilisateur Jellyfin | tous | Uniquement les lectures de cet utilisateur. |
| `libraryId` | identifiant de bibliothèque Jellyfin | toutes | Uniquement les lectures de cette bibliothèque. |
| `type` | `movie`, `series`, `music` | tous | Un seul type. `movies`, `tvshows`, `episode` et `audio` sont aussi acceptés. |
| `page` | entier ≥ 1 | `1` | Page d'une liste paginée. |
| `pageSize` | entier ≥ 1 | `25` | Lignes par page, `200` au plus. |
| `sort`, `desc` | voir la route | | Colonne et sens de tri d'une liste. |
| `q` | texte | | Filtre texte d'une liste. |

- `to` est plafonné à un an dans le futur, `from` à 1970.
- Une plage de plus de 366 jours commence à la première lecture enregistrée (pour que « depuis le début » ne renvoie
  pas des décennies de jours vides).
- Les pages des médias (film, série, épisode, artiste, album, piste) n'utilisent que la plage et `userId`.

### Routes

| Groupe | Route | Description |
|---|---|---|
| Vue d'ensemble | `GET /api/v2/overview` | Tuiles, séries quotidiennes (hebdomadaires au-delà de 400 jours), top contenus, top utilisateurs, méthodes de lecture, grille jour de la semaine × heure, pic de flux simultanés, ce jour-là. |
| | `GET /api/v2/overview/plays` | Un point par lecture, les 5 000 plus récentes de la plage. |
| | `GET /api/v2/overview/libraries-daily` | Vues par jour (ou par semaine) et par bibliothèque. |
| Historique | `GET /api/v2/history` | Lectures paginées. Filtres supplémentaires : `seriesId`, `client`, `device`, `method` (`direct`, `stream`, `transcode`), `views=1` (vues seulement), `q`. `sort` : `startedAt` (par défaut), `watchSeconds`, `completion` ; plus récentes d'abord sauf avec `desc=0`. |
| | `GET /api/v2/history.csv` | La même chose, toutes les lignes, en CSV. |
| | `GET /api/v2/history/calendar` | `month=YYYY-MM` (par défaut : ce mois-ci) : vues et jusqu'à 6 titres par jour. Ignore `from` / `to`. |
| Recherche | `GET /api/v2/search` | `q` (100 caractères au plus) : jusqu'à 8 titres et 8 utilisateurs. |
| Médias | `GET /api/v2/movies/:id` | Page d'un film. |
| | `GET /api/v2/movies/:id/sittings` | Séances pour finir le film. |
| | `GET /api/v2/series/:id` | Page d'une série. |
| | `GET /api/v2/episodes/:id` | Page d'un épisode. |
| | `GET /api/v2/artists/:id` | Page d'un artiste. |
| | `GET /api/v2/albums/:id` | Page d'un album. |
| | `GET /api/v2/albums/:id/full-listens` | Albums écoutés en entier. |
| | `GET /api/v2/tracks/:id` | Panneau latéral d'une piste. |
| | `GET /api/v2/items/:id/route` | La page à laquelle appartient un identifiant. |
| | `GET /api/v2/items/:id/marks` | « Marqué vu » (données du plugin). Depuis le début. |
| Bibliothèques | `GET /api/v2/libraries` | Une carte par bibliothèque. |
| | `GET /api/v2/libraries/:id` | Carte de la bibliothèque, contenus paginés (`q` ; `sort` : `name`, `views`, `viewers`, `watchSeconds`), genres, méthodes, jamais vus, temps jusqu'au visionnage. |
| | `GET /api/v2/libraries/:id/decades` | Décennies regardées vs catalogue. |
| | `GET /api/v2/libraries/:id/growth` | Croissance vs consommation. |
| | `GET /api/v2/libraries/:id/first-view-delay` | Délai ajout → premier visionnage (données du plugin). |
| Utilisateurs | `GET /api/v2/users` | Tous les utilisateurs avec leurs totaux. |
| | `GET /api/v2/users/:id` | Page d'un utilisateur. |
| | `GET /api/v2/users/retention` | Rétention hebdomadaire. |
| | `GET /api/v2/users/share` | Part du temps de lecture dans le temps. |
| | `GET /api/v2/users/:id/languages` | VO ou VF. |
| | `GET /api/v2/users/:id/logins` | Connexions (données du plugin). |
| | `GET /api/v2/concurrency` | `date=YYYY-MM-DD` (par défaut aujourd'hui) : sessions du jour et lectures simultanées par tranche de 15 minutes. |
| | `GET /api/v2/recap/:userId/:period` | Récap ; `period` vaut `YYYY` ou `YYYY-MM`. |
| Analyses | `GET /api/v2/insights/completion`, `sessions`, `resumes`, `rewatches`, `genres`, `moments`, `pauses`, `binges`, `rhythm`, `skips` | Une route par carte de la [page Analyses](/docs/dashboard/insights). |
| Découverte | `GET /api/v2/discover/unwatched`, `abandoned`, `added`, `storage` | Une route par carte de la [page Découverte](/docs/dashboard/discover). |
| Lecture | `GET /api/v2/playback/methods`, `clients`, `quality`, `network` | La [page Lecture](/docs/dashboard/playback). |
| Sources | `GET /api/v2/data-quality` | Sources des lectures et détails capturés. |

### Exemple

```bash
TOKEN="eyJhbGciOi…"

# Novembre 2026, comparé à octobre
curl -s -H "Authorization: Bearer $TOKEN" \
  "http://jellystics:3000/api/v2/overview?from=2026-11-01&to=2026-12-01&compare=1"

# Toutes les vues d'un utilisateur en 2026, en CSV
curl -s -H "Authorization: Bearer $TOKEN" -o alice-2026.csv \
  "http://jellystics:3000/api/v2/history.csv?from=2026-01-01&to=2027-01-01&userId=<id>&views=1"
```

## Prometheus : `/metrics`

`GET /metrics` avec une **clé d'API**. Voir [Prometheus](/docs/integrations/prometheus) et la
[référence des métriques](/docs/integrations/metrics).

## Routes d'authentification

| Route | Auth | Description |
|---|---|---|
| `GET /auth/isConfigured` | Public | `{"state":0}` avant la configuration, `{"state":1,"jellyfinUrl":…,"timezone":…}` après ; `503` quand la base est indisponible. Utilisée par le health check du conteneur. |
| `POST /auth/check-server` | Public | Interroge Jellyfin et renvoie son nom. Avant la configuration, elle interroge l'`url` du corps ; après, uniquement le serveur configuré. |
| `POST /auth/configSetup` | Public avant la configuration, admin après | Enregistre l'URL et la clé d'API de Jellyfin (`JF_HOST`, `JF_API_KEY`). |
| `POST /auth/jellyfin-login` | Public | Connexion : `username`, `password`, `deviceId`, `deviceName`. Renvoie `token`. |
| `GET /auth/session` | Jeton ou cookie | Renvoie le jeton (restauré depuis le cookie HttpOnly si le navigateur l'a perdu) et renouvelle le cookie. |
| `GET /auth/me` | Session | `userId`, `userName`, `isAdmin`. |
| `POST /auth/logout` | Session | Met fin à la session et révoque son jeton Jellyfin. `204`. |

## Routes d'administration

Toutes exigent une **session**.

| Groupe | Routes |
|---|---|
| Configuration | `GET /api/getconfig`, `POST /api/setconfig`, `GET /api/TrackedLibraries`, `POST /api/setExcludedLibraries`, `GET /api/UntrackedUsers`, `POST /api/setUntrackedUsers`, `GET /api/CheckForUpdates` (`check_failed: true` quand GitHub est injoignable) |
| Clés d'API | `GET /api/keys`, `POST /api/keys` (`{"name":…}`), `DELETE /api/keys` (`{"key":…}`) |
| Tâches | `GET /api/getTasks`, `POST /api/runTask/:name` (nom de la tâche, par ex. `Full%20Jellyfin%20Sync`), `GET /api/getTaskSettings`, `POST /api/setTaskSettings` (`taskname`, `cronExpression`, `enabled`) (`409` tant qu’une tâche tourne ou attend) |
| Synchronisation | `POST /sync/full`, `POST /sync/libraries`, `POST /sync/users`, `GET /sync/status`, `POST /sync/fetchItem`, `POST /sync/importPlaybackBackup` (`file` en multipart, TSV Playback Reporting) (`full` et `libraries` répondent `409` tant qu’une tâche tourne ou attend) |
| Plugin (admin) | `GET /api/plugin/status`, `POST /api/plugin/push-history`, `GET /api/plugin/push-history/status`, `POST /api/plugin/resync` |
| Sauvegardes | `GET /backup/files`, `GET /backup/files/:name` (téléchargement), `GET /backup/beginBackup` (création), `GET /backup/restore/:filename`, `POST /backup/upload` (`file` en multipart), `DELETE /backup/files/:name`, `GET /api/getBackupTables`, `POST /api/setExcludedBackupTable` (`{"table": …}`, l’active ou la désactive) |
| Données | `POST /api/deletePlaybackActivity` (`{"ids":[…]}`), `DELETE /api/item/purge`, `DELETE /api/library/purge`, `DELETE /api/libraryItems/purge` (`{"id":…,"withActivity":true}`) |
| Webhooks | `GET /webhooks/`, `POST /webhooks/`, `GET /webhooks/:id`, `PUT /webhooks/:id`, `DELETE /webhooks/:id`, `POST /webhooks/:id/test`, `GET /webhooks/event-status`, `POST /webhooks/toggle-event/:eventType` |
| Push | `GET /push/vapid-key`, `POST /push/subscribe`, `DELETE /push/subscribe`, `POST /push/test` |
| Journaux | `GET /logs/getLogs` (les 50 dernières entrées) |
| Utilisateurs | `GET /api/users`, `GET /api/users/:id` |
| En direct | `GET /sessions/current` (les sessions Jellyfin) |

::: danger Supprimer des données
`/api/deletePlaybackActivity` et les routes `purge` suppriment des lignes définitivement. Faites d'abord une
[sauvegarde](/docs/administration/backup-restore).
:::

## Mises à jour en direct : Socket.IO

`/socket.io/` sert Socket.IO 4 (Engine.IO 4, polling puis WebSocket). Le client envoie son jeton de session dans l'`auth`
de connexion (`{"token": "…"}`). Événements :

| Événement | Contenu |
|---|---|
| `sessions` | Les sessions Jellyfin, toutes les 5 secondes. |
| `TaskLog` | Une ligne de sortie de tâche. |

## Images : `/proxy`

`GET /proxy/Items/Images/Primary?id=<item id>` (ainsi que `Backdrop`, `Thumb`, `Logo`, `Banner`, `Art`, et
`/proxy/Users/Images/Primary`) renvoie une image Jellyfin via Jellystics. Publique, pour que les balises `<img>`
fonctionnent ; seuls les chemins d'image et les identifiants bien formés sont acceptés. Les paramètres de taille
(`fillWidth`, `fillHeight`, `maxWidth`, `maxHeight`, `width`, `height`, `quality`, `tag`, `format`) sont transmis.

## Mes statistiques : `/api/me`

Appelées uniquement par le plugin Jellystics, au nom de l'utilisateur Jellyfin, avec les en-têtes du plugin : `health`,
`profile`, `overview`, `top`, `history`, `types`, `habits`, `devices`, `scatter`. Les sessions du tableau de bord ne
sont pas acceptées. Voir [API du plugin](/docs/plugin/api).

## Et ensuite

::: cards
- [Développement](/docs/reference/development) Lancer Jellystics depuis les sources.
- [Métriques](/docs/integrations/metrics) La façon stable de lire Jellystics depuis d'autres outils.
:::
