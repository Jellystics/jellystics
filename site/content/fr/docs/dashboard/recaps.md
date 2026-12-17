---
title: Récaps
description: Un résumé annuel ou mensuel d'une personne, dans l'esprit de « Wrapped » : heures, favoris, records et classement.
---

Un récap répond à la question **« à quoi a ressemblé mon année (ou mon mois) sur le serveur ? »** Il résume une
personne sur une année civile ou un mois civil : total d'heures, séries, films et artistes préférés, records, et
évolution de son classement. Montrez-le à votre famille fin décembre.

![Récap annuel](shot:recap "Le récap 2026 d'un utilisateur.")

## Ouvrir un récap

- Depuis la page d'un utilisateur, cliquez sur **Récap 2026** (l'année en cours) en haut à droite.
- Depuis l'adresse : `/users/<id>/recap/2026` pour une année, `/users/<id>/recap/2026-11` pour un mois.

Le sélecteur sous le titre passe de l'année à ses trois derniers mois (jamais dans le futur). Un récap a ses propres
dates : le sélecteur de période est masqué. Les mois et les années commencent à minuit dans le fuseau horaire du
serveur.

## Ce qu'il montre

**L'accroche** : les heures de lecture, puis *« de lecture, soit 9 jours entiers · 412 vues · 187 jours actifs »*. Les
« jours entiers » correspondent au temps de lecture divisé par 24 heures.

**Top séries**, **Top films**, **Top artistes** : les 5 favoris de la période. Séries et artistes sont classés au
temps, les films aux vues. Cliquez sur l'un d'eux pour ouvrir sa page.

**Par mois** (récap annuel) ou **Par jour** (récap mensuel) : les heures de lecture par mois ou par jour. La barre la
plus chargée est mise en évidence.

**Records**

| Record | Signification |
|---|---|
| **Mois record** / **Jour record** | Le mois ou le jour avec le plus d'heures. |
| **Binge record** | Le plus d'épisodes d'une même série regardés en une journée, avec la série et la date. |
| **Plus longue série** | La plus longue suite de jours consécutifs avec au moins une vue. |

**Découverte d'artistes** : par mois ou par jour, les artistes que cette personne a écoutés **pour la toute première
fois**.

**Classement avec évolution** : les 10 titres les plus vus de la période avec leur rang sur la période précédente
(l'année ou le mois d'avant) : **monte**, **descend**, **stable**, ou **nouveau** quand le titre n'avait pas été lu
avant.

## Erreurs

- **Période invalide** avec *Utilisez une année (2026) ou un mois (2026-11)* : l'adresse ne contient pas de période
  valide.
- **Utilisateur introuvable** : l'identifiant de l'utilisateur est inconnu. Ouvrez plutôt le récap depuis la page de
  l'utilisateur.
- **Rien sur la période** : aucune lecture enregistrée cette année-là ou ce mois-là.

::: tip Pour chaque utilisateur Jellyfin, pas seulement les admins
Le récap est une page du tableau de bord : seuls les administrateurs le voient. Vos utilisateurs peuvent suivre leurs
propres chiffres avec la page [Mes statistiques](/docs/plugin/my-statistics) du plugin, dans Jellyfin.
:::

## Et ensuite

::: cards
- [Utilisateurs](/docs/dashboard/users) La page complète d'une personne.
- [Analyses](/docs/dashboard/insights) Comment regarde tout le foyer.
:::
