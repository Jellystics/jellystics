---
title: Bibliothèques
description: Une carte par bibliothèque Jellyfin, puis les contenus, l'activité et les statistiques de chaque bibliothèque.
---

Les pages des bibliothèques répondent à la question **« qu'y a-t-il dans mon catalogue, et qu'est-ce qui est vraiment
regardé ? »** Partez de la liste des bibliothèques, ouvrez-en une, puis n'importe quel titre qu'elle contient.

## La liste des bibliothèques

![Page Bibliothèques](shot:libraries "Une carte par bibliothèque : taille du catalogue, taille sur disque et activité de la période.")

Jellystics affiche une carte par bibliothèque Jellyfin de type **films**, **séries** ou **musique**. Les autres types
de bibliothèque (vidéos personnelles, photos, livres, dossiers mixtes) sont ignorés par la synchronisation et
n'apparaissent jamais.

Chaque carte affiche :

- le nom et le badge de type ;
- le catalogue : nombre de films, de séries ou d'albums, et la taille sur disque ;
- pour la période sélectionnée : **Temps de lecture**, **Vues** et **Spectateurs** (personnes distinctes).

Cliquez sur une carte pour ouvrir la bibliothèque.

::: note Une nouvelle bibliothèque manque ?
Les bibliothèques et leur contenu viennent de la synchronisation avec Jellyfin. Une bibliothèque ajoutée dans Jellyfin
apparaît après la prochaine **Full Jellyfin Sync** (chaque nuit par défaut), ou après l'avoir lancée depuis
**Réglages → Tâches** ou avec <kbd>Ctrl</kbd> <kbd>K</kbd> → **Synchroniser**.
:::

## Une bibliothèque

![Une bibliothèque de films](shot:library "L'onglet Contenus d'une bibliothèque de films, en disposition tableau.")

### Les tuiles

| Tuile | Signification |
|---|---|
| **Temps de lecture** | Temps regardé dans cette bibliothèque sur la période. |
| **Vues** | Vues de la période, avec le nombre de spectateurs en dessous. |
| **Jamais vus** | Les titres que personne n'a jamais regardés (depuis toujours, tous utilisateurs confondus), et leur part du catalogue. |
| **Complétion moyenne** | Complétion moyenne des vues de la période. |

### Onglet Contenus

Le catalogue de la bibliothèque, avec pour chaque titre ses **Vues**, ses **Spectateurs**, son **Temps de lecture** sur
la période et une mini-courbe **14 derniers jours**.

- **Rechercher dans la bibliothèque** filtre par nom.
- **Disposition** bascule entre **Tableau** et **Grille** (affiches).
- Cliquez sur un en-tête de colonne pour trier par nom, vues, spectateurs ou temps de lecture. Par défaut, les plus
  vus en premier.
- Dans une bibliothèque de séries, **Rétention S1É1 → fin** indique, pour chaque série, combien des personnes ayant vu
  le premier épisode ont aussi vu le dernier.

Cliquez sur un titre pour ouvrir sa page : voir les [pages des médias](/docs/dashboard/media-pages).

### Onglet Activité

L'historique de cette bibliothèque seule, avec les mêmes colonnes que la [page Historique](/docs/dashboard/history).

### Onglet Statistiques

![Statistiques d'une bibliothèque](shot:library-stats "L'onglet Statistiques : genres, méthode de lecture, temps jusqu'au visionnage, décennies et croissance.")

| Carte | Question à laquelle elle répond | Calcul |
|---|---|---|
| **Genres** | Quels genres sont regardés ? | Temps de lecture de la période par genre. |
| **Méthode de lecture** | Cette bibliothèque est-elle bien diffusée ? | Part des vues en **Direct**, **Direct stream** et **Transcodage**. |
| **Temps jusqu'au visionnage** | Combien de temps un nouveau titre attend-il avant que quelqu'un le regarde ? | Jours entre la date d'ajout du titre et sa première vue, pour les titres vus pour la première fois sur la période. **Médiane** (la moitié des titres a attendu moins), **Moyenne** et **Contenus vus**. |
| **Délai ajout → premier visionnage** | La même question, avec les vraies dates. | Nécessite le [plugin](/docs/plugin/overview) : les titres réellement ajoutés sur la période, regroupés par délai (< 1 h, 1–24 h, 1–7 j, 1–4 sem., > 4 sem.), plus le nombre de titres pas encore vus. |
| **Décennies regardées vs catalogue** | Regarde-t-on des titres récents ou anciens ? | Par décennie de sortie, la part des vues de la période à côté de la part du catalogue. Une décennie avec bien plus de vues que de titres est populaire. Les titres sans année de sortie sont exclus. |
| **Croissance vs consommation** | La bibliothèque grandit-elle plus vite qu'elle n'est regardée ? | Par jour, semaine, mois ou année (selon la période) : titres **Ajoutés** face aux titres **Vus pour la 1ʳᵉ fois**. Avec le plugin, les titres **Retirés** aussi. |
| **Jamais vus** | Qu'est-ce qui prend la poussière ? | Les titres jamais regardés par personne, avec leur date d'ajout. |

::: tip Ajouts réels ou approximatifs ?
Sans le plugin, Jellystics ne connaît que la « date de création » des titres encore présents au catalogue : un titre
ajouté puis supprimé est invisible, et un fichier remplacé semble neuf. Avec le plugin, les ajouts et les retraits sont
enregistrés au moment où ils ont lieu. La carte **Croissance vs consommation** indique quelle source elle utilise, et à
partir de quelle date les données réelles commencent.
:::

## Astuces

- Triez l'onglet **Contenus** par vues avec la période **90 derniers jours** pour trouver ce qui a du succès en ce
  moment ; triez par nom en disposition **Grille** pour parcourir comme dans Jellyfin.
- Une bibliothèque où **Jamais vus** dépasse 50 % est une bonne candidate au ménage. La
  [page Découverte](/docs/dashboard/discover) liste les plus gros fichiers jamais regardés, toutes bibliothèques
  confondues.

## Et ensuite

::: cards
- [Pages des médias](/docs/dashboard/media-pages) Pages des films, séries, épisodes, artistes et albums.
- [Découverte](/docs/dashboard/discover) Les titres oubliés et abandonnés, et l'espace disque qu'ils occupent.
:::
