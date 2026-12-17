---
title: Collected data
description: Where the plugin stores its data, every field of a play, and the library, user data and login events it records.
---

Everything the plugin records stays on your Jellyfin server, in one SQLite file. Jellystics reads a copy through the
plugin API; nothing is sent anywhere else.

## Where it is stored

```txt
<jellyfin config>/plugins/Jellyfin.Plugin.Jellystics/jellystics.db
```

- With the official Docker image, `<jellyfin config>` is the folder mounted on `/config`.
- The database runs in WAL mode, so you may see `jellystics.db-wal` and `jellystics.db-shm` next to it.
- Nothing is deleted automatically. Only the manual [purge](/docs/plugin/configuration#purge-plays-before) removes
  plays. A play takes about 1 KB: 10 000 plays are about 10 MB.

::: tip Back it up with Jellyfin
The file is a second copy of your history, independent of Jellystics. Include the Jellyfin configuration folder in your
backups. If you lose the Jellystics database, a [resync from the plugin](/docs/plugin/sync#resync-from-the-plugin)
brings every plugin play back.
:::

## Plays

One row per play.

| Group | Fields |
|---|---|
| Identity | `Id`, `PlaySessionId`, `UserId`, `UserName`, `ItemId`, `ItemName`, `ItemType` (Movie, Episode, Audio…), `SeriesId`, `SeriesName`, `SeasonId`, `AlbumId`, `AlbumName`, `ParentIndexNumber` (season), `IndexNumber` (episode or track), `MediaSourceId`, `LibraryId` |
| Time | `StartedAt`, `EndedAt` (UTC), `WatchedMs`, `PausedMs`, `PauseCount`, `SeekCount`, `SkippedMs`, `PositionStartTicks`, `PositionEndTicks`, `RunTimeTicks`, `PlayedToCompletion` |
| Context | `DeviceId`, `DeviceName`, `Client`, `ApplicationVersion`, `RemoteEndPoint`, `IsRemote`, `PlayMethod` (DirectPlay, DirectStream, Transcode) |
| Streams | `AudioStreamIndex`, `AudioLanguage`, `AudioCodec`, `SubtitleStreamIndex`, `SubtitleLanguage`, `StreamChanges` (every track change) |
| Transcoding | `VideoCodecFrom`, `VideoCodecTo`, `AudioCodecFrom`, `AudioCodecTo`, `IsVideoDirect`, `IsAudioDirect`, `Width`, `Height`, `SourceWidth`, `SourceHeight`, `Bitrate`, `Framerate`, `HwAccel`, `TranscodeReasons`, `VideoRange`, `VideoRangeType` |
| State | `State` (`open`, `closed`), `LastEventAt`, `Source`, `DurationRepaired`, `Version` |

`Source` tells where a play comes from:

| Source | Meaning |
|---|---|
| `plugin` | Recorded by the plugin from Jellyfin events. |
| `import-pbr` | Imported from the Playback Reporting database. |
| `import-jellystics` | Sent by Jellystics with [Save the history to the plugin](/docs/plugin/sync#save-the-history-to-the-plugin). |

Ticks are Jellyfin's time unit: 10 000 000 ticks = 1 second.

## Library events

Additions and removals of movies, episodes, music tracks, series and albums. Virtual items (missing episodes) and
extras are excluded.

| Kind | When |
|---|---|
| `present` | Snapshot of the existing catalog, taken once on the first start. |
| `added` | An item appeared in a library, with Jellyfin's creation date. |
| `removed` | An item was removed. |

Each event keeps the item, its type, its series or album, its library, runtime and file size. Jellystics uses them for
real addition dates, removals, and the delay between an addition and its first view, in the library statistics.

## User data events

Changes of the **played** and **favourite** marks, with Jellyfin's reason:

| Reason | Recorded when |
|---|---|
| `TogglePlayed` | Marked played or unplayed by hand. |
| `PlaybackFinished` | Marked played at the end of a playback. |
| `PlaybackStart` | Marked played, or set back to unplayed when a resumable item restarts. |
| `UpdateUserRating` | Added to or removed from favourites. |
| `UpdateUserData` | Played and favourite changes from other clients. |

Only real changes are recorded, not every progress save. Movie and episode pages show them, for example *Marked as
played by hand by 2 users*.

## Logins

Successful and failed sign-ins to Jellyfin: user, device, client and its version, remote address, success. User pages
show them in the **Logins** card; failed attempts are visible to administrators.

## Versions and cursors

Every insert or update, in any table, takes the next value of one global counter (`Version`). A reader asks for
“everything after version N” and gets the rows in order. This is how Jellystics syncs without missing or re-reading
data. Plays in progress get a new version at each checkpoint, so they are sent again as they grow.

The database schema is versioned and migrated automatically when the plugin is updated. A random **database id**
identifies the file: if it changes (database deleted or replaced), Jellystics reads everything again.

## Privacy

- The plugin stores user names, device names and the client IP address of each play and login. Remote addresses are
  what lets Jellystics tell local and remote plays apart, and geolocate remote ones if you enable it.
- Every Jellyfin user can see their own plays on **My statistics**; only administrators see everyone's in Jellystics.
- Purging the plugin does not remove the plays already synced to Jellystics.

## Next steps

::: cards
- [Sync with Jellystics](/docs/plugin/sync) How these tables reach Jellystics.
- [Plugin API](/docs/plugin/api) Read the data yourself.
:::
