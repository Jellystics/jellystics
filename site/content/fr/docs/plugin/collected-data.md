---
title: Données collectées
description: Où le plugin stocke ses données, chaque champ d'une lecture, et les événements de bibliothèque, de données utilisateur et de connexion qu'il enregistre.
---

Tout ce que le plugin enregistre reste sur votre serveur Jellyfin, dans un seul fichier SQLite. Jellystics en lit une
copie via l'API du plugin ; rien n'est envoyé ailleurs.

## Où c'est stocké

```txt
<jellyfin config>/plugins/Jellyfin.Plugin.Jellystics/jellystics.db
```

- Avec l'image Docker officielle, `<jellyfin config>` est le dossier monté sur `/config`.
- La base fonctionne en mode WAL : vous pouvez voir `jellystics.db-wal` et `jellystics.db-shm` à côté.
- Rien n'est supprimé automatiquement. Seule la [purge](/docs/plugin/configuration#purger-les-lectures-avant-une-date)
  manuelle retire des lectures. Une lecture occupe environ 1 Ko : 10 000 lectures font environ 10 Mo.

::: tip Sauvegardez-la avec Jellyfin
Le fichier est une seconde copie de votre historique, indépendante de Jellystics. Incluez le dossier de configuration
de Jellyfin dans vos sauvegardes. Si vous perdez la base de Jellystics, une
[resynchronisation depuis le plugin](/docs/plugin/sync#resynchroniser-depuis-le-plugin) rapatrie toutes les lectures du
plugin.
:::

## Lectures

Une ligne par lecture.

| Groupe | Champs |
|---|---|
| Identité | `Id`, `PlaySessionId`, `UserId`, `UserName`, `ItemId`, `ItemName`, `ItemType` (Movie, Episode, Audio…), `SeriesId`, `SeriesName`, `SeasonId`, `AlbumId`, `AlbumName`, `ParentIndexNumber` (saison), `IndexNumber` (épisode ou piste), `MediaSourceId`, `LibraryId` |
| Temps | `StartedAt`, `EndedAt` (UTC), `WatchedMs`, `PausedMs`, `PauseCount`, `SeekCount`, `SkippedMs`, `PositionStartTicks`, `PositionEndTicks`, `RunTimeTicks`, `PlayedToCompletion` |
| Contexte | `DeviceId`, `DeviceName`, `Client`, `ApplicationVersion`, `RemoteEndPoint`, `IsRemote`, `PlayMethod` (DirectPlay, DirectStream, Transcode) |
| Flux | `AudioStreamIndex`, `AudioLanguage`, `AudioCodec`, `SubtitleStreamIndex`, `SubtitleLanguage`, `StreamChanges` (chaque changement de piste) |
| Transcodage | `VideoCodecFrom`, `VideoCodecTo`, `AudioCodecFrom`, `AudioCodecTo`, `IsVideoDirect`, `IsAudioDirect`, `Width`, `Height`, `SourceWidth`, `SourceHeight`, `Bitrate`, `Framerate`, `HwAccel`, `TranscodeReasons`, `VideoRange`, `VideoRangeType` |
| État | `State` (`open`, `closed`), `LastEventAt`, `Source`, `DurationRepaired`, `Version` |

`Source` indique d'où vient une lecture :

| Source | Signification |
|---|---|
| `plugin` | Enregistrée par le plugin à partir des événements Jellyfin. |
| `import-pbr` | Importée depuis la base de Playback Reporting. |
| `import-jellystics` | Envoyée par Jellystics avec [Sauvegarder l'historique dans le plugin](/docs/plugin/sync#sauvegarder-lhistorique-dans-le-plugin). |

Les ticks sont l'unité de temps de Jellyfin : 10 000 000 ticks = 1 seconde.

## Événements de bibliothèque

Les ajouts et retraits de films, d'épisodes, de pistes, de séries et d'albums. Les contenus virtuels (épisodes
manquants) et les bonus sont exclus.

| Type | Quand |
|---|---|
| `present` | Instantané du catalogue existant, pris une fois au premier démarrage. |
| `added` | Un contenu est apparu dans une bibliothèque, avec la date de création de Jellyfin. |
| `removed` | Un contenu a été retiré. |

Chaque événement conserve le contenu, son type, sa série ou son album, sa bibliothèque, sa durée et la taille du
fichier. Jellystics s'en sert pour les vraies dates d'ajout, les retraits et le délai entre un ajout et sa première vue,
dans les statistiques des bibliothèques.

## Événements de données utilisateur

Les changements des marquages **vu** et **favori**, avec la raison donnée par Jellyfin :

| Raison | Enregistré quand |
|---|---|
| `TogglePlayed` | Marqué vu ou non vu à la main. |
| `PlaybackFinished` | Marqué vu à la fin d'une lecture. |
| `PlaybackStart` | Marqué vu, ou remis en non vu quand un contenu repris recommence au début. |
| `UpdateUserRating` | Ajouté aux favoris ou retiré des favoris. |
| `UpdateUserData` | Changements de vu et de favori venant d'autres clients. |

Seuls les vrais changements sont enregistrés, pas chaque sauvegarde de progression. Les pages des films et des
épisodes les affichent, par exemple *Marqué vu à la main par 2 utilisateurs*.

## Connexions

Les connexions réussies et échouées à Jellyfin : utilisateur, appareil, client et sa version, adresse distante,
réussite. Les pages des utilisateurs les affichent dans la carte **Connexions** ; les tentatives échouées sont visibles
des administrateurs.

## Versions et curseurs

Chaque insertion ou mise à jour, dans n'importe quelle table, prend la valeur suivante d'un compteur global unique
(`Version`). Un lecteur demande « tout ce qui suit la version N » et reçoit les lignes dans l'ordre. C'est ainsi que
Jellystics se synchronise sans rien manquer ni rien relire. Les lectures en cours reçoivent une nouvelle version à
chaque point de contrôle : elles sont donc renvoyées à mesure qu'elles avancent.

Le schéma de la base est versionné et migré automatiquement lors des mises à jour du plugin. Un **identifiant de base**
aléatoire identifie le fichier : s'il change (base supprimée ou remplacée), Jellystics relit tout.

## Vie privée

- Le plugin stocke les noms d'utilisateur, les noms d'appareil et l'adresse IP du client de chaque lecture et
  connexion. Les adresses distantes permettent à Jellystics de distinguer les lectures locales des lectures à distance,
  et de géolocaliser ces dernières si vous l'activez.
- Chaque utilisateur Jellyfin peut voir ses propres lectures dans **Mes statistiques** ; seuls les administrateurs
  voient celles de tout le monde dans Jellystics.
- Purger le plugin ne supprime pas les lectures déjà synchronisées vers Jellystics.

## Et ensuite

::: cards
- [Synchronisation avec Jellystics](/docs/plugin/sync) Comment ces tables arrivent dans Jellystics.
- [API du plugin](/docs/plugin/api) Lisez les données vous-même.
:::
