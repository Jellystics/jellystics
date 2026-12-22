---
title: Installer Jellystics
description: Lancer Jellystics et sa base PostgreSQL avec Docker Compose, le relier à Jellyfin et vérifier que tout fonctionne.
---

Ce guide installe Jellystics avec Docker Compose : un conteneur pour Jellystics, un autre pour sa base PostgreSQL.
Comptez une dizaine de minutes. Il vous faut [Docker avec Compose](/docs/getting-started/requirements) et un terminal
sur la machine qui fera tourner Jellystics.

::: steps
### Créer un dossier

Tout ce qui concerne Jellystics tient dans un seul dossier : le fichier compose maintenant, et plus tard les commandes
que vous lancerez.

```bash
mkdir -p ~/jellystics && cd ~/jellystics
```

### Générer les secrets

Jellystics a besoin de deux secrets : le mot de passe de la base de données et `JWT_SECRET`, qui signe les sessions du
tableau de bord. Générez deux longues chaînes aléatoires :

```bash
openssl rand -hex 32   # celle-ci pour POSTGRES_PASSWORD
openssl rand -hex 32   # celle-ci pour JWT_SECRET
```

::: danger Gardez JWT_SECRET privé et stable
Quiconque connaît `JWT_SECRET` pourrait forger une session du tableau de bord. Le changer plus tard déconnecte tout le
monde. Jellystics refuse de démarrer sans lui.
:::

### Écrire le fichier compose

Créez `docker-compose.yml` et collez-y les secrets de l'étape précédente. Le mot de passe doit être identique dans les
deux services.

```yaml title="docker-compose.yml"
services:
  jellystics-db:
    image: postgres:18.7
    container_name: jellystics-db
    restart: unless-stopped
    shm_size: "1gb"
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: "paste-the-first-secret-here"
      POSTGRES_DB: jellystics
    volumes:
      - postgres-data:/var/lib/postgresql
    healthcheck:
      test: ["CMD-SHELL", "pg_isready --dbname=postgres --username=postgres"]
      interval: 10s
      timeout: 5s
      retries: 5

  jellystics:
    image: ghcr.io/jellystics/jellystics:latest
    container_name: jellystics
    restart: unless-stopped
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: "paste-the-first-secret-here"
      POSTGRES_IP: jellystics-db
      POSTGRES_PORT: 5432
      JWT_SECRET: "paste-the-second-secret-here"
      TZ: Europe/Paris
    volumes:
      - jellystics-backup-data:/app/data
    ports:
      - "3000:3000"
    depends_on:
      jellystics-db:
        condition: service_healthy

volumes:
  postgres-data:
  jellystics-backup-data:
```

Le rôle de chaque partie :

| Réglage | Pourquoi |
|---|---|
| `TZ` | Le fuseau horaire de toutes les statistiques et tâches planifiées. Mettez [le vôtre](https://en.wikipedia.org/wiki/List_of_tz_database_time_zones), par exemple `America/New_York`. |
| `postgres-data` | La base de données : tout votre historique. Ne supprimez jamais ce volume. |
| `jellystics-backup-data` → `/app/data` | Les sauvegardes (`/app/data/backups`) et les fichiers téléversés pour une restauration. |
| `ports: "3000:3000"` | Le tableau de bord sur le port 3000 de l'hôte. Changez le nombre de gauche pour utiliser un autre port, par exemple `"8080:3000"`. |
| `healthcheck` + `depends_on` | Jellystics attend que PostgreSQL accepte les connexions. |

::: note Conteneur sans privilèges
Jellystics s'exécute avec l'uid `10001`. Au démarrage, il s'approprie `/app/data`, que ce soit un volume ou un montage
de dossier. Les autres fichiers qu'il lit, comme des certificats TLS de base de données, doivent être lisibles par cet
utilisateur. Avec `user:` ou `--user`, rien n'est modifié : l'utilisateur choisi doit pouvoir écrire dans `/app/data`.
:::

::: tip Secrets Docker
Chaque variable peut aussi être lue depuis un fichier : `FILE__JWT_SECRET: /run/secrets/jwt_secret`. Voir les
[variables d'environnement](/docs/administration/environment-variables).
:::

### Relier Jellystics et Jellyfin

Jellystics doit joindre Jellyfin, et, pour la page **Mes statistiques** du plugin, Jellyfin doit joindre Jellystics.
Choisissez le cas qui correspond à votre installation.

::: tabs
@tab Jellyfin sur une autre machine ou hors Docker
Rien à changer dans le fichier compose. Vous saisirez l'adresse de Jellyfin sur le réseau local dans l'écran de
configuration, par exemple `http://192.168.1.10:8096`.

Si vous comptez installer le plugin, ajoutez l'adresse à laquelle **Jellyfin** joint Jellystics : l'IP locale de la
machine qui fait tourner Jellystics, avec le port hôte de la ligne `ports:` (ici `3000`) :

```yaml title="docker-compose.yml (service jellystics)"
    environment:
      # …
      JELLYSTICS_PUBLIC_URL: http://192.168.1.20:3000
```

@tab Jellyfin dans Docker sur le même hôte
Placez les deux conteneurs sur un réseau Docker commun, pour qu'ils se joignent par leur nom de conteneur. Créez le
réseau une fois :

```bash
docker network create media
```

Ajoutez-le au service `jellystics` et déclarez-le à la fin du fichier :

```yaml title="docker-compose.yml"
services:
  jellystics:
    # …
    environment:
      # …
      JELLYSTICS_PUBLIC_URL: http://jellystics:3000
    networks:
      - default
      - media

networks:
  media:
    external: true
```

Ajoutez le même réseau `media` à votre conteneur Jellyfin (dans son propre fichier compose), puis recréez-le. Dans
l'écran de configuration, vous saisirez `http://jellyfin:8096`, où `jellyfin` est le **nom du conteneur** Jellyfin.
:::

::: note Pourquoi JELLYSTICS_PUBLIC_URL ?
Sans elle, Jellystics devine sa propre adresse à partir de la connexion qu'il ouvre vers Jellyfin :
`http://<son IP>:3000`. Dans Docker, c'est l'IP interne du conteneur, qu'une autre machine ne peut pas joindre.
Définir la variable supprime cette devinette. Elle ne sert qu'au plugin, jamais à votre navigateur.
:::

### Démarrer les conteneurs

```bash
docker compose up -d
```

Docker télécharge les images, démarre PostgreSQL, attend qu'il soit prêt, puis démarre Jellystics. Le schéma de la
base est créé automatiquement au premier démarrage.

### Vérifier que tout tourne

```bash
docker compose ps
docker compose logs jellystics
```

Les deux conteneurs doivent être `Up`, et les journaux doivent se terminer par :

```txt
Jellystics listening on :3000
```

| Vous voyez | Signification |
|---|---|
| `JWT_SECRET is required` | La variable est vide ou absente. |
| `database: …` puis le conteneur redémarre | Jellystics ne joint pas PostgreSQL : vérifiez `POSTGRES_PASSWORD` (même valeur dans les deux services) et `POSTGRES_IP`. |
| `TZ is not set: days, hours … are computed in UTC` | Ajoutez `TZ` et relancez `docker compose up -d`. |

### Ouvrir le tableau de bord

Ouvrez `http://<hôte>:3000` dans votre navigateur, par exemple `http://192.168.1.20:3000`. Vous devez voir l'écran
**Connecter Jellyfin**.

![Écran de configuration](shot:setup "Premier démarrage : Jellystics demande l'URL de Jellyfin et une clé d'API.")
:::

Vous êtes prêt pour la [première connexion](/docs/getting-started/first-login).

## Autres façons de le faire tourner

- **Votre propre PostgreSQL** : supprimez le service `jellystics-db` et faites pointer `DATABASE_URL` (ou les variables
  `POSTGRES_*`) vers votre serveur.
- **Métriques seules** : `DISABLE_DASHBOARD=true` ne sert que l'API et `/metrics`, pour un exportateur Prometheus sans
  interface. Voir [Prometheus](/docs/integrations/prometheus#mode-sans-interface).
- **Une version fixe** : remplacez `latest` par une étiquette de version, par exemple
  `ghcr.io/jellystics/jellystics:v1.7.0`. Voir [Mettre à jour](/docs/getting-started/update).
- **Derrière un nom de domaine** : voir [reverse proxy](/docs/administration/reverse-proxy). La page En direct utilise
  un WebSocket.

## Et ensuite

::: cards
- [Première connexion](/docs/getting-started/first-login) Reliez Jellyfin et connectez-vous.
- [Variables d'environnement](/docs/administration/environment-variables) Toutes les options du conteneur.
:::
