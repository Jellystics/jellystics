---
title: Proxy inverso y HTTPS
description: Sirve Jellystics en su propio dominio con HTTPS detrás de nginx, Caddy o Traefik, con el WebSocket de la página En directo, y comprueba que funciona.
---

Jellystics escucha en HTTP simple, en el puerto `3000`. Para abrirlo desde fuera de tu red, o simplemente para tener
HTTPS, ponlo detrás de un proxy inverso. Importan tres cosas:

1. **Reenvía el WebSocket.** La página En directo, el contador en directo de la barra lateral y la salida de las
   tareas usan Socket.IO en `/socket.io/`. El proxy debe transmitir las cabeceras `Upgrade` y `Connection`.
2. **Envía `X-Forwarded-Proto`.** Jellystics marca su cookie de sesión como `Secure` cuando la petición llegó por
   HTTPS.
3. **Usa la raíz de un nombre de host.** Sirve Jellystics en `https://stats.example.com/`, no bajo una ruta como
   `https://example.com/jellystics/`: el panel usa rutas absolutas y no admite una subruta.

Los ejemplos usan `stats.example.com`: sustitúyelo por tu dominio y apunta su registro DNS al proxy.

::: tabs
@tab nginx
```nginx title="/etc/nginx/conf.d/jellystics.conf"
# Actualiza la conexión solo cuando el cliente lo pide (WebSocket).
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

    # Subidas de copias e importaciones de Playback Reporting (nginx rechaza por defecto los cuerpos de más de 1 MB).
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

Comprueba y recarga:

```bash
sudo nginx -t && sudo systemctl reload nginx
```

Si nginx se ejecuta en Docker en la misma red que Jellystics, sustituye `127.0.0.1:3000` por `jellystics:3000`.

@tab Caddy
```txt title="Caddyfile"
stats.example.com {
    reverse_proxy jellystics:3000
}
```

Eso es todo: Caddy obtiene el certificado, redirige HTTP a HTTPS, reenvía los WebSockets y envía `X-Forwarded-Proto`
por sí solo. Usa `localhost:3000` en lugar de `jellystics:3000` cuando Caddy se ejecuta en el host.

```bash
caddy validate --config /etc/caddy/Caddyfile && sudo systemctl reload caddy
```

@tab Traefik
Añade etiquetas al servicio `jellystics` de tu archivo compose y ponlo en la red que vigila Traefik:

```yaml title="docker-compose.yml"
services:
  jellystics:
    image: ghcr.io/jellystics/jellystics:latest
    # … environment, volumes y depends_on como antes …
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

Traefik reenvía los WebSockets y define `X-Forwarded-Proto` sin configuración adicional. `websecure` y `letsencrypt`
son los nombres habituales del punto de entrada HTTPS y del resolvedor de certificados: usa los nombres de tu
configuración de Traefik. Después:

```bash
docker compose up -d
```
:::

## Indica tu proxy a Jellystics

Jellystics frena los intentos de adivinar contraseñas: tras 10 inicios de sesión fallidos de un usuario desde una
dirección IP, 50 desde una dirección IP o 50 de un usuario, en 5 minutos, responde `429` (*Demasiados intentos
fallidos*) hasta que pasa la ventana. Detrás de un proxy, todos los visitantes parecen venir del proxy, así que
comparten esos límites. Declara el proxy:

```yaml title="docker-compose.yml (servicio jellystics)"
    environment:
      # …
      JELLYSTICS_TRUSTED_PROXIES: "172.18.0.0/16"
```

Indica las direcciones IP o los rangos CIDR **desde los que** se conecta el proxy, separados por comas. Con un proxy en
Docker, es la subred de la red que comparte con Jellystics (`docker network inspect <red>`). Jellystics lee entonces la
dirección del visitante en `X-Forwarded-For`, solo en las peticiones que vienen de esas direcciones. Indica solo tus
propios proxies; un valor no válido no confía en nadie y queda registrado.

## Deja de exponer el puerto 3000

Cuando el proxy funcione, deja de publicar el puerto para toda la red. En el archivo compose, quita el bloque `ports:`
(cuando el proxy llega al contenedor por una red Docker) o limítalo al host:

```yaml title="docker-compose.yml"
    ports:
      - "127.0.0.1:3000:3000"
```

## Comprobar que funciona

::: steps
### El panel responde
```bash
curl -s https://stats.example.com/auth/isConfigured
```
Resultado esperado: `{"jellyfinUrl":"http://jellyfin:8096","state":1,"timezone":"Europe/Paris"}`. `state` vale `0`
antes de la primera configuración.

### Socket.IO responde
```bash
curl -s "https://stats.example.com/socket.io/?EIO=4&transport=polling"
```
Resultado esperado: una línea que empieza por `0{"sid":` y contiene `"upgrades":["websocket"]`.

### El WebSocket se establece
Inicia sesión, abre **En directo** y después las herramientas para desarrolladores del navegador → **Red** → filtra por
**WS**. Una petición a `/socket.io/?EIO=4&transport=websocket` debe tener el estado **101 Switching Protocols**.
Inicia un vídeo en Jellyfin: la tarjeta aparece en menos de 5 segundos.
:::

## Errores frecuentes

::: warning La página En directo nunca se actualiza
El resto del panel funciona, pero **En directo** se queda vacía o congelada, y la salida de las tareas no avanza: el
WebSocket no pasa. Revisa las cabeceras `Upgrade` / `Connection` (nginx) y que nada por delante (una CDN, un WAF)
bloquee los WebSockets.
:::

::: warning 413 Request Entity Too Large
Subir una copia de seguridad o importar un archivo de Playback Reporting falla: el proxy limita el tamaño de la
petición. Aumenta `client_max_body_size` (nginx) o el equivalente de tu proxy.
:::

::: warning Un portal SSO delante de Jellystics
Authelia, Authentik u otro portal de forward-auth puede proteger el panel, pero a algunas rutas las llaman máquinas,
no navegadores:

- a `/metrics` la llama Prometheus con una [clave API](/docs/administration/api-keys): exclúyela del portal, o deja
  que Prometheus lea Jellystics directamente en la red interna;
- a `/api/me/` y `/me/` las llama **Jellyfin** para la página [Mis estadísticas](/docs/plugin/my-statistics). Deja
  que Jellyfin llegue directamente a Jellystics, y define `JELLYSTICS_PUBLIC_URL` con esa dirección interna si hace
  falta.

Un 401 del portal no cierra tu sesión en Jellystics: solo lo hace un 401 del propio Jellystics.
:::

::: tip La dirección de «Mis estadísticas» no es la dirección pública
`JELLYSTICS_PUBLIC_URL` es la dirección de Jellystics **vista desde el servidor Jellyfin**, normalmente
`http://jellystics:3000` o `http://192.168.1.20:3000`, no tu dirección pública `https://stats.example.com`. Consulta
las [variables de entorno](/docs/administration/environment-variables).
:::

## Siguientes pasos

::: cards
- [Inicio de sesión y sesiones](/docs/administration/sign-in-and-sessions) Cómo funciona la cookie de sesión detrás de HTTPS.
- [Variables de entorno](/docs/administration/environment-variables) `PORT`, `JELLYSTICS_PUBLIC_URL` y el resto.
:::
