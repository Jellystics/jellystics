---
title: Vue d'ensemble
description: La page d'accueil de Jellystics, tuile par tuile et graphique par graphique, avec le calcul de chaque chiffre.
---

La vue d'ensemble répond à la question **« à quel point mon serveur est-il utilisé, par qui et pour quoi ? »** sur la
période sélectionnée. C'est la première page après la connexion, celle à consulter une fois par semaine.

![Vue d'ensemble, 30 derniers jours](shot:overview "La vue d'ensemble sur les 30 derniers jours : les tuiles, le temps de lecture par jour, toutes les lectures et les lectures par bibliothèque.")

Le sous-titre sous le titre résume la période, par exemple *1 284 vues · 9 utilisateurs actifs sur la période*.

## Les cinq tuiles

| Tuile | Ce qu'elle compte | Comment la lire |
|---|---|---|
| **Temps de lecture** | Le temps réellement passé à regarder ou écouter, pauses exclues, additionné sur toutes les lectures (même celles de moins de 30 s). | La meilleure mesure de l'utilisation du serveur. |
| **Vues** | Les lectures d'au moins **30 secondes** réellement regardées. | « Combien de fois quelque chose a vraiment été regardé. » |
| **Clics** | Toutes les lectures lancées, quelle que soit leur durée. | Clics moins vues = faux départs : quelqu'un a lancé la lecture, puis a changé d'avis. |
| **Utilisateurs actifs** | Les personnes ayant au moins une lecture sur la période. | |
| **Complétion moyenne** | Jusqu'où les gens vont, en moyenne, dans ce qu'ils commencent (voir ci-dessous). | 70 % signifie qu'on regarde en moyenne 70 % de ce qu'on ouvre. |

Les trois premières tuiles ont une petite courbe (leur tendance quotidienne). **Cliquez sur une tuile** pour choisir ce
qu'affiche le grand graphique en dessous : temps de lecture, vues ou clics. Le choix est conservé dans l'adresse
(`?metric=views`).

### Calcul de la complétion

Pour une lecture, complétion = le point le plus loin atteint ÷ la durée du titre, plafonnée à 100 %. Le « point le
plus loin » est le plus grand de la position d'arrêt et du temps regardé : passer le générique de fin compte donc
toujours comme terminé.

Une personne qui regarde le même épisode en deux fois le même jour compte **une fois**, avec sa meilleure valeur : la
moyenne porte sur *une personne × un titre × un jour*. Les titres sans durée connue sont exclus.

::: note
Les lectures encore en cours (lectures ouvertes enregistrées par le plugin) ne comptent dans la complétion qu'une fois
terminées.
:::

## Temps de lecture, vues ou clics par jour

Le grand graphique montre la métrique choisie (**Temps de lecture par jour**, **Vues par jour** ou **Clics par jour**)
pour chaque jour de la période. Au-delà d'environ 13 mois, il est tracé par semaine pour rester lisible.

Avec [Comparer à la période précédente](/docs/dashboard/navigation) activé, la période précédente est tracée par-dessus
en ligne grise, alignée jour par jour : le premier jour de cette période face au premier jour de la précédente.

## Toutes les lectures

Un point par lecture : à l'horizontale **quand elle a commencé**, à la verticale **combien de minutes ont été
regardées**, en couleur selon le type (film, série, musique). On y voit d'un coup d'œil :

- les grappes du soir et du week-end ;
- les longues soirées cinéma (points en haut) face aux courtes écoutes de musique (points près du bas) ;
- les faux départs (une ligne de points à zéro).

Survolez un point pour voir le titre, l'utilisateur et la durée. **Cliquez sur un point** pour ouvrir le titre. Le
graphique montre au plus les 5 000 lectures les plus récentes de la période ; une note le signale quand la limite est
atteinte.

## Lectures par bibliothèque

Les vues par jour (par semaine sur les longues périodes) et par bibliothèque, en aires empilées. Elle montre quelle
bibliothèque porte l'activité : une nouvelle saison dans *Séries*, une période musique, la bibliothèque des enfants le
mercredi après-midi.

## Top contenus

Les 8 titres avec le plus de vues, puis le plus de temps de lecture. Le sélecteur en haut filtre **Tout**, **Films**,
**Séries** ou **Musique**. Une série cumule les vues de tous ses épisodes ; la musique est regroupée par album. Cliquez
sur une barre pour ouvrir le titre.

## En direct

Les deux premières lectures en cours, mises à jour en temps réel, avec un lien **Tout voir →** vers la
[page En direct](/docs/dashboard/live).

## Utilisateurs

Les 8 personnes avec le plus de temps de lecture sur la période. Cliquez sur un nom pour ouvrir sa page.

## Par type

Deux barres :

1. la part du **temps de lecture** par type (séries, films, musique) ;
2. la part des **vues** par méthode de lecture : **Direct** (le fichier est envoyé tel quel), **Direct stream**
   (réempaqueté, mêmes codecs), **Transcodage** (réencodé par le serveur).

Une forte part de transcodage est le premier indice d'un problème de client ou de bande passante. La
[page Lecture](/docs/dashboard/playback) explique pourquoi.

## Quand

Une grille des 7 jours de la semaine par les 24 heures de la journée. Plus une case est foncée, plus de vues ont
commencé à cette heure-là. Les heures sont celles du fuseau horaire du serveur.

## Pic de flux simultanés

Pour chaque jour, le plus grand nombre de lectures en même temps. Une lecture à cheval sur minuit compte pour les deux
jours. Servez-vous-en pour dimensionner votre serveur : si le pic est souvent de 4 et que deux d'entre elles sont
transcodées, votre CPU ou votre GPU doit tenir deux transcodages à la fois.

## Ce jour-là

Ce qui a été regardé à la date du jour les années précédentes, avec qui l'a regardé et l'année. Une petite carte
nostalgie : elle ignore le sélecteur de période.

## Astuces

- Basculez le graphique principal sur **Clics** et comparez avec **Vues** : un écart qui se creuse signifie plus de faux
  départs, souvent un client qui n'arrive pas à lire un fichier.
- **7 derniers jours** avec **Comparer à la période précédente** est le contrôle hebdomadaire le plus rapide.
- Chaque graphique a un bouton **CSV** pour récupérer ses chiffres.

## Et ensuite

::: cards
- [En direct](/docs/dashboard/live) Ce qui est lu en ce moment, et comment c'est diffusé.
- [Historique](/docs/dashboard/history) Toutes les lectures, une ligne chacune, avec des filtres.
- [Glossaire](/docs/help/glossary) Toutes les définitions dans un seul tableau.
:::
