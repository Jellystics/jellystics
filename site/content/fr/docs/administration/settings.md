---
title: Réglages
description: Chaque section des réglages de Jellystics, champ par champ : serveur Jellyfin, plugin, qualité des données, suivi, tâches, sauvegardes, journaux, webhooks, clés d'API, notifications et À propos.
---

Ouvrez les réglages depuis le menu utilisateur (en haut à droite) → **Réglages**. Les réglages comptent huit sections,
listées à gauche : **Configuration**, **Tâches**, **Sauvegardes**, **Journaux**, **Webhooks**, **Clés API**,
**Notifications** et **À propos**. Chaque section a sa propre adresse (`/settings/config`, `/settings/tasks`…).

Certaines choses ne se règlent **pas** ici : la base de données, le secret et le port sont des variables
d'environnement, lues au démarrage (voir les [variables d'environnement](/docs/administration/environment-variables)).

## Configuration

![Réglages, configuration](shot:settings-config "La section Configuration : serveur Jellyfin, plugin, qualité des données, suivi et fuseau horaire.")

### Serveur Jellyfin

*Connexion utilisée pour lire les bibliothèques, utilisateurs et sessions.*

| Champ | Quoi saisir |
|---|---|
| **URL Jellyfin** | L'adresse que Jellystics utilise pour joindre Jellyfin, avec `http://` ou `https://`, par exemple `http://192.168.1.10:8096`, ou `http://jellyfin:8096` quand les deux tournent dans le même réseau Docker. Sans chemin à la fin. |
| **Clé d'API** | Une clé d'API Jellyfin. **Laisser vide pour conserver la clé actuelle.** Créez-en une dans Jellyfin : **Tableau de bord → Clés API → +**. |
| **URL publique de Jellystics** | Facultatif. L'adresse de Jellystics telle que vous l'ouvrez, par ex. `https://stats.example.com`. Ne sert que d'avatar par défaut du bot dans les notifications Discord (`<url>/logo.png`). |

**Tester la connexion** vérifie l'URL avec la clé saisie (elle est donc nécessaire) et répond *Connecté à <nom du
serveur>* ou *Échec de la connexion : …*. **Enregistrer** enregistre les valeurs.

::: warning Changer de serveur
Faire pointer Jellystics vers un autre serveur Jellyfin garde l'historique du premier dans la base. Les identifiants
d'utilisateurs et de contenus du nouveau serveur ne correspondront pas. Utilisez une instance de Jellystics (et une base)
distincte par serveur Jellyfin.
:::

### Plugin Jellystics

L'état du [plugin Jellystics](/docs/plugin/overview) sur votre serveur Jellyfin.

![Carte du plugin](shot:settings-plugin "La carte du plugin et la carte de qualité des données.")

| État | Signification |
|---|---|
| **Actif** | Le plugin a répondu il y a moins de 2 minutes. Il enregistre les lectures ; le suivi intégré reste en retrait. |
| **Ne synchronise plus** | Aucune synchronisation réussie depuis plus de 2 minutes. Le suivi intégré enregistre les lectures en attendant : rien n'est perdu. |
| **Non détecté** | Le plugin n'est pas installé. La carte affiche l'URL du dépôt à ajouter dans Jellyfin. |

La carte affiche aussi la **Version** du plugin, le **Schéma d'API**, la **Dernière synchro**, les
**Lectures synchronisées**, la dernière erreur, l'état de la **Page « Mes statistiques »**, et deux boutons :
**Sauvegarder l'historique dans le plugin** et **Resynchroniser depuis le plugin**. Tout cela est expliqué dans
[Synchronisation avec Jellystics](/docs/plugin/sync).

### Qualité des données

*D'où viennent les lectures de la période, et quelle est la précision de chaque source.* Pour la période sélectionnée :
la part du temps de lecture enregistrée par le **Plugin Jellystics**, le **Suivi Jellystics**, les
**Imports Playback Reporting**, les **Autres imports** et la **Sauvegarde restaurée**, puis les détails capturés
(position d'arrêt, piste audio et de sous-titres, détails de lecture, détails du transcodage). Voir
[les données collectées](/docs/plugin/collected-data).

### Suivi

*Les bibliothèques et utilisateurs non suivis sont ignorés par le suivi d'activité.* Un interrupteur par bibliothèque
et par utilisateur.

- Désactiver un **utilisateur** ou une **bibliothèque** empêche d'enregistrer leurs lectures à partir de ce moment,
  quelle qu'en soit la source : le suivi intégré, le plugin Jellystics, la synchronisation Playback Reporting ou un
  import TSV. Une lecture en cours est abandonnée.
- Les lectures passées restent dans l'historique, et la restauration d'une sauvegarde rend tout ce qu'elle contient.

### Fuseau horaire

Le fuseau horaire du serveur (la variable `TZ`), utilisé pour chaque « jour », « heure » et « jour de la semaine » des
statistiques et pour les planifications. Il est en lecture seule ici : changez `TZ` et redémarrez le conteneur.

## Tâches

Lancez les synchronisations et les sauvegardes maintenant ou selon une planification, importez un fichier Playback
Reporting et suivez la sortie. Voir [les tâches](/docs/administration/tasks).

## Sauvegardes

Créez, téléchargez, restaurez et supprimez des sauvegardes. Voir
[sauvegarde et restauration](/docs/administration/backup-restore).

La section comporte aussi une carte **Conservation des journaux** : les entrées du journal des tâches plus anciennes que
ce nombre de jours (30 par défaut) sont supprimées, une fois par jour et au démarrage.

## Journaux

Les dernières exécutions de tâches avec leur résultat. Voir [les journaux](/docs/administration/logs).

## Webhooks

Les notifications Discord pour les tâches, les sauvegardes et les clés d'API. Voir
[les webhooks](/docs/integrations/webhooks).

## Clés API

Les clés pour Prometheus. Voir [les clés d'API](/docs/administration/api-keys).

## Notifications

Les notifications de lecture sur votre téléphone, via l'application installée. Voir
[les notifications push](/docs/integrations/push-notifications).

## À propos

![Réglages, À propos](shot:settings-about "Version installée, dernière version et liens.")

**Version installée**, **Dernière version** (lue dans les tags GitHub du projet à l'ouverture de la page), et un badge
**À jour** ou **Mise à jour disponible** avec **Télécharger la mise à jour** (les notes de version), ou **Impossible de
vérifier les mises à jour** quand GitHub est injoignable.
**Rechercher des mises à jour** relance la vérification. **Dépôt GitHub** et **Ouvrir un ticket** ouvrent le projet.
Pour mettre à jour, voir [mettre à jour Jellystics](/docs/getting-started/update).

## Et ensuite

::: cards
- [Tâches](/docs/administration/tasks) Planifiez les synchronisations et les sauvegardes.
- [Sauvegarde et restauration](/docs/administration/backup-restore) Protégez votre historique.
:::
