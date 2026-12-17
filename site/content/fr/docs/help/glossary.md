---
title: Glossaire
description: Chaque terme utilisé dans les chiffres de Jellystics, défini exactement comme Jellystics le calcule.
---

Ces définitions sont les mêmes partout : le tableau de bord, la page [Mes statistiques](/docs/plugin/my-statistics) et
les [métriques Prometheus](/docs/integrations/metrics). Les jours, heures et jours de la semaine sont ceux du fuseau
horaire du serveur (`TZ`).

## Lectures

| Terme | Définition |
|---|---|
| **Lecture** | Une lecture d'un film, d'un épisode ou d'une piste de musique par une personne sur un appareil, du début à l'arrêt. Une ligne de l'[historique](/docs/dashboard/history). Les bandes-annonces, bonus et médias de thème ne sont jamais comptés. |
| **Clic** | Toute lecture, quelle que soit sa durée. |
| **Vue** | Une lecture d'au moins **30 secondes** réellement regardées (pauses exclues). Pour la musique, une vue s'appelle une **écoute**. |
| **Faux départ** | Un clic qui n'est jamais devenu une vue : arrêté avant 30 s. |
| **Skip** (musique) | Un clic sur une piste qui n'est jamais devenu une écoute. |
| **Taux de skip** | Skips ÷ clics. |
| **Temps de lecture** | La somme du temps réellement regardé sur toutes les lectures, clics compris. Les pauses, la mise en mémoire tampon et les retours en arrière n'ajoutent rien. |
| **Utilisateur actif** | Une personne ayant au moins une lecture sur la période. |
| **Spectateurs**, **auditeurs** | Les personnes distinctes qui ont regardé ou écouté un titre. |

## Complétion

| Terme | Définition |
|---|---|
| **Complétion** | Le point le plus loin atteint ÷ la durée, plafonnée à 100 %. Le point le plus loin est le plus grand de la position d'arrêt et du temps regardé. Inconnue quand la durée est inconnue, et tant qu'une lecture du plugin est en cours. |
| **Unité de visionnage** | Une personne × un titre × un jour. La complétion, les entonnoirs et les vues terminées comptent des unités : regarder un épisode en deux fois le même jour fait une seule unité, avec sa meilleure complétion. |
| **Complétion moyenne** | La moyenne des complétions des unités de visionnage de la période. |
| **Vue terminée** | Une unité dont la complétion est ≥ **90 %**. Pour les films et épisodes de 5 minutes ou plus enregistrés par le plugin, c'est le « lu jusqu'au bout » de Jellyfin lui-même qui décide. Les lectures en cours ne comptent jamais. |
| **Moitié atteinte** | Une unité dont la complétion est ≥ 50 % (étape de l'entonnoir). |
| **Abandon** | Une unité de visionnage d'un épisode qui n'est pas allée au bout. |
| **Abandonné** (Découverte) | Un film dont la meilleure complétion par une personne est comprise entre **10 % et 80 %**, ou une série dont une personne a vu de 10 à 80 % des épisodes, avec une dernière lecture il y a plus de **60 jours**. |
| **Écoute complète** (album) | Une écoute de piste qui a atteint 90 %. *Album entier* : une personne a écouté toutes les pistes de l'album le même jour. |

## Habitudes

| Terme | Définition |
|---|---|
| **Binge** | Une personne qui regarde au moins **3 épisodes différents** de la même série le même jour. |
| **Reprise** | Une vue qui a commencé **30 secondes ou plus** après le début du titre. |
| **Revisionnage** | Le même film ou épisode vu par la même personne sur deux jours différents ou plus ; pour une piste, deux écoutes ou plus. |
| **Durée des séances** | La durée d'une vue ; les faux départs sont exclus. |
| **Série de jours** | Les jours consécutifs avec au moins une lecture. La **série en cours** se termine aujourd'hui ou hier. |
| **Jours actifs** | Les jours avec au moins une lecture. |
| **Cadence** | Le délai entre la fin d'un épisode et le début du suivant par la même personne. |
| **Délai sortie → visionnage** | Le délai entre la date de diffusion d'un épisode et sa première vue. |
| **Temps jusqu'au visionnage** | Les jours entre la date d'ajout d'un titre au catalogue et sa première vue. |

## Personnes

| Terme | Définition |
|---|---|
| **Régularité** | Jours actifs ÷ jours de la période. |
| **Découverte** | Part des vues de la période sur des titres que la personne n'avait jamais vus avant la période. |
| **Concentration** | Part des vues de la période sur les 3 titres préférés de la personne. |
| **Rétention des utilisateurs** | Pour chacune des 8 dernières semaines : parmi les personnes actives cette semaine-là (S0), combien sont de nouveau actives 1, 2, 3… semaines plus tard. |
| **Rétention d'une série** | Spectateurs du dernier épisode régulier ÷ spectateurs du premier épisode (spéciaux exclus). |
| **VO ou VF** | *VO* quand la piste audio lue est dans la langue de la première piste audio principale du fichier. Les fichiers n'ayant qu'une seule langue audio ne sont pas comptés. |
| **Appareil obsolète** | Une version d'application plus ancienne que la plus récente vue pour la même application. |

## Lecture

| Terme | Définition |
|---|---|
| **Direct play** | Le fichier est envoyé tel quel. |
| **Direct stream** | Le fichier est réempaqueté dans un autre conteneur ; codecs inchangés. |
| **Transcodage** | Le serveur réencode la vidéo et/ou l'audio. |
| **Tone mapping** | La conversion d'une vidéo HDR en SDR pendant un transcodage. |
| **Lectures simultanées** | Le plus grand nombre de lectures en cours au même moment. La page En direct le compte par tranche de 15 minutes. |
| **Local / à distance** | D'après l'adresse du client transmise par Jellyfin : les adresses privées (RFC 1918, ULA IPv6), le loopback et le link-local sont locaux ; tout le reste est à distance, CGNAT compris (100.64.0.0/10, par ex. Tailscale). |
| **Saut court en début de lecture** | Avec le plugin : un saut en avant de 10 s à 15 % de la durée (3 min au plus) dans une lecture commencée au début. Probablement le générique : c'est une estimation. |

## Sources

| Terme | Définition |
|---|---|
| **Plugin** | Le [plugin Jellystics](/docs/plugin/overview) dans Jellyfin : il enregistre les lectures à partir des événements de lecture de Jellyfin. |
| **Suivi** | L'enregistreur intégré à Jellystics : il lit les sessions Jellyfin toutes les 5 secondes. Il reste en retrait tant que le plugin est actif. |
| **Actif** (plugin) | Le plugin a répondu à une synchronisation il y a moins de 2 minutes. |
| **Même lecture** | Deux enregistrements de la même lecture par deux sources : même personne, même titre, débuts à environ 2 minutes près (moins pour les pistes courtes) et durées similaires (à 60 s ou 20 % près). Les imports et restaurations les ignorent : une lecture n'est donc jamais comptée deux fois. |
| **Archivé** | Un titre ou une bibliothèque supprimé de Jellyfin. Ses lectures restent dans l'historique. |
| **Catalogue** | Les bibliothèques, titres, saisons, épisodes, albums et pistes lus depuis Jellyfin par la synchronisation. |

## Et ensuite

::: cards
- [Fonctionnement](/docs/getting-started/how-it-works) Du bouton Lecture jusqu'au graphique.
- [Données collectées](/docs/plugin/collected-data) Ce que chaque source enregistre.
:::
