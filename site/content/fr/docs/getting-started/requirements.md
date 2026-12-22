---
title: Prérequis
description: Ce qu'il vous faut avant d'installer Jellystics et son plugin, et quels chemins réseau doivent être ouverts.
---

Parcourez cette liste avant de commencer : la plupart des problèmes d'installation viennent d'un chemin réseau
manquant, pas de Jellystics lui-même.

## Logiciels

| Il vous faut | Pourquoi | Remarques |
|---|---|---|
| **Docker** avec **Docker Compose** v2 | Jellystics est distribué sous forme d'image Docker. | Images pour `linux/amd64` et `linux/arm64` (Raspberry Pi 4/5, machines Apple Silicon, NAS ARM). |
| Un serveur **Jellyfin** | La source de tout. | Le plugin nécessite **Jellyfin 10.11**. Jellystics seul n'utilise que l'API HTTP de Jellyfin. |
| **PostgreSQL** | Stocke l'historique et les statistiques. | Inclus dans le fichier compose (`postgres:18.7`) ; vous n'avez pas à l'installer. Vous pouvez aussi utiliser votre propre serveur avec `DATABASE_URL`. |

Le conteneur Jellystics s'exécute avec un utilisateur sans privilèges, l'uid `10001`, propriétaire de `/app/data`.

## Comptes et clés

| Il vous faut | Où l'obtenir | Utilisé pour |
|---|---|---|
| Une **clé d'API** Jellyfin | Jellyfin : **Tableau de bord → Clés API → +** | Jellystics s'en sert pour lire les bibliothèques, les utilisateurs et les sessions, et pour parler au plugin. |
| Un compte **administrateur** Jellyfin | Votre propre compte Jellyfin | Se connecter au tableau de bord Jellystics. Seuls les administrateurs le peuvent. |

Les utilisateurs Jellyfin ordinaires n'ont jamais besoin d'un compte Jellystics : ils voient leurs propres chiffres
dans Jellyfin grâce à la page [Mes statistiques](/docs/plugin/my-statistics) du plugin.

## Chemins réseau

Trois connexions comptent. Notez les adresses avant d'installer.

| De | Vers | Nécessaire pour | Adresse type |
|---|---|---|---|
| Votre navigateur | Jellystics, port `3000` | Le tableau de bord | `http://192.168.1.20:3000` |
| Jellystics | Jellyfin, port `8096` | Tout | `http://192.168.1.10:8096` ou `http://jellyfin:8096` |
| Jellyfin | Jellystics, port `3000` | Uniquement la page **Mes statistiques** du plugin | `http://192.168.1.20:3000` ou `http://jellystics:3000` |

::: warning Dans un conteneur, « localhost » désigne le conteneur lui-même
Si Jellyfin et Jellystics tournent dans Docker, `http://localhost:8096` saisi dans Jellystics pointe vers le conteneur
Jellystics, pas vers Jellyfin. Utilisez l'IP de l'hôte sur le réseau local, ou placez les deux conteneurs sur le même
réseau Docker et utilisez le nom du conteneur. Le [guide d'installation](/docs/getting-started/install#relier-jellystics-et-jellyfin)
montre les deux.
:::

Jellystics n'a pas besoin d'être accessible depuis Internet. Les utilisateurs Jellyfin accèdent à
**Mes statistiques** via Jellyfin : seul le serveur Jellyfin doit pouvoir joindre Jellystics.

### Accès sortant facultatif

Jellystics fonctionne entièrement hors ligne. Ces fonctions nécessitent un accès sortant à Internet depuis le
conteneur Jellystics :

| Fonction | Contacte |
|---|---|
| Recherche de mises à jour dans **Réglages → À propos** | `api.github.com` |
| [Webhooks Discord](/docs/integrations/webhooks) | `discord.com` |
| [Notifications push](/docs/integrations/push-notifications) | Le service push du navigateur du téléphone (Apple, Google, Mozilla) |
| Géolocalisation IP des lectures à distance | MaxMind GeoLite, avec votre propre compte ([variables d'environnement](/docs/administration/environment-variables)) |

## Horloge et fuseau horaire

- Réglez `TZ` sur votre fuseau horaire (par exemple `Europe/Paris`). Chaque jour, heure et jour de la semaine des
  statistiques, ainsi que chaque tâche planifiée, le suivent.
- Gardez les horloges des machines Jellyfin et Jellystics synchronisées (NTP). Les lectures enregistrées par le plugin
  sont rapprochées de celles enregistrées par Jellystics grâce à leur heure de début.

## HTTPS (facultatif)

Du HTTP simple sur votre réseau local suffit. Le HTTPS, généralement via un
[reverse proxy](/docs/administration/reverse-proxy), n'est nécessaire que pour installer Jellystics comme application
sur un téléphone et recevoir des [notifications push](/docs/integrations/push-notifications), ou pour exposer le
tableau de bord hors de votre réseau.

## Et ensuite

::: cards
- [Installer Jellystics](/docs/getting-started/install) Docker Compose, pas à pas.
- [Variables d'environnement](/docs/administration/environment-variables) Tous les réglages que vous pouvez passer au conteneur.
:::
