---
title: Utilisateurs
description: La liste des utilisateurs Jellyfin avec leur activité, leur rétention et leur part dans le temps, puis la page de chaque personne.
---

Les pages des utilisateurs répondent à la question **« qui utilise le serveur, combien, et qu'aime-t-on y
regarder ? »** La liste compare tout le monde ; la page d'un utilisateur raconte son histoire : habitudes, appareils,
langues, séries de jours et séries en cours.

::: note Seuls les administrateurs se connectent
Jellystics affiche les statistiques de tous les utilisateurs Jellyfin, mais seuls les administrateurs Jellyfin peuvent
ouvrir le tableau de bord. Les autres utilisateurs retrouvent leurs propres chiffres dans Jellyfin grâce à la page
[Mes statistiques](/docs/plugin/my-statistics) du plugin.
:::

## La liste des utilisateurs

![Liste des utilisateurs](shot:users "Chaque utilisateur avec son temps de lecture, ses vues, sa répartition par type et sa dernière activité.")

Le sous-titre indique *9 comptes suivis · 6 actif(s) sur la période*.

| Colonne | Signification |
|---|---|
| **Utilisateur** | Nom et avatar. Cliquez sur la ligne pour ouvrir l'utilisateur. |
| **Temps** | Temps de lecture sur la période. |
| **Vues** | Vues sur la période. |
| **Répartition** | Temps de lecture réparti entre séries, films et musique. |
| **Dernière activité** | Dernière lecture tout court, quelle que soit la période (*jamais* s'il n'y en a pas). |
| **14 derniers jours** | Temps de lecture par jour sur les 14 derniers jours de la période. |

Cliquez sur un en-tête de colonne pour trier. Par défaut, le plus de temps de lecture en premier.

### Rétention des utilisateurs

*Les gens reviennent-ils ?* Une ligne par semaine (les 8 dernières semaines de la période). **Actifs** est le nombre de
personnes ayant lu quelque chose cette semaine-là (**S0**) ; **S+1**, **S+2**… indiquent combien d'entre elles ont de
nouveau lu quelque chose 1, 2… semaines plus tard. Une ligne comme *8 · 7 · 7 · 6* traduit un public fidèle ;
*8 · 3 · 1*, des gens qui ont essayé puis sont partis.

### Part de chacun dans le temps

La part de chaque personne dans le temps de lecture total, semaine par semaine (mois par mois au-delà de 120 jours), en
aires empilées. **Part sur la période** donne le total. Pratique pour voir un nouvel utilisateur prendre le dessus, ou
les habitudes du foyer changer pendant les vacances.

## La page d'un utilisateur

![Page d'un utilisateur](shot:user "L'onglet Aperçu de la page d'un utilisateur.")

L'en-tête affiche la date de la première lecture, l'appareil favori, un badge rouge **Regarde…** quand la personne lit
quelque chose en ce moment, et un bouton **Récap 2026** (voir les [récaps](/docs/dashboard/recaps)).

### Onglet Aperçu

**Tuiles**

| Tuile | Signification |
|---|---|
| **Temps de lecture**, **Vues** | Sur la période, avec un écart quand la comparaison est activée. |
| **Jours actifs** | Les jours avec au moins une lecture, sur le nombre de jours de la période, par ex. *18 / 30*. |
| **Série en cours** | Les jours consécutifs avec au moins une lecture, jusqu'à aujourd'hui ou hier, avec le record. |
| **Complétion moyenne** | Jusqu'où cette personne va dans ce qu'elle commence. |

**Activité sur 12 mois** : un calendrier des 12 derniers mois, un carré par jour, d'autant plus foncé qu'il y a eu de
temps de lecture.

**En cours** : les séries que cette personne a commencées sans les terminer, les plus récentes d'abord, avec l'épisode
suivant (*S2 · É5 à suivre*) et une barre de progression (épisodes vus ÷ épisodes de la série). Cliquez pour ouvrir cet
épisode.

**Horloge** : les vues par heure de la journée, avec l'heure de pointe.

**Profil** : quatre scores sur la période, de 0 à 100 % :

| Score | Signification |
|---|---|
| **Régularité** | Jours actifs ÷ jours de la période. 100 % = tous les jours. |
| **Découverte** | Part des vues sur des titres que cette personne n'avait jamais regardés avant la période. Élevé = toujours du nouveau ; faible = des revisionnages. |
| **Concentration** | Part des vues sur ses 3 titres préférés. Élevé = quelques favoris. |
| **Vues terminées** | Part des vues regardées à 90 % ou plus. |

**Série en cours & records** : la série de jours en cours, la meilleure série, le jour le plus chargé et les jours
actifs sur les 14 derniers.

**Appareils & versions** : chaque appareil, application et version d'application avec ses vues. Une version plus
ancienne que la plus récente vue pour la même application est signalée **obsolète** : une bonne raison de mettre à
jour cette application TV.

**VO ou VF** : les vues en version originale (avec ou sans sous-titres) ou doublées, les langues audio et les
sous-titres utilisés. « VO » signifie que la première piste audio du fichier a été lue, car les fichiers listent en
général la langue originale en premier. Les vues de fichiers n'ayant qu'une seule langue audio ne sont pas comptées.

**Connexions** : avec le [plugin](/docs/plugin/overview), les connexions à Jellyfin par appareil, la dernière, et les
tentatives échouées.

**Comparaison** : choisissez un autre utilisateur dans **Comparer avec…** pour mettre les deux côte à côte : temps,
vues, régularité et part de séries. Le choix est conservé dans l'adresse (`?vs=…`).

![Utilisateur comparé à un autre](shot:user-compare "La carte de comparaison avec un autre utilisateur.")

### Onglet Historique

L'[historique](/docs/dashboard/history) de cet utilisateur seul, avec les mêmes filtres.

### Onglet Goûts

Les genres préférés de la période, par temps de lecture, sur trois colonnes : **Séries**, **Films** et **Musique**. Un
titre compte pour chacun de ses genres.

![Onglet Goûts](shot:user-taste "Les genres préférés d'un utilisateur, par type.")

## Astuces

- Un utilisateur avec un score **Découverte** élevé et un score **Vues terminées** faible picore beaucoup et termine
  peu : la liste **Abandonnés** de la [page Découverte](/docs/dashboard/discover) sera pleine de ses titres.
- Triez la liste des utilisateurs par **Dernière activité** pour trouver les comptes que plus personne n'utilise.
- Pour ne plus enregistrer un utilisateur (un compte de démonstration partagé, un compte de test), désactivez-le dans
  **Réglages → Configuration → Suivi**. Voir les [réglages](/docs/administration/settings).

## Et ensuite

::: cards
- [Récaps](/docs/dashboard/recaps) Une année ou un mois d'une personne, façon « Wrapped ».
- [Mes statistiques](/docs/plugin/my-statistics) Laissez chaque utilisateur Jellyfin voir ses propres chiffres.
:::
