---
title: Découverte
description: Ce qui dort dans vos bibliothèques : titres jamais regardés, titres abandonnés en cours de route, nouveaux ajouts et l'espace disque qu'ils occupent.
---

La page Découverte répond à la question **« qu'est-ce qui, dans mes bibliothèques, n'est jamais regardé ou a été
abandonné en cours de route ? »** Servez-vous-en pour recommander quelque chose à votre foyer, ou pour libérer de
l'espace disque.

![Page Découverte](shot:discover "Titres jamais vus, abandonnés et ajoutés, et stockage face au visionnage.")

La page couvre les films et les séries (les albums dans une bibliothèque de musique). Les titres archivés (supprimés de
Jellyfin) sont exclus.

## Jamais vus

*Du plus ancien ajout au plus récent.* Les titres que personne n'a jamais regardés, depuis toujours, avec leur date
d'ajout. La tuile sous le titre donne leur nombre, leur part du catalogue et leur taille sur disque, par exemple
*38 % du catalogue · 1,9 To*.

La liste ignore le sélecteur de période : « jamais » veut dire jamais.

## Abandonnés

*Dernière lecture il y a plus de 60 jours.* Les titres que quelqu'un a commencés puis laissés, avec qui et jusqu'où :

- un **film** est abandonné quand la meilleure complétion de cette personne est comprise entre **10 % et 80 %** et que
  sa dernière lecture date de plus de 60 jours (*arrêté à 42 %*) ;
- une **série** est abandonnée quand cette personne a regardé entre **10 % et 80 %** de ses épisodes et que son dernier
  épisode date de plus de 60 jours (*7 ép. sur 18*).

Les 20 plus récents sont listés. Sous 10 %, c'était un simple coup d'œil ; au-delà de 80 %, la personne a presque
terminé. Comme **Jamais vus**, la liste porte sur toute la durée.

::: tip Une liste de choses à voir
**Abandonnés** est souvent une liste de choses que l'on comptait terminer. Envoyer *« tu t'es arrêté à l'épisode 7 de
Shōgun »* marche mieux que n'importe quel algorithme de recommandation.
:::

## Ajoutés sur la période

Les titres ajoutés au catalogue pendant la période sélectionnée, avec combien ont été regardés depuis (*12 déjà vus*).
Un chiffre faible après un gros import signifie que les ajouts ne correspondent pas aux envies du foyer.

## Stockage vs visionnage

*Gros fichiers jamais regardés.* Un point par titre parmi les 300 plus gros sur disque : à l'horizontale sa taille, à
la verticale ses vues sur la période. Les titres sans vue sur la période sont en rouge, les autres dans la couleur
d'accent ; le coin inférieur droit (*gros et jamais vus ↘*) est l'endroit où votre espace disque part pour rien.
Survolez un point pour voir son titre.

Le bouton **CSV** exporte les titres avec leur taille en Go et leurs vues.

## D'où viennent les tailles

Les tailles viennent des informations de fichier que Jellyfin transmet pendant la synchronisation : un film est son
fichier, une série la somme de ses épisodes, un album la somme de ses pistes. Les titres sans taille connue sont exclus
du graphique de stockage.

## Et ensuite

::: cards
- [Bibliothèques](/docs/dashboard/libraries) La liste des jamais vus de chaque bibliothèque, et sa croissance.
- [Lecture](/docs/dashboard/playback) Comment les titres regardés sont diffusés.
:::
