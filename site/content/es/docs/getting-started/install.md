---
title: Instalar Jellystics
description: Ejecuta Jellystics y su base de datos PostgreSQL con Docker Compose, conéctalo a Jellyfin y comprueba que funciona.
---

Esta guía instala Jellystics con Docker Compose: un contenedor para Jellystics y otro para su base de datos
PostgreSQL. Lleva unos diez minutos. Necesitas [Docker con Compose](/docs/getting-started/requirements) y una terminal
en la máquina que ejecutará Jellystics.

::: steps
### Crea una carpeta

Todo lo relativo a Jellystics vive en una carpeta: ahora el archivo compose y, más adelante, los comandos que ejecutes.

```bash
mkdir -p ~/jellystics && cd ~/jellystics
```

### Genera los secretos

Jellystics necesita dos secretos: la contraseña de la base de datos y `JWT_SECRET`, que firma las sesiones del panel.
Genera dos cadenas aleatorias largas:

```bash
openssl rand -hex 32   # úsala para POSTGRES_PASSWORD
openssl rand -hex 32   # úsala para JWT_SECRET
```

::: danger Mantén JWT_SECRET privado y estable
Quien conozca `JWT_SECRET` podría falsificar una sesión del panel. Cambiarlo más adelante cierra la sesión de todo el
mundo. Jellystics se niega a arrancar sin él.
:::

### Escribe el archivo compose

Crea `docker-compose.yml` y pega los secretos del paso anterior. La contraseña debe ser la misma en los dos servicios.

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

Qué hace cada parte:

| Ajuste | Para qué |
|---|---|
| `TZ` | La zona horaria de todas las estadísticas y tareas programadas. Usa [la tuya](https://en.wikipedia.org/wiki/List_of_tz_database_time_zones), por ejemplo `Europe/Madrid` o `America/Mexico_City`. |
| `postgres-data` | La base de datos: todo tu historial. No borres nunca este volumen. |
| `jellystics-backup-data` → `/app/data` | Copias de seguridad (`/app/data/backups`) y archivos subidos para restaurar. |
| `ports: "3000:3000"` | El panel en el puerto 3000 del host. Cambia el número de la izquierda para usar otro puerto, por ejemplo `"8080:3000"`. |
| `healthcheck` + `depends_on` | Jellystics espera a que PostgreSQL acepte conexiones. |

::: note Contenedor sin privilegios
Jellystics se ejecuta con el uid `10001`. Al arrancar se apropia de `/app/data`, sea un volumen o una carpeta montada.
Los demás archivos que lee, como los certificados TLS de la base de datos, deben poder leerlos ese usuario. Con `user:`
o `--user` no cambia nada: el usuario que elijas debe poder escribir en `/app/data`.
:::

::: tip Secretos de Docker
Cualquier variable puede leerse desde un archivo: `FILE__JWT_SECRET: /run/secrets/jwt_secret`. Consulta las
[variables de entorno](/docs/administration/environment-variables).
:::

### Conecta Jellystics y Jellyfin

Jellystics debe poder llegar a Jellyfin y, para la página **Mis estadísticas** del plugin, Jellyfin debe poder llegar
a Jellystics. Elige el caso que corresponde a tu instalación.

::: tabs
@tab Jellyfin en otra máquina o fuera de Docker
No hay nada que cambiar en el archivo compose. En la pantalla de configuración introducirás la dirección de red local
de Jellyfin, por ejemplo `http://192.168.1.10:8096`.

Si piensas instalar el plugin, añade la dirección con la que **Jellyfin** llega a Jellystics: la IP de red local de la
máquina que ejecuta Jellystics, con el puerto del host de la línea `ports:` (aquí `3000`):

```yaml title="docker-compose.yml (servicio jellystics)"
    environment:
      # …
      JELLYSTICS_PUBLIC_URL: http://192.168.1.20:3000
```

@tab Jellyfin en Docker en el mismo host
Pon los dos contenedores en una red Docker compartida, para que se encuentren por su nombre de contenedor. Crea la red
una sola vez:

```bash
docker network create media
```

Añádela al servicio `jellystics` y declárala al final del archivo:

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

Añade la misma red `media` a tu contenedor de Jellyfin (en su propio archivo compose) y vuelve a crearlo. En la
pantalla de configuración introducirás `http://jellyfin:8096`, donde `jellyfin` es el **nombre del contenedor** de
Jellyfin.
:::

::: note ¿Por qué JELLYSTICS_PUBLIC_URL?
Sin ella, Jellystics deduce su propia dirección a partir de la conexión que abre hacia Jellyfin:
`http://<su IP>:3000`. Dentro de Docker es la IP interna del contenedor, que otra máquina no puede alcanzar. Definir
la variable evita esa deducción. Solo la usa el plugin, nunca tu navegador.
:::

### Arranca los contenedores

```bash
docker compose up -d
```

Docker descarga las imágenes, arranca PostgreSQL, espera a que esté en buen estado y después arranca Jellystics. El
esquema de la base de datos se crea automáticamente en el primer arranque.

### Comprueba que funciona

```bash
docker compose ps
docker compose logs jellystics
```

Los dos contenedores deben estar `Up`, y los registros deben terminar con:

```txt
Jellystics listening on :3000
```

| Ves | Significa |
|---|---|
| `JWT_SECRET is required` | La variable está vacía o falta. |
| `database: …` y luego el contenedor se reinicia | Jellystics no llega a PostgreSQL: revisa `POSTGRES_PASSWORD` (el mismo valor en los dos servicios) y `POSTGRES_IP`. |
| `TZ is not set: days, hours … are computed in UTC` | Añade `TZ` y vuelve a ejecutar `docker compose up -d`. |

### Abre el panel

Abre `http://<host>:3000` en tu navegador, por ejemplo `http://192.168.1.20:3000`. Deberías ver la pantalla
**Conectar Jellyfin**.

![Pantalla de configuración](shot:setup "Primer arranque: Jellystics pide la URL de Jellyfin y una clave API.")
:::

Ya puedes pasar al [primer inicio de sesión](/docs/getting-started/first-login).

## Otras formas de ejecutarlo

- **Tu propio PostgreSQL**: quita el servicio `jellystics-db` y apunta `DATABASE_URL` (o las variables `POSTGRES_*`) a
  tu servidor.
- **Solo métricas**: `DISABLE_DASHBOARD=true` sirve únicamente la API y `/metrics`, como exportador de Prometheus sin
  interfaz. Consulta [Prometheus](/docs/integrations/prometheus#modo-sin-interfaz).
- **Una versión fija**: sustituye `latest` por la etiqueta de una versión, por ejemplo
  `ghcr.io/jellystics/jellystics:v1.7.0`. Consulta [Actualizar](/docs/getting-started/update).
- **Detrás de un nombre de dominio**: consulta [proxy inverso](/docs/administration/reverse-proxy). La página En
  directo usa un WebSocket.

## Siguientes pasos

::: cards
- [Primer inicio de sesión](/docs/getting-started/first-login) Conecta Jellyfin e inicia sesión.
- [Variables de entorno](/docs/administration/environment-variables) Todas las opciones del contenedor.
:::
