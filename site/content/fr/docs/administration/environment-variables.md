---
title: Variables d'environnement
description: Chaque variable d'environnement que lit Jellystics, sa valeur par défaut et son effet, avec les secrets Docker et le mode métriques seules.
---

Les variables d'environnement sont lues une seule fois, au démarrage. Modifiez-les dans votre fichier compose, puis
recréez le conteneur :

```bash
docker compose up -d
```

Tout le reste (serveur Jellyfin, tâches, webhooks, clés d'API) se règle dans le tableau de bord : voir les
[réglages](/docs/administration/settings).

## Référence

### Obligatoire

| Variable | Description |
|---|---|
| `JWT_SECRET` | Secret qui signe les sessions du tableau de bord. Jellystics refuse de démarrer sans lui (`config: JWT_SECRET is required`). Utilisez une longue chaîne aléatoire : `openssl rand -hex 32`. Le changer déconnecte tout le monde. |

### Base de données

| Variable | Défaut | Description |
|---|---|---|
| `POSTGRES_IP` | `localhost` | Nom d'hôte ou IP de PostgreSQL. Avec le fichier compose par défaut : `jellystics-db`. |
| `POSTGRES_PORT` | `5432` | Port de PostgreSQL. |
| `POSTGRES_USER` | `postgres` | Utilisateur. |
| `POSTGRES_PASSWORD` | *(vide)* | Mot de passe. Doit correspondre à celui du conteneur de base de données. |
| `POSTGRES_DB` | `jellystics` | Nom de la base. |
| `DATABASE_URL` | — | Chaîne de connexion complète. Quand elle est définie, toutes les variables `POSTGRES_*` sont ignorées. Exemple : `postgres://jellystics:s3cret@db.lan:5432/jellystics?sslmode=disable`. |

Sans `DATABASE_URL`, Jellystics se connecte avec `sslmode=disable`. Utilisez `DATABASE_URL` pour vous connecter à une
base qui exige TLS (`sslmode=require`). Les fichiers de certificats qu'elle désigne doivent être lisibles par
l'utilisateur du conteneur, l'uid `10001`.

::: warning Mise à jour avec un POSTGRES_PASSWORD vide
Jusqu'à la version 1.8.0, un `POSTGRES_PASSWORD` vide faisait ignorer `POSTGRES_DB` : Jellystics utilisait la base
portant le nom de `POSTGRES_USER` (généralement `postgres`). Si votre base n'a pas de mot de passe, définissez
`POSTGRES_DB: postgres` à la mise à jour, sinon Jellystics démarre sur une base vide.
:::

### Serveur

| Variable | Défaut | Description |
|---|---|---|
| `PORT` | `3000` | Port HTTP dans le conteneur. Si vous le changez, changez aussi le mappage `ports:` (le health check de l'image appelle le port 3000). |
| `TZ` | UTC | Fuseau horaire des statistiques et des planifications, par exemple `Europe/Paris` ou `America/New_York`. Voir plus bas. |
| `DISABLE_DASHBOARD` | `false` | `true` ne sert que l'API et `/metrics` : ni tableau de bord, ni page « Mes statistiques ». |
| `METRICS_API_KEY` | — | À chaque démarrage, ajoute cette valeur comme clé d'API nommée `metrics` si elle n'existe pas encore. Nécessaire avec `DISABLE_DASHBOARD=true`, où il n'y a pas de page pour créer des clés. |
| `JELLYSTICS_TRUSTED_PROXIES` | — | Adresses IP ou plages CIDR de vos reverse proxys, séparées par des virgules. Voir [reverse proxy](/docs/administration/reverse-proxy#declarer-votre-proxy-a-jellystics). |

### Jellyfin

| Variable | Défaut | Description |
|---|---|---|
| `JF_HOST` | — | URL de Jellyfin, par ex. `http://jellyfin:8096`. Utilisée au démarrage **uniquement tant qu'aucun serveur n'est configuré**. Un serveur enregistré dans la page de configuration ou dans les réglages l'emporte toujours. |
| `JF_API_KEY` | — | Clé d'API Jellyfin. Utilisée avec `JF_HOST`, uniquement tant qu'aucune clé n'est enregistrée et que le serveur enregistré est `JF_HOST`. |
| `JELLYSTICS_PUBLIC_URL` | détectée automatiquement | L'adresse de Jellystics **vue depuis le serveur Jellyfin**, transmise au plugin pour la page [Mes statistiques](/docs/plugin/my-statistics). Détectée automatiquement sous la forme `http://<IP locale qu'utilise Jellystics pour joindre Jellyfin>:<PORT>`. Définissez-la quand cette devinette est fausse (réseaux Docker, reverse proxy). |

Quand `JF_HOST` ou `JF_API_KEY` est appliquée, le journal indique `Jellyfin config initialised from the environment
(JF_HOST: true, JF_API_KEY: true)`.

### Géolocalisation IP

| Variable | Défaut | Description |
|---|---|---|
| `JS_GEOLITE_ACCOUNT_ID` | — | Identifiant du compte MaxMind GeoLite. |
| `JS_GEOLITE_LICENSE_KEY` | — | Clé de licence MaxMind GeoLite. |

Avec les deux, Jellystics localise les IP distantes des lectures des 90 derniers jours (pays et ville) via le service
web MaxMind GeoLite et les affiche sur la [page Lecture](/docs/dashboard/playback). Sans elles, les lectures restent
classées en local ou à distance. Créez un compte gratuit et une clé de licence sur le site de MaxMind.

## TZ : le fuseau horaire

Chaque « jour », « heure » et « jour de la semaine » des statistiques est calculé dans ce fuseau horaire, et les
planifications cron le suivent. Réglez-le sur l'endroit où vous vivez :

```yaml
    environment:
      TZ: Europe/Paris
```

Sans `TZ`, ou avec un nom que Jellystics ne connaît pas, les statistiques sont calculées en UTC et le journal indique :

```txt
TZ is not set: days, hours and plugin import dates are computed in UTC (set TZ, e.g. TZ=Europe/Paris)
```

Le fuseau utilisé est affiché dans **Réglages → Configuration → Fuseau horaire**. Le changer plus tard déplace les
limites des jours de tout l'historique : une lecture à 23 h 30 UTC passe au lendemain à Paris.

## Secrets Docker : `FILE__`

Dans l'image Docker, n'importe quelle variable peut être lue depuis un fichier : préfixez son nom par `FILE__` et
indiquez le chemin.

```yaml title="docker-compose.yml"
services:
  jellystics:
    environment:
      FILE__JWT_SECRET: /run/secrets/jwt_secret
      FILE__POSTGRES_PASSWORD: /run/secrets/db_password
    secrets:
      - jwt_secret
      - db_password

secrets:
  jwt_secret:
    file: ./secrets/jwt_secret.txt
  db_password:
    file: ./secrets/db_password.txt
```

- Un fichier manquant arrête le conteneur : `Error: Secret file '/run/secrets/jwt_secret' does not exist`.
- Si `X` et `FILE__X` sont tous deux définis, le fichier l'emporte et un avertissement s'affiche :
  `Warning: JWT_SECRET was already set but is being overwritten by FILE__JWT_SECRET`.
- Créez un fichier de secret avec, par exemple, `openssl rand -hex 32 > secrets/jwt_secret.txt`. Un saut de ligne
  final est retiré à la lecture du fichier.

## Mode métriques seules

Pour faire tourner Jellystics uniquement comme exportateur Prometheus, sans tableau de bord :

```yaml title="docker-compose.yml"
    environment:
      JWT_SECRET: "a-long-random-secret"
      DISABLE_DASHBOARD: "true"
      METRICS_API_KEY: "a-long-random-key"
      JF_HOST: http://jellyfin:8096
      JF_API_KEY: your-jellyfin-api-key
      TZ: Europe/Paris
```

Le journal indique `Dashboard disabled (DISABLE_DASHBOARD=true) — running as metrics exporter only`. Collectez
`/metrics` avec la valeur de `METRICS_API_KEY` : voir [Prometheus](/docs/integrations/prometheus).

## Hors Docker

Quand vous lancez vous-même le binaire, Jellystics lit aussi un fichier `.env` dans le dossier courant (lignes
`KEY=value`). Les vraies variables d'environnement l'emportent sur le fichier. Le préfixe `FILE__` est une
fonctionnalité de l'image Docker uniquement.

## Et ensuite

::: cards
- [Installer Jellystics](/docs/getting-started/install) Le fichier compose complet.
- [Reverse proxy](/docs/administration/reverse-proxy) HTTPS et `JELLYSTICS_PUBLIC_URL`.
:::
