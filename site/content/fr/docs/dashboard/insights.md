---
title: Analyses
description: Comment on regarde : complétion, binges, pauses, rythme hebdomadaire, durée des séances, reprises, revisionnages, genres et génériques passés.
---

Les analyses répondent à la question **« comment regarde-t-on ? »**, et non « combien ». Termine-t-on ce que l'on
commence ? Enchaîne-t-on les épisodes ? Quand regarde-t-on des films, et quand écoute-t-on de la musique ? Chaque carte
suit le sélecteur de période et a un bouton **CSV**.

![Page Analyses](shot:insights "Les analyses sur les 90 derniers jours : distribution de complétion, binges, rythme hebdomadaire.")

## Distribution de complétion

*Vues par % atteint · le pic à 100 % = terminés.* Chaque visionnage est rangé dans une tranche de 10 % selon jusqu'où il
est allé (une personne × un titre × un jour, comme partout dans Jellystics). Deux pics sont typiques :

- une haute barre à **90–100 %** : les personnes qui ont terminé ;
- une barre à **0–10 %** : les personnes qui ont ouvert quelque chose puis sont reparties.

Un milieu plat est une bonne nouvelle : peu de gens abandonnent à mi-chemin.

## Vues terminées par type

La part des visionnages ayant atteint 90 % ou plus, pour les films, les séries et la musique. Les séries obtiennent en
général un meilleur score que les films (les épisodes sont courts) ; la musique est souvent plus basse (on zappe).

## Binges

Les 10 séries avec le plus de **jours de binge** : les jours où une personne a regardé **3 épisodes différents ou plus**
de la même série. Le nombre de personnes concernées est aussi affiché. Cliquez sur une série pour l'ouvrir.

## Pauses

*Temps en pause / temps regardé.* Les 10 titres avec le plus fort ratio entre temps passé en pause et temps regardé,
avec le nombre de pauses. Un film de 2 heures mis en pause 40 minutes au total a un ratio de 33 %. Les longues pauses
sont typiques des contenus pour enfants et des films regardés pendant le dîner.

## Rythme hebdomadaire

Les vues par jour de la semaine et heure de la journée, dans le fuseau horaire du serveur. Plus la case est foncée,
plus de vues ont commencé à ce moment-là. Servez-vous-en pour planifier la maintenance : redémarrez Jellyfin quand la
grille est vide.

## Durée des séances

La durée des vues, faux départs exclus, en tranches de **< 1 min** à **> 2 h**, avec la **médiane** (la moitié des vues
sont plus courtes). Une médiane d'environ 45 min sur un serveur surtout tourné vers les séries est normale ; une
médiane de 5 min sur les films mérite qu'on s'y penche.

## Reprises vs depuis le début

*Vues démarrées après 30 s du début.* **Depuis le début** face à **Reprise**, avec la **Part reprise**. Une part élevée
signifie que l'on regarde souvent en plusieurs fois.

## Revisionnages

*Contenus regardés plusieurs fois par la même personne.* Pour les films et les épisodes, un revisionnage est une vue sur
deux jours différents ou plus ; pour les pistes, deux vues ou plus. Le top 10, avec qui a le plus revu (**Par**) et le
nombre de vues.

## Genres dans le temps

*Heures de lecture par mois · top 3 + autres.* Les trois genres les plus regardés, et **Autres** pour le reste. Chaque
lecture ne compte que pour le premier genre de son titre, pour que rien ne soit compté deux fois ; les lectures de
titres sans genre sont exclues.

## Moments de la journée par type

*Vues par heure locale*, une ligne par type : films, séries et musique culminent rarement aux mêmes heures. Pratique
pour voir, par exemple, si la musique s'écoute en journée et les films tard le soir.

## Génériques les plus passés

Avec le [plugin](/docs/plugin/overview) uniquement. Les séries dont les épisodes sont le plus souvent avancés juste
après le début, ce qui correspond probablement au générique : un saut en avant de 10 s à 15 % de la durée (3 min au
plus) dans une lecture commencée au début. Le sous-titre indique combien de lectures d'épisodes le plugin a mesurées.

::: note Affichée seulement avec des données du plugin
La carte apparaît dès que le plugin a enregistré des lectures d'épisodes. Quand les données du plugin commencent au
milieu de la période sélectionnée, une note donne la première date : les lectures antérieures ne sont pas comptées.
:::

## Astuces

- Réduisez la période à **7 derniers jours** autour de vacances pour voir le rythme changer.
- Comparez la **Distribution de complétion** avant et après un changement d'application cliente : une barre 0–10 % qui
  grandit signale souvent des erreurs de lecture.

## Et ensuite

::: cards
- [Découverte](/docs/dashboard/discover) Ce qui n'est jamais regardé, ou abandonné en cours de route.
- [Glossaire](/docs/help/glossary) Binge, revisionnage, reprise et complétion, définis.
:::
