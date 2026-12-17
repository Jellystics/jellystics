---
title: Historique
description: Toutes les lectures enregistrées par Jellystics, une ligne chacune, avec filtres, tri, calendrier mensuel et export CSV complet.
---

L'historique répond à la question **« qu'est-ce qui a été lu exactement, par qui, quand et comment ? »** Chaque lecture
est une ligne : un film, un épisode ou une piste lancé par une personne sur un appareil. Servez-vous-en pour vérifier
un chiffre d'une autre page, retrouver ce que quelqu'un a regardé hier soir ou exporter vos données.

![Tableau de l'historique](shot:history "L'historique des 30 derniers jours, filtré sur les vues seulement.")

Le sous-titre donne le nombre de lectures correspondant à la période et aux filtres, par exemple
*3 412 lectures sur la période*.

## Le tableau

| Colonne | Signification |
|---|---|
| **Date** | Début de la lecture (fuseau horaire du serveur). |
| **Utilisateur** | Qui l'a lancée. Cliquez pour ouvrir sa page. |
| **Contenu** | Le titre, avec la série et *S1 · É3* pour un épisode, ou l'album pour une piste. Cliquez pour l'ouvrir. |
| **Regardé** | Temps réellement regardé, pauses exclues. |
| **Complétion** | Jusqu'où la lecture est allée, de 0 à 100 % (voir le [glossaire](/docs/help/glossary)). Vide quand la durée du titre est inconnue, ou tant qu'une lecture du plugin est en cours. |
| **Appareil** | L'appareil et l'application, par exemple *TV du salon · Jellyfin Android TV*. |
| **Lecture** | **Direct**, **Direct stream** ou **Transcodage**. |
| **Vue ou clic** | Un badge **Vue** quand au moins 30 s ont été regardées, **Clic** sinon. |

Triez par **Date**, **Regardé** ou **Complétion** en cliquant sur l'en-tête de colonne. Choisissez 25, 50, 100 ou 200
lignes par page en bas.

## Filtres

La barre au-dessus du tableau combine :

- **Rechercher dans l'historique** : cherche dans le titre, la série ou l'album, et le nom d'utilisateur. Taper `bear`
  trouve tous les épisodes de *The Bear*.
- **Films**, **Séries**, **Musique** : ne garder qu'un type.
- **Vues seulement** : masquer les clics (lectures de moins de 30 s). Activez-le avant de compter « combien de fois cela
  a été regardé ».
- **Utilisateur**, **Client**, **Appareil**, **Méthode** : ajouter une puce de filtre, par exemple *Client : Infuse* ou
  *Méthode : Transcodage*. Retirez une puce avec sa ×.

::: tip Filtrer en un clic
Cliquez sur le nom de l'application ou de l'appareil dans la colonne **Appareil** d'une ligne : le filtre correspondant
est ajouté. Cliquer sur *Infuse* dans une ligne affiche toutes les lectures faites avec Infuse sur la période.
:::

Les filtres, le tri et la page sont dans l'adresse : copiez l'URL pour partager exactement la même vue.

## Vue calendrier

Passez de **Tableau** à **Calendrier** en haut à droite pour voir un mois à la fois.

![Calendrier de l'historique](shot:history-calendar "Chaque jour affiche son nombre de vues et les premiers titres regardés.")

Chaque jour affiche son nombre de vues et jusqu'à six titres vus ce jour-là (les plus récents d'abord, *+3 autres*
s'il y en a davantage). Utilisez **Mois précédent**, **Mois suivant** et **Ce mois-ci** pour vous déplacer. Le
calendrier respecte les filtres de type, d'utilisateur, de client, d'appareil et de méthode ; le mois remplace le
sélecteur de période.

## Export CSV

**Exporter** télécharge **tout** l'historique filtré, toutes les pages, généré par le serveur. Le fichier porte le nom
de la période, par exemple `history_2026-11-01_2026-11-30.csv`.

| Colonne | Contenu |
|---|---|
| `startedAt`, `endedAt` | Début et fin, en ISO 8601 dans le fuseau horaire du serveur (avec son décalage, par ex. `+01:00`). |
| `userId`, `userName` | L'utilisateur. |
| `itemId`, `kind`, `itemName` | Ce qui a été lu : `movie`, `episode` ou `track`. |
| `parentId`, `parentName`, `season`, `episode` | La série ou l'album, et les numéros d'épisode. |
| `mediaType` | `Movie`, `Episode` ou `Audio`. |
| `watchSeconds` | Secondes réellement regardées. |
| `completion` | De 0 à 1, quatre décimales, vide si inconnue. |
| `client`, `device`, `method` | Application, appareil et méthode de lecture. |
| `isView` | `true` pour une vue (≥ 30 s). |
| `pausedSeconds` | Temps passé en pause. |

Les cellules qui commencent par `=`, `+`, `-` ou `@` reçoivent une apostrophe en tête, pour qu'un tableur ne les
exécute jamais comme des formules.

## Lire une ligne

> **28 nov., 21:04 · Alice · Dune : Deuxième partie · 2 h 41 min · 98 % · TV du salon · Direct · Vue**

Alice a lancé *Dune : Deuxième partie* à 21 h 04 sur la TV, en a regardé 2 h 41 min (pauses non comprises), s'est
arrêtée à 98 % de la durée (le générique de fin), et le fichier a été lu sans transcodage. Cela compte pour une vue,
une vue terminée et 2 h 41 min de temps de lecture.

> **28 nov., 20:58 · Alice · Dune : Deuxième partie · 0 min · — · Téléphone · Transcodage · Clic**

Six minutes plus tôt, Alice l'avait ouvert sur son téléphone, puis était passée sur la TV. Cela compte pour un clic,
pas pour une vue.

## D'où vient une lecture ?

Une lecture est enregistrée par le [plugin Jellystics](/docs/plugin/tracking) (événements exacts de Jellyfin), par le
suivi intégré (relevé toutes les 5 secondes), ou par un import ou une restauration. La source n'apparaît pas dans le
tableau ; la carte **Qualité des données** de **Réglages → Configuration** montre la répartition sur une période. Voir
[les données collectées](/docs/plugin/collected-data).

## Et ensuite

::: cards
- [Bibliothèques](/docs/dashboard/libraries) Parcourez le catalogue et les statistiques de chaque bibliothèque.
- [Utilisateurs](/docs/dashboard/users) L'historique d'une personne, et bien plus.
- [Importer Playback Reporting](/docs/integrations/import-playback-reporting) Récupérez votre historique plus ancien.
:::
