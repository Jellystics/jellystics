---
title: Se repérer
description: La barre latérale, la palette de recherche, le sélecteur de période et la comparaison, les exports CSV, les thèmes, les langues et le menu utilisateur.
---

Toutes les pages du tableau de bord partagent le même cadre : une barre latérale à gauche, une barre supérieure avec
le fil d'Ariane, le bouton de recherche, le sélecteur de période et votre menu utilisateur. Apprenez-les une fois, et
toutes les pages se lisent de la même façon.

![La vue d'ensemble dans son cadre](shot:overview "La barre latérale à gauche, la barre supérieure avec le fil d'Ariane, le sélecteur de période et le menu utilisateur.")

## La barre latérale

Les pages sont regroupées selon la question à laquelle elles répondent :

| Groupe | Pages | Pour… |
|---|---|---|
| **Observer** | [Vue d'ensemble](/docs/dashboard/overview), [En direct](/docs/dashboard/live), [Historique](/docs/dashboard/history) | voir ce qui se passe maintenant et ce qui s'est passé sur une période. |
| **Explorer** | [Bibliothèques](/docs/dashboard/libraries), [Utilisateurs](/docs/dashboard/users) | creuser une bibliothèque, un titre ou une personne. |
| **Comprendre** | [Analyses](/docs/dashboard/insights), [Découverte](/docs/dashboard/discover), [Lecture](/docs/dashboard/playback) | repérer les habitudes, les contenus oubliés et les problèmes de diffusion. |

**En direct** affiche un point rouge avec le nombre de lectures en cours dès que quelqu'un lance une lecture. Sur un
téléphone, la barre latérale devient un bouton de menu (☰) en haut à gauche.

![Vue d'ensemble sur un téléphone](shot:overview-mobile "Sur un téléphone, la barre latérale s'ouvre depuis le bouton de menu.")

## Recherche et commandes : <kbd>Ctrl</kbd> <kbd>K</kbd>

Appuyez sur <kbd>Ctrl</kbd> <kbd>K</kbd> (<kbd>⌘</kbd> <kbd>K</kbd> sur Mac), ou cliquez sur **Rechercher** dans la barre
latérale ou sur la loupe de la barre supérieure. La palette de commandes s'ouvre.

![Palette de commandes](shot:search "Tapez quelques lettres : les titres, épisodes, pistes et utilisateurs apparaissent, puis les pages et les actions.")

- **Tapez un titre ou un nom.** La recherche porte sur les films, séries, épisodes, albums, artistes, pistes et
  utilisateurs (8 de chaque au maximum, les noms qui commencent par votre saisie en premier). Chaque résultat indique
  son type et son parent, par exemple *Épisode · Severance · 2025*.
- **Allez à une page.** Tapez `hist` et appuyez sur <kbd>Entrée</kbd> pour ouvrir **Historique**.
- **Lancez une action.** **Synchroniser** démarre immédiatement une **Full Jellyfin Sync** ; **Basculer le thème**
  alterne entre clair et sombre.
- <kbd>↑</kbd> <kbd>↓</kbd> pour vous déplacer, <kbd>Entrée</kbd> pour ouvrir, <kbd>Échap</kbd> pour fermer.

::: tip La période vous suit
Ouvrir une page ou un titre depuis la palette conserve la période sélectionnée. Si vous regardez les 7 derniers jours
sur la vue d'ensemble et cherchez *Dune : Deuxième partie*, le film s'ouvre sur les mêmes 7 jours.
:::

## Le sélecteur de période

Presque tous les chiffres de Jellystics sont calculés sur une période. Le sélecteur de la barre supérieure la fixe pour
tout le tableau de bord.

![Sélecteur de période](shot:period-picker "Des préréglages, une période personnalisée et l'interrupteur de comparaison.")

| Choix | Période |
|---|---|
| **Aujourd'hui** | Depuis minuit. |
| **7 derniers jours**, **30 derniers jours**, **90 derniers jours** | Les 7, 30 ou 90 derniers jours, aujourd'hui compris. **30 derniers jours** est la valeur par défaut. |
| **Mois en cours** | Depuis le 1er du mois en cours. |
| **Année en cours** | Depuis le 1er janvier. |
| **Tout** | Depuis la toute première lecture enregistrée. |
| **Période personnalisée…** | Choisissez **Du** et **Au**, puis **Appliquer**. Les deux jours sont inclus. |

Les jours commencent à minuit dans le fuseau horaire du serveur (la variable `TZ`, voir les
[variables d'environnement](/docs/administration/environment-variables)), pas dans celui de votre navigateur.

La page En direct, les récaps et les réglages ont leurs propres dates : le sélecteur y est masqué.

### Comparer à la période précédente

Activez **Comparer à la période précédente** pour placer chaque chiffre à côté du même chiffre sur la période juste
avant (même nombre de jours). Sur la vue d'ensemble, le graphique trace la période précédente en ligne grise et chaque
tuile reçoit un écart :

- les quantités (temps de lecture, vues, clics, utilisateurs) affichent une variation relative, par exemple **+12 %** ;
- les ratios (complétion) affichent un écart en **points**, par exemple **+3 pts** quand 61 % devient 64 %.

La comparaison est utilisée par la vue d'ensemble, les pages utilisateur et la page Lecture. Elle n'est pas disponible
avec **Tout**.

![Vue d'ensemble avec la comparaison](shot:overview-compare "La période précédente apparaît en ligne grise, et chaque tuile affiche son évolution.")

## Tout est dans l'adresse

La période, les filtres, l'onglet ouvert, l'ordre de tri et la vue de l'historique sont tous enregistrés dans l'URL.
Mettez une vue en favori, partagez-la avec un autre administrateur ou utilisez le bouton Précédent du navigateur : vous
retrouvez exactement la même page.

Par exemple, `/history?range=7d&view=calendar` ouvre le calendrier de l'historique sur les 7 derniers jours, et
`/users/<id>?tab=taste` ouvre l'onglet **Goûts** d'un utilisateur.

## Télécharger n'importe quel graphique en CSV

Chaque carte de graphique a un bouton **CSV** dans son coin supérieur droit. Il télécharge les chiffres du graphique,
tels qu'ils sont tracés (dates, valeurs, libellés), prêts pour un tableur. Le fichier est en UTF-8 avec une ligne
d'en-tête.

Le tableau de l'historique a un bouton **Exporter** plus large : il demande au serveur tout l'historique filtré, toutes
les lignes, pas seulement la page affichée. Voir [Historique](/docs/dashboard/history).

## Ce qui est cliquable

Une règle vaut partout : si c'est un titre, un utilisateur ou une barre avec un nom, c'est un lien.

- Les barres de **Top contenus** ouvrent le titre ; les barres d'**Utilisateurs** ouvrent l'utilisateur.
- Les points de **Toutes les lectures** ouvrent le titre de cette lecture.
- Les barres d'épisode de **Rétention par épisode** ouvrent l'épisode.
- Les cellules client et appareil de l'historique ajoutent un filtre.
- Le fil d'Ariane en haut vous fait remonter : *Bibliothèques › Films › Dune : Deuxième partie*.

## Le menu utilisateur

Cliquez sur votre nom en haut à droite.

| Entrée | Effet |
|---|---|
| **Thème clair** / **Thème sombre** | Change de thème. Sans choix, le tableau de bord suit le réglage de votre système. Le choix est enregistré dans ce navigateur. |
| **Langue** | **English**, **Français**, **Español**. Enregistrée dans ce navigateur. |
| **Réglages** | Ouvre [les réglages](/docs/administration/settings). |
| **Se déconnecter** | Met fin à cette session et révoque son jeton Jellyfin. Voir [Connexion et sessions](/docs/administration/sign-in-and-sessions). |

![Vue d'ensemble en thème clair](shot:overview-light "Le thème clair.")

## États vides et erreurs

- **Aucune donnée sur la période** : rien n'a été enregistré sur la période. Élargissez-la ou attendez de nouvelles
  lectures.
- **Données collectées à partir du…** : la carte utilise des informations que Jellystics n'enregistre que depuis une
  certaine version (débit, réseau, raisons de transcodage). Les lectures plus anciennes ne sont pas comptées dans cette
  carte.
- **Impossible de charger…** avec **Réessayer** : la requête a échoué. Vérifiez que Jellystics et sa base tournent ;
  voir le [dépannage](/docs/help/troubleshooting).

## Et ensuite

::: cards
- [Vue d'ensemble](/docs/dashboard/overview) Le sens de chaque tuile et de chaque graphique de la page d'accueil.
- [Glossaire](/docs/help/glossary) Clics, vues, complétion et les autres définitions.
:::
