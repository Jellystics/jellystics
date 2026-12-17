---
title: Pages des films, séries et musique
description: Ce que montre la page d'un film, d'une série, d'un épisode, d'un artiste, d'un album et d'une piste, et comment lire chaque graphique.
---

Chaque titre a sa propre page. Elle répond à la question **« ce titre est-il regardé, par qui, jusqu'au bout, et
comment ? »** Ouvrez-en une depuis une bibliothèque, un graphique, l'historique ou avec <kbd>Ctrl</kbd> <kbd>K</kbd>.

Toutes les pages des médias suivent le sélecteur de période. Les filtres de type et de bibliothèque ne s'y appliquent
pas : la page porte déjà sur un seul titre.

## Film

![Page d'un film](shot:movie "La page d'un film : tuiles, entonnoir de complétion, positions d'arrêt, séances et spectateurs.")

### Tuiles

| Tuile | Signification |
|---|---|
| **Vues** | Vues de la période, avec le nombre de clics en dessous. |
| **Spectateurs** | Personnes distinctes, avec leur temps de lecture total. |
| **Vues terminées** | Part des vues regardées jusqu'au bout (voir ci-dessous), avec *« 12 vues sur 15 »*. |
| **Transcodé** | Part des lectures que le serveur a dû réencoder. |

**Vues terminées** utilise le « lu jusqu'au bout » de Jellyfin lui-même quand le [plugin](/docs/plugin/overview) a
enregistré la lecture (films et épisodes de 5 minutes ou plus). Sinon, une vue est terminée quand elle s'est arrêtée à
90 % de la durée ou plus loin. La note sous la tuile indique combien de vues ont été mesurées et combien estimées.

### Entonnoir de complétion

Quatre étapes, de gauche à droite :

1. **Clics** : toutes les lectures lancées ;
2. **Vues (≥ 30 s)** : les lectures d'au moins 30 secondes regardées ;
3. **Moitié atteinte** : les personnes qui ont dépassé 50 % ;
4. **Terminé (≥ 90 %)** : les personnes arrivées à la fin.

Les deux dernières étapes comptent *une personne × un jour* : regarder en deux fois le même jour compte une fois. Une
forte chute entre **Clics** et **Vues** signale des faux départs (un fichier qui ne se lit pas, une mauvaise piste
audio) ; une chute entre **Moitié atteinte** et **Terminé** signifie que les gens abandonnent.

### Où les gens s'arrêtent

La durée est découpée en tranches égales, et chaque barre compte les vues arrêtées dans cette tranche. Un pic tout à la
fin est normal (générique). Un pic à 20 % sur un film d'horreur en dit long.

### Séances pour finir le film

*Un film se regarde-t-il d'une traite ?* Pour chaque visionnage terminé sur la période : **1 fois**, **2 fois**,
**3 fois** ou **4 +** séances depuis la dernière fois où cette personne l'a terminé. Les séances antérieures peuvent
précéder la période.

### Marqué vu

Avec le plugin uniquement : qui a marqué le film comme vu **À la main**, en **Fin de lecture** ou **Autre** (un import,
une application tierce), et qui l'a remis en « non vu ». Pratique pour repérer les titres marqués comme vus sans aucune
vue enregistrée.

### Onglets Spectateurs et Historique

**Spectateurs** liste chaque personne avec ses vues, sa meilleure complétion et la date de son dernier visionnage.
**Historique** liste les lectures de ce film.

## Série

![Page d'une série](shot:series "La page d'une série : rétention par épisode, binges et l'onglet Épisodes.")

### Tuiles

| Tuile | Signification |
|---|---|
| **Temps de lecture** | Tous les épisodes confondus. |
| **Vues** | Vues d'épisodes, avec le nombre de spectateurs. |
| **Clics** | Lectures d'épisodes lancées, avec la part de clics sans vue. |
| **Rétention** | Spectateurs du dernier épisode ÷ spectateurs du S1É1 (spéciaux exclus). 40 % signifie que 4 personnes sur 10 ayant commencé la série ont atteint le dernier épisode. |
| **Binges** | Les jours où une personne a regardé **3 épisodes différents ou plus** de cette série. |

### Rétention par épisode

Une barre par épisode, dans l'ordre : combien de personnes différentes l'ont regardé. Un déclin lent est normal ; une
falaise après un épisode marque l'endroit où la série a perdu son public. **Cliquez sur une barre** pour ouvrir
l'épisode.

### Sauts en avant

Avec le plugin uniquement : **Saut court en début de lecture (générique probable)**, **Lectures avec un saut** et
**Temps sauté moyen**. Un « saut court en début de lecture » est un saut en avant de 10 s à 15 % de la durée (3 min au
plus) dans une lecture commencée au début. Le plugin mesure le temps sauté, pas l'endroit du saut : c'est une
estimation.

### Onglet Épisodes

Choisissez une saison (ou **Spéciaux**). Par épisode : **Vues**, **Spectateurs**, complétion moyenne, **Abandons**
(visionnages arrêtés avant la fin) et génériques passés avec le plugin.

### Cadence entre épisodes

*Combien de temps attend-on avant l'épisode suivant ?* Chaque passage d'un épisode au suivant par une même personne est
rangé dans une tranche : **< 1 min** (lecture automatique), **1–15 min**, **15–60 min**, **même jour**, **lendemain**,
**2–7 j**, **> 7 j**. Une majorité de « < 1 min » signifie du binge-watching.

### Délai sortie → visionnage

*Regardé dès la sortie ou rattrapé plus tard ?* Le délai entre la date de diffusion de l'épisode et sa première vue :
de **< 24 h** jusqu'à **> 1 an**. Les épisodes sans date de diffusion sont exclus.

## Épisode

![Page d'un épisode](shot:episode "La page d'un épisode, avec les boutons précédent et suivant.")

La page d'un épisode a des boutons **Précédent** et **Suivant** (d'une saison à l'autre ; les spéciaux ne renvoient
qu'à d'autres spéciaux) et :

- **Vues**, **Spectateurs**, **Complétion moyenne**, **Vues terminées** et **Pauses** (temps moyen de pause par vue) ;
- l'**Entonnoir** ;
- **Positions d'arrêt** : le pic final correspond au générique ; un pic quelques minutes avant la fin marque souvent le
  début du générique ;
- **Sauts en avant** et **Marqué vu** avec le plugin ;
- **Qui a regardé**.

## Artiste

![Page d'un artiste](shot:artist "La page d'un artiste : top pistes, albums et skips selon l'heure.")

Pour la musique, une **écoute** est une lecture d'au moins 30 secondes, et un **skip** une lecture arrêtée avant.

| Tuile | Signification |
|---|---|
| **Écoutes** | Écoutes de la période. |
| **Temps d'écoute** | Temps écouté. |
| **Auditeurs** | Personnes distinctes. |
| **Taux de skip** | Clics qui ne sont jamais devenus une écoute ÷ clics. Dans les tableaux de pistes, un taux de skip supérieur à 30 % est mis en évidence. |

**Top pistes** liste les pistes les plus lues avec leurs skips (*skip = clics − écoutes*) ; cliquez sur une ligne pour
ouvrir le panneau de la piste. **Albums** montre chaque album avec ses pistes et ses écoutes. **Skip selon l'heure**
répond à la question *zappe-t-on plus à certains moments ?*

## Album et pistes

![Page d'un album](shot:album "La page d'un album avec ses pistes.")

| Tuile | Signification |
|---|---|
| **Écoutes** | Écoutes des pistes de l'album. |
| **Écoutes complètes** | Part des écoutes ayant atteint 90 % de la piste, avec *« album entier : 3 fois »* : les jours où une personne a écouté toutes les pistes de l'album. |
| **Auditeurs** | Personnes distinctes. |
| **Taux de skip** | Comme sur la page de l'artiste. |

**Pistes** liste les pistes dans l'ordre avec leur durée, leurs écoutes et leurs skips. **Cliquez sur une ligne** pour
ouvrir le panneau latéral de la piste : écoutes et clics, taux de skip, auditeurs et **Dernières écoutes**. Le panneau
est dans l'adresse (`?track=…`) : vous pouvez donc le partager.

![Album avec le panneau de la piste](shot:album-tracks "Le panneau latéral de la piste : écoutes, skips, auditeurs et dernières écoutes.")

## Astuces

- Sur une série, comparez **Rétention par épisode** et **Cadence entre épisodes** : une série regardée surtout à
  « < 1 min » d'intervalle et avec une forte rétention est une favorite du binge.
- Sur un film, une forte part **Transcodé** vient souvent d'un seul client : ouvrez l'historique filtré sur ce film et
  sur **Méthode : Transcodage** pour savoir lequel.

## Et ensuite

::: cards
- [Utilisateurs](/docs/dashboard/users) Le même niveau de détail, par personne.
- [Glossaire](/docs/help/glossary) Entonnoir, rétention, binge, taux de skip et les autres termes.
:::
