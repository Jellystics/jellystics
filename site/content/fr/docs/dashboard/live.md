---
title: En direct
description: Ce qui est lu en ce moment sur votre serveur Jellyfin, comment chaque flux est diffusé, et l'activité du jour.
---

La page En direct répond à la question **« qui regarde quoi en ce moment, et le serveur suit-il ? »** Elle se met à jour
toute seule : Jellystics lit les sessions Jellyfin toutes les 5 secondes et les pousse vers la page par WebSocket. Rien
à actualiser.

![Page En direct](shot:live "Trois personnes en train de regarder : un direct play, un direct stream, un transcodage.")

Le sélecteur de période est masqué : cette page porte toujours sur maintenant et sur aujourd'hui.

## Les quatre tuiles

| Tuile | Signification |
|---|---|
| **Lectures en cours** | Nombre de lectures actives. |
| **Transcodages** | Les lectures que le serveur réencode. La note en dessous indique combien utilisent l'**accélération matérielle** (un GPU, Quick Sync, VAAPI…). |
| **Débit sortant** | Somme des débits des flux actifs, en Mb/s : ce que votre connexion montante doit supporter en ce moment. Pour un transcodage, c'est le débit de sortie ; sinon, le débit du fichier. |
| **Pic du jour** | Le plus grand nombre de lectures simultanées aujourd'hui, et à quelle heure. |

## Une carte par lecture

Chaque carte affiche l'affiche, le titre (avec *S2 · É4* pour un épisode), l'utilisateur, l'appareil et l'application,
le badge de méthode de lecture (**Direct**, **Direct stream**, **Transcodage**), un badge **En pause** en cas de pause,
et la barre de progression. Cliquez sur le titre ou l'utilisateur pour ouvrir sa page.

::: tip Repérer un client en difficulté
Une carte **Transcodage** sur une TV censée tout lire directement signifie généralement un format de sous-titres que
la TV ne sait pas afficher (le serveur l'incruste dans l'image) ou un codec audio qu'elle ne prend pas en charge. La
[page Lecture](/docs/dashboard/playback) liste les raisons indiquées par Jellyfin.
:::

## Débit sortant en direct

Une ligne par flux actif, le plus lourd en premier, avec sa méthode de lecture et son débit. Pratique pour trouver le
remux 4K qui sature une connexion distante.

## Lectures simultanées

L'activité du jour par tranches de 15 minutes : chaque barre est le plus grand nombre de lectures en même temps dans
cette tranche. La barre la plus haute est mise en évidence. Le graphique commence à la première heure active (8 h au
plus tard).

## Frise de la journée

Une ligne par personne, une barre par lecture, du début à la fin. Les barres qui se chevauchent montrent quand des
flux tournaient en même temps. Les lectures encore en cours s'étendent jusqu'à maintenant.

Les deux graphiques sont actualisés chaque minute et ont un bouton **CSV**.

## Rien n'apparaît ?

- **Aucune lecture en cours** avec *Les sessions apparaissent ici dès qu'une lecture démarre* : personne ne lit rien, ou
  Jellystics ne joint pas Jellyfin. Lancez une vidéo et attendez 5 secondes.
- Si les tuiles restent à **—**, la page ne joint pas Jellystics. Si les cartes ne se mettent jamais à jour alors que le
  reste du tableau de bord fonctionne, votre reverse proxy bloque probablement les WebSockets : voir
  [reverse proxy](/docs/administration/reverse-proxy).

## Ce qui est enregistré

La page En direct montre toutes les sessions que Jellyfin signale comme en lecture. Ce qui entre dans l'historique est
enregistré à part : par le [plugin Jellystics](/docs/plugin/tracking) s'il est installé, sinon par le suivi intégré
(qui écrit une lecture à sa fin). Seuls les films, épisodes et pistes de musique sont enregistrés : une bande-annonce
ou un bonus peut apparaître ici, mais jamais dans les statistiques.

## Et ensuite

::: cards
- [Historique](/docs/dashboard/history) Toutes les lectures terminées, avec filtres et export CSV.
- [Notifications push](/docs/integrations/push-notifications) Recevez une notification sur votre téléphone quand une lecture démarre.
:::
