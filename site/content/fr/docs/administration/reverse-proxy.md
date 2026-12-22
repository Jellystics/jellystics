---
title: Reverse proxy et HTTPS
description: Servir Jellystics sur son propre domaine en HTTPS derrière nginx, Caddy ou Traefik, avec le WebSocket de la page En direct, et vérifier que tout fonctionne.
---

Jellystics écoute en HTTP simple, sur le port `3000`. Pour l'ouvrir depuis l'extérieur de votre réseau, ou simplement
pour avoir du HTTPS, placez-le derrière un reverse proxy. Trois points comptent :

1. **Transmettez le WebSocket.** La page En direct, le compteur en direct de la barre latérale et la sortie des tâches
   utilisent Socket.IO sur `/socket.io/`. Le proxy doit transmettre les en-têtes `Upgrade` et `Connection`.
2. **Envoyez `X-Forwarded-Proto`.** Jellystics marque son cookie de session `Secure` quand la requête est arrivée en
   HTTPS.
3. **Utilisez la racine d'un nom d'hôte.** Servez Jellystics sur `https://stats.example.com/`, pas sous un chemin comme
   `https://example.com/jellystics/` : le tableau de bord utilise des chemins absolus et ne prend pas en charge les
   sous-chemins.

Les exemples utilisent `stats.example.com` : remplacez-le par votre domaine, et faites pointer son enregistrement DNS
vers le proxy.

::: tabs
@tab nginx
```nginx title="/etc/nginx/conf.d/jellystics.conf"
# Ne passe la connexion en WebSocket que si le client le demande.
map $http_upgrade $connection_upgrade {
    default upgrade;
    ''      close;
}

server {
    listen 80;
    server_name stats.example.com;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl;
    server_name stats.example.com;

    ssl_certificate     /etc/letsencrypt/live/stats.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/stats.example.com/privkey.pem;

    # Envois de sauvegardes et imports Playback Reporting (nginx refuse par défaut les corps de plus de 1 Mo).
    client_max_body_size 200m;

    location / {
        proxy_pass http://127.0.0.1:3000;
        proxy_http_version 1.1;
        proxy_set_header Host              $host;
        proxy_set_header X-Real-IP         $remote_addr;
        proxy_set_header X-Forwarded-For   $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    location /socket.io/ {
        proxy_pass http://127.0.0.1:3000;
        proxy_http_version 1.1;
        proxy_set_header Upgrade           $http_upgrade;
        proxy_set_header Connection        $connection_upgrade;
        proxy_set_header Host              $host;
        proxy_set_header X-Forwarded-For   $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_buffering off;
        proxy_read_timeout 1h;
    }
}
```

Vérifiez et rechargez :

```bash
sudo nginx -t && sudo systemctl reload nginx
```

Si nginx tourne dans Docker sur le même réseau que Jellystics, remplacez `127.0.0.1:3000` par `jellystics:3000`.

@tab Caddy
```txt title="Caddyfile"
stats.example.com {
    reverse_proxy jellystics:3000
}
```

C'est tout : Caddy obtient le certificat, redirige le HTTP vers le HTTPS, transmet les WebSockets et envoie
`X-Forwarded-Proto` de lui-même. Utilisez `localhost:3000` au lieu de `jellystics:3000` quand Caddy tourne sur l'hôte.

```bash
caddy validate --config /etc/caddy/Caddyfile && sudo systemctl reload caddy
```

@tab Traefik
Ajoutez des labels au service `jellystics` de votre fichier compose, et placez-le sur le réseau que surveille Traefik :

```yaml title="docker-compose.yml"
services:
  jellystics:
    image: ghcr.io/jellystics/jellystics:latest
    # … environment, volumes, depends_on comme avant …
    labels:
      - traefik.enable=true
      - traefik.http.routers.jellystics.rule=Host(`stats.example.com`)
      - traefik.http.routers.jellystics.entrypoints=websecure
      - traefik.http.routers.jellystics.tls.certresolver=letsencrypt
      - traefik.http.services.jellystics.loadbalancer.server.port=3000
    networks:
      - default
      - proxy

networks:
  proxy:
    external: true
```

Traefik transmet les WebSockets et définit `X-Forwarded-Proto` sans configuration supplémentaire. `websecure` et
`letsencrypt` sont les noms habituels du point d'entrée HTTPS et du résolveur de certificats : utilisez les noms de
votre configuration Traefik. Puis :

```bash
docker compose up -d
```
:::

## Déclarer votre proxy à Jellystics

Jellystics freine les essais de mots de passe : après 10 connexions échouées pour un utilisateur depuis une adresse IP,
50 depuis une adresse IP ou 50 pour un utilisateur, en 5 minutes, il répond `429` (*Trop de tentatives échouées*) jusqu'à
la fin de la fenêtre. Derrière un proxy, tous les visiteurs semblent venir du proxy : ils partagent donc ces limites.
Déclarez le proxy :

```yaml title="docker-compose.yml (service jellystics)"
    environment:
      # …
      JELLYSTICS_TRUSTED_PROXIES: "172.18.0.0/16"
```

Indiquez les adresses IP ou les plages CIDR **depuis lesquelles** le proxy se connecte, séparées par des virgules. Pour
un proxy dans Docker, c'est le sous-réseau du réseau qu'il partage avec Jellystics (`docker network inspect <réseau>`).
Jellystics lit alors l'adresse du visiteur dans `X-Forwarded-For`, seulement pour les requêtes venant de ces adresses.
N'indiquez que vos propres proxys ; une valeur invalide ne fait confiance à personne et est signalée dans le journal.

## Ne plus exposer le port 3000

Une fois le proxy fonctionnel, cessez de publier le port pour tout le réseau. Dans le fichier compose, supprimez le bloc
`ports:` (quand le proxy joint le conteneur par un réseau Docker) ou limitez-le à l'hôte :

```yaml title="docker-compose.yml"
    ports:
      - "127.0.0.1:3000:3000"
```

## Vérifier que tout fonctionne

::: steps
### Le tableau de bord répond
```bash
curl -s https://stats.example.com/auth/isConfigured
```
Attendu : `{"jellyfinUrl":"http://jellyfin:8096","state":1,"timezone":"Europe/Paris"}`. `state` vaut `0` avant la
première configuration.

### Socket.IO répond
```bash
curl -s "https://stats.example.com/socket.io/?EIO=4&transport=polling"
```
Attendu : une ligne qui commence par `0{"sid":` et contient `"upgrades":["websocket"]`.

### Le WebSocket s'établit
Connectez-vous, ouvrez **En direct**, puis les outils de développement du navigateur → **Réseau** → filtre **WS**. Une
requête vers `/socket.io/?EIO=4&transport=websocket` doit avoir le statut **101 Switching Protocols**. Lancez une vidéo
dans Jellyfin : la carte apparaît en moins de 5 secondes.
:::

## Pièges

::: warning La page En direct ne se met jamais à jour
Le reste du tableau de bord fonctionne, mais **En direct** reste vide ou figée, et la sortie des tâches ne bouge
jamais : le WebSocket ne passe pas. Vérifiez les en-têtes `Upgrade` / `Connection` (nginx) et que rien devant (un CDN,
un WAF) ne bloque les WebSockets.
:::

::: warning 413 Request Entity Too Large
L'envoi d'une sauvegarde ou l'import d'un fichier Playback Reporting échoue : le proxy limite la taille des requêtes.
Augmentez `client_max_body_size` (nginx) ou l'équivalent de votre proxy.
:::

::: warning Un portail SSO devant Jellystics
Authelia, Authentik ou un autre portail d'authentification peut protéger le tableau de bord, mais certains chemins sont
appelés par des machines, pas par des navigateurs :

- `/metrics` est appelé par Prometheus avec une [clé d'API](/docs/administration/api-keys) : excluez-le du portail, ou
  laissez Prometheus collecter Jellystics directement sur le réseau interne ;
- `/api/me/` et `/me/` sont appelés par **Jellyfin** pour la page [Mes statistiques](/docs/plugin/my-statistics).
  Laissez Jellyfin joindre Jellystics directement, et réglez si besoin `JELLYSTICS_PUBLIC_URL` sur cette adresse
  interne.

Un 401 du portail ne vous déconnecte pas de Jellystics : seul un 401 venant de Jellystics lui-même le fait.
:::

::: tip L'adresse de « Mes statistiques » n'est pas l'adresse publique
`JELLYSTICS_PUBLIC_URL` est l'adresse de Jellystics **vue depuis le serveur Jellyfin**, généralement
`http://jellystics:3000` ou `http://192.168.1.20:3000`, et non votre `https://stats.example.com` public. Voir les
[variables d'environnement](/docs/administration/environment-variables).
:::

## Et ensuite

::: cards
- [Connexion et sessions](/docs/administration/sign-in-and-sessions) Comment fonctionne le cookie de session derrière HTTPS.
- [Variables d'environnement](/docs/administration/environment-variables) `PORT`, `JELLYSTICS_PUBLIC_URL` et le reste.
:::
