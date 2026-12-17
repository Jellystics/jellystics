---
title: Lecture et transcodage
description: Comment votre serveur diffuse ses flux : direct play, transcodages et leurs raisons, clients, résolutions, HDR, réseau et débit.
---

La page Lecture répond à la question **« mon serveur diffuse-t-il bien, et sinon, pourquoi ? »** Un transcodage coûte
du CPU ou du GPU, et souvent de la qualité d'image. Cette page montre combien de lectures sont transcodées, quels
clients en sont à l'origine et les raisons données par Jellyfin, pour corriger la cause (un réglage du client, un format
de sous-titres, une limite de débit) au lieu d'acheter du matériel.

![Page Lecture](shot:playback "Méthodes de lecture, raisons de transcodage, résolutions, HDR et débit sur les 30 derniers jours.")

## Les trois méthodes de lecture

| Méthode | Ce que fait le serveur | Coût |
|---|---|---|
| **Direct play** (**Direct**) | Envoie le fichier tel quel. | Aucun. |
| **Direct stream** | Réempaquette le fichier dans un autre conteneur, codecs inchangés. | Très léger. |
| **Transcodage** | Réencode la vidéo et/ou l'audio. | Lourd pour la vidéo, léger pour l'audio seul. |

## Les tuiles

| Tuile | Signification |
|---|---|
| **Direct play** | Part des vues lues directement. |
| **Transcodages** | Part des vues transcodées. |
| **Cause n°1** | La raison de transcodage la plus fréquente, avec sa part des transcodages. |
| **Client le plus transcodé** | L'application avec la plus forte part de lectures transcodées (parmi celles ayant au moins 5 vues), et cette part. |

Avec **Comparer à la période précédente** activé, les tuiles **Direct play** et **Transcodages** affichent l'écart en
points.

## Méthode de lecture par jour

Les vues par jour, réparties par méthode. Une hausse soudaine des transcodages un jour donné correspond souvent à un
nouvel appareil ou à une mise à jour d'un client.

## Clients et faux départs

**Clients** liste les applications avec la part de leurs lectures qui ont été transcodées. **Faux départs par client**
compte, par application, les lectures arrêtées avant 30 s, avec leur part transcodée : une application avec beaucoup de
faux départs *et* beaucoup de transcodages n'arrive probablement pas à démarrer certains fichiers.

## Résolution réellement servie

La résolution de la vidéo envoyée au client (**4K**, **1080p**, **720p**, **SD**), pour les vues vidéo. La note sous le
graphique indique combien de lectures de fichiers 4K ont été servies sous la 4K, à cause du client ou de la bande
passante.

## HDR

**HDR natif** (envoyé en HDR), **HDR → SDR (tone mapping)** (converti par le serveur, coûteux) et **SDR**. Beaucoup de
tone mapping signifie des fichiers HDR lus sur des écrans SDR : une version SDR du fichier, ou un client qui fait
lui-même le tone mapping, épargne beaucoup de travail au serveur.

## Pourquoi ça transcode

Les raisons que Jellyfin indique pour chaque transcodage, avec leur part. Les plus courantes :

| Raison | Cause habituelle et solution |
|---|---|
| **Conteneur non supporté** | Le client ne sait pas lire le conteneur (souvent du MKV dans un navigateur). En général, un direct stream peu coûteux. |
| **Codec vidéo non supporté** | HEVC ou AV1 sur un vieil appareil. Utilisez une application cliente qui le prend en charge, ou gardez une version H.264. |
| **Codec audio non supporté** | DTS, TrueHD sur une TV ou un navigateur. Transcodage audio seul : léger. |
| **Sous-titres non supportés (incrustation)** | Sous-titres image (PGS, VobSub) ou ASS stylés incrustés dans l'image : un transcodage vidéo complet. Choisissez des sous-titres SRT, ou un client qui sait les afficher. |
| **Débit trop élevé** | La limite de qualité ou de bande passante du client est inférieure au fichier. Relevez la limite dans le client, ou vérifiez la limite de diffusion à distance dans Jellyfin. |
| **Plage vidéo non supportée (HDR)** | HDR sur un écran SDR : tone mapping. |

Les autres raisons (profil, niveau, profondeur de couleur, canaux audio, piste audio externe, échec de la lecture
directe…) apparaissent avec leur nom Jellyfin traduit.

## Vidéo ou audio seul

*Un transcodage audio seul est léger ; un transcodage vidéo, non.* Les transcodages répartis entre **Audio seul**,
**Vidéo seule** et **Vidéo + audio**, avec la part utilisant l'**accélération matérielle**. Si la plupart de vos
transcodages sont audio seul, votre serveur va bien ; si la plupart sont vidéo sans accélération matérielle,
activez-la dans Jellyfin.

## Conversions

**Conversions** liste les codecs source → sortie (vidéo et audio), et **Conversions source → sortie** présente les
codecs vidéo sous forme de matrice : par exemple HEVC → H.264 sur la plupart des transcodages.

## Local ou à distance

*Part des lectures passant par Internet.* Chaque lecture est **Réseau local** ou **À distance** selon l'adresse du client
transmise par Jellyfin :

- les adresses privées (192.168.x.x, 10.x.x.x, 172.16–31.x.x, ULA IPv6), le loopback et le link-local sont locaux ;
- tout le reste est à distance, **y compris les adresses CGNAT** (100.64.0.0/10, utilisées par exemple par Tailscale).

Avec des identifiants MaxMind GeoLite (voir les [variables d'environnement](/docs/administration/environment-variables)),
**Lieu (géoloc IP)** liste les pays et les villes des lectures à distance. Sans eux, les lectures restent classées en
local ou à distance.

::: warning Tout apparaît en local ?
Si Jellyfin est derrière un reverse proxy qui ne transmet pas l'adresse du client, Jellyfin voit chaque client avec
l'adresse du proxy. Déclarez les proxys connus dans Jellyfin (**Tableau de bord → Réseau**) pour qu'il lise
`X-Forwarded-For`.
:::

## Débit

La distribution des débits des vues (de **< 2 Mb/s** à **≥ 40 Mb/s**), avec la **moyenne** et le **95e centile**
(95 % des vues étaient en dessous). Comparez le 95e centile à votre débit montant pour savoir si les spectateurs à
distance peuvent regarder vos meilleurs fichiers.

## Données collectées à partir du…

Les raisons, codecs, réseau et débit sont enregistrés avec chaque nouvelle lecture, mais les lectures plus anciennes
(imports, lectures enregistrées avant l'existence de ces informations) ne les ont pas. Quand la période commence avant
la première information enregistrée, les cartes indiquent *Données collectées à partir du…* et ne comptent que les
lectures qui en disposent.

## Et ensuite

::: cards
- [En direct](/docs/dashboard/live) Suivez les transcodages au moment où ils ont lieu.
- [Données collectées](/docs/plugin/collected-data) Les informations que le plugin et le suivi enregistrent.
:::
