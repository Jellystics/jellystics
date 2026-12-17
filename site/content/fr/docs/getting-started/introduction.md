---
title: Introduction
description: Ce qu'est Jellystics, ce qu'il mesure sur votre serveur Jellyfin et comment ses deux parties s'articulent.
---

Jellystics est un tableau de bord de statistiques pour [Jellyfin](https://jellyfin.org). Il enregistre chaque lecture
sur votre serveur et répond aux questions auxquelles Jellyfin ne répond pas : *qui regarde quoi, quand, sur quel
appareil, jusqu'où, et avec quelle qualité de diffusion*. L'historique est conservé dans votre propre base de données,
aussi longtemps que vous le souhaitez.

![Page Vue d'ensemble](shot:overview "La vue d'ensemble : chiffres clés de la période, temps de lecture par jour, toutes les lectures et la répartition par bibliothèque.")

## Ce que vous obtenez

| Domaine | Ce qu'il montre |
|---|---|
| Vue d'ensemble | Temps de lecture, vues, clics et utilisateurs actifs sur n'importe quelle période, comparés à la période précédente. |
| En direct | Qui lit quoi en ce moment, direct play ou transcodage, débit, lectures simultanées. |
| Historique | Toutes les lectures, dans un tableau filtrable ou un calendrier. |
| Bibliothèques et médias | Par bibliothèque, film, série, épisode, artiste et album : spectateurs, complétion, moment où les gens s'arrêtent. |
| Utilisateurs | Statistiques par utilisateur, goûts, comparaisons et récaps annuels. |
| Analyses, Découverte, Lecture | Habitudes et binges, titres abandonnés ou jamais vus, raisons des transcodages et qualité des flux. |
| Intégrations | `/metrics` pour Prometheus, un tableau de bord Grafana, des webhooks Discord, des notifications push sur votre téléphone. |

Chaque chiffre suit des règles précises et documentées : un *clic* est une lecture quelconque, une *vue* est une
lecture d'au moins 30 secondes réellement regardées, un titre est *terminé* à 90 %. Voir le
[glossaire](/docs/help/glossary).

## Les deux parties

Jellystics se compose d'un tableau de bord et d'un plugin facultatif qui tourne dans Jellyfin.

| Partie | Où elle tourne | Rôle |
|---|---|---|
| **Jellystics** | Un conteneur Docker, à côté d'une base PostgreSQL | Stocke l'historique, calcule les statistiques, sert le tableau de bord, l'API, `/metrics`, les webhooks et les sauvegardes. |
| **Plugin Jellystics** | Dans Jellyfin 10.11 | Enregistre chaque lecture à partir des événements de Jellyfin, garde une copie complète de l'historique et offre à chaque utilisateur Jellyfin une page **Mes statistiques**. |

Jellystics fonctionne seul : il demande à Jellyfin les sessions en cours toutes les 5 secondes. Le plugin rend les
données exactes (pauses, déplacements dans la lecture, génériques passés, « lu jusqu'au bout » tel que Jellyfin le
voit) et ajoute ce que l'interrogation périodique ne voit pas : ajouts et suppressions dans les bibliothèques,
connexions, marquages « vu » faits à la main.

::: tip Commencez simple
Installez d'abord Jellystics, vérifiez que les lectures apparaissent, puis ajoutez le plugin. Jellystics bascule de
lui-même sur le plugin dès qu'il le détecte, et revient à son propre suivi si le plugin ne répond plus.
:::

## Pour qui

- **Les propriétaires de serveur** qui veulent savoir comment leur serveur est utilisé, prévoir le stockage et repérer
  les problèmes de transcodage.
- **Les familles et les amis** qui partagent un serveur : chaque utilisateur Jellyfin peut ouvrir sa propre page
  **Mes statistiques** depuis le menu de Jellyfin, sans compte Jellystics.
- **Les adeptes du homelab** qui utilisent déjà Prometheus et Grafana.

Seuls les **administrateurs** Jellyfin peuvent se connecter au tableau de bord. Vos données restent sur votre serveur :
Jellystics ne parle qu'à Jellyfin, et à Internet pour les fonctions facultatives que vous activez (recherche de mises à
jour, Discord, notifications push, géolocalisation IP).

## Et ensuite

::: cards
- [Fonctionnement](/docs/getting-started/how-it-works) Suivez une lecture, du bouton *Lecture* jusqu'aux graphiques.
- [Prérequis](/docs/getting-started/requirements) Ce qu'il vous faut avant l'installation.
- [Installer Jellystics](/docs/getting-started/install) Docker Compose, pas à pas.
- [Le plugin Jellyfin](/docs/plugin/overview) Pourquoi et quand l'ajouter.
:::
