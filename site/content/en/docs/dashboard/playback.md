---
title: Playback and transcoding
description: How your server delivers its streams: direct play, transcodes and their reasons, clients, resolutions, HDR, network and bitrate.
---

The playback page answers **"does my server stream well, and if not, why?"** A transcode costs CPU or GPU and often
picture quality. This page shows how many plays are transcoded, which clients cause them and the reasons Jellyfin
gives, so you can fix the cause (a client setting, a subtitle format, a bitrate limit) instead of buying hardware.

![Playback page](shot:playback "Play methods, transcode reasons, resolutions, HDR and bitrate over the last 30 days.")

## The three play methods

| Method | What the server does | Cost |
|---|---|---|
| **Direct play** (**Direct**) | Sends the file as is. | None. |
| **Direct stream** | Repackages the file in another container, codecs unchanged. | Very light. |
| **Transcode** | Re-encodes the video and/or the audio. | Heavy for video, light for audio only. |

## The tiles

| Tile | Meaning |
|---|---|
| **Direct play** | Share of views played directly. |
| **Transcodes** | Share of views transcoded. |
| **Top cause** | The most frequent transcode reason, with its share of the transcodes. |
| **Most transcoded client** | The app with the highest share of transcoded plays (among apps with at least 5 views), and that share. |

With **Compare to previous period** on, the **Direct play** and **Transcodes** tiles show the change in points.

## Play method per day

Views per day split by method. A sudden rise of transcodes on one day often matches a new device or a client
update.

## Clients and false starts

**Clients** lists the apps with the share of their plays that were transcoded. **False starts by client** counts
plays stopped before 30 s per app, with their transcoded share: an app with many false starts *and* many transcodes
probably fails to start some files.

## Resolution actually served

The resolution of the video sent to the client (**4K**, **1080p**, **720p**, **SD**), for video views. The note
under the chart says how many plays of 4K files were served below 4K, because of the client or the bandwidth.

## HDR

**Native HDR** (sent as HDR), **HDR → SDR (tone mapping)** (converted by the server, heavy), and **SDR**. Many tone
mappings mean HDR files played on SDR screens: an SDR version of the file, or a client that does tone mapping
itself, saves the server a lot of work.

## Why it transcodes

The reasons Jellyfin reports for each transcode, with their share. The most common:

| Reason | Usual cause and fix |
|---|---|
| **Container not supported** | The client cannot read the container (often MKV in a browser). Usually a cheap direct stream. |
| **Video codec not supported** | HEVC or AV1 on an old device. Use a client app that supports it, or keep an H.264 version. |
| **Audio codec not supported** | DTS, TrueHD on a TV or a browser. Audio-only transcode: light. |
| **Subtitles not supported (burn-in)** | Image subtitles (PGS, VobSub) or styled ASS burned into the picture: a full video transcode. Choose SRT subtitles, or a client that renders them. |
| **Bitrate too high** | The client's quality or bandwidth limit is lower than the file. Raise the limit in the client, or check the remote streaming limit in Jellyfin. |
| **Video range not supported (HDR)** | HDR on an SDR screen: tone mapping. |

Other reasons (profile, level, bit depth, audio channels, external audio track, direct play failed…) appear with
their Jellyfin name translated.

## Video or audio only

*An audio-only transcode is light; a video transcode is not.* Transcodes split between **Audio only**, **Video
only** and **Video + audio**, with the share using **hardware acceleration**. If most of your transcodes are audio
only, your server is fine; if most are video without hardware acceleration, enable it in Jellyfin.

## Conversions

**Conversions** lists the source → output codecs (video and audio), and **Source → output conversions** shows the
video codecs as a matrix: for example HEVC → H.264 on most transcodes.

## Local or remote

*Share of plays over the Internet.* Each play is **Local network** or **Remote** depending on the client address
Jellyfin reports:

- private addresses (192.168.x.x, 10.x.x.x, 172.16–31.x.x, IPv6 ULA), loopback and link-local are local;
- everything else is remote, **including CGNAT addresses** (100.64.0.0/10, used for example by Tailscale).

With MaxMind GeoLite credentials (see [environment variables](/docs/administration/environment-variables)),
**Place (IP geolocation)** lists the countries and cities of remote plays. Without them, plays are still classified
local or remote.

::: warning Everything shows as local?
If Jellyfin sits behind a reverse proxy that does not forward the client address, Jellyfin sees every client as the
proxy's address. Configure the known proxies in Jellyfin (**Dashboard → Networking**) so it reads
`X-Forwarded-For`.
:::

## Bitrate

The distribution of the bitrates of views (from **< 2 Mb/s** to **≥ 40 Mb/s**), with the **average** and the **95th
percentile** (95 % of views were below it). Compare the 95th percentile with your upload speed to know whether
remote viewers can watch your best files.

## Data collected since…

The reasons, codecs, network and bitrate are recorded with every new play, but older plays (imports, plays recorded
before these details existed) do not have them. When the period starts before the first recorded detail, the cards
say *Data collected since…* and count only the plays that have them.

## Next steps

::: cards
- [Live](/docs/dashboard/live) Watch the transcodes as they happen.
- [Collected data](/docs/plugin/collected-data) Which details the plugin and the tracker record.
:::
