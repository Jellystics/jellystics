---
title: Variables de entorno
description: Todas las variables de entorno que lee Jellystics, su valor por defecto y su efecto, con los secretos de Docker y el modo solo métricas.
---

Las variables de entorno se leen una sola vez, al arrancar. Cámbialas en tu archivo compose y vuelve a crear el
contenedor:

```bash
docker compose up -d
```

Todo lo demás (servidor Jellyfin, tareas, webhooks, claves API) se configura en el panel: consulta los
[ajustes](/docs/administration/settings).

## Referencia

### Obligatorias

| Variable | Descripción |
|---|---|
| `JWT_SECRET` | Secreto que firma las sesiones del panel. Jellystics se niega a arrancar sin él (`config: JWT_SECRET is required`). Usa una cadena aleatoria larga: `openssl rand -hex 32`. Cambiarlo cierra la sesión de todo el mundo. |

### Base de datos

| Variable | Por defecto | Descripción |
|---|---|---|
| `POSTGRES_IP` | `localhost` | Nombre de host o IP de PostgreSQL. Con el archivo compose por defecto: `jellystics-db`. |
| `POSTGRES_PORT` | `5432` | Puerto de PostgreSQL. |
| `POSTGRES_USER` | `postgres` | Usuario. |
| `POSTGRES_PASSWORD` | *(vacío)* | Contraseña. Debe coincidir con la del contenedor de la base de datos. |
| `POSTGRES_DB` | `jellystics` | Nombre de la base de datos. |
| `DATABASE_URL` | — | Cadena de conexión completa. Cuando está definida, se ignoran todas las variables `POSTGRES_*`. Ejemplo: `postgres://jellystics:s3cret@db.lan:5432/jellystics?sslmode=disable`. |

Sin `DATABASE_URL`, Jellystics se conecta con `sslmode=disable`. Usa `DATABASE_URL` para conectarte a una base de
datos que exige TLS (`sslmode=require`). Los archivos de certificados que indique deben poder leerlos el usuario del
contenedor, uid `10001`.

::: warning Actualizar con un POSTGRES_PASSWORD vacío
Hasta la versión 1.8.0, un `POSTGRES_PASSWORD` vacío hacía que Jellystics ignorara `POSTGRES_DB` y usara la base de
datos con el nombre de `POSTGRES_USER` (normalmente `postgres`). Si tu base de datos no tiene contraseña, define
`POSTGRES_DB: postgres` al actualizar, o Jellystics arrancará con una base vacía.
:::

### Servidor

| Variable | Por defecto | Descripción |
|---|---|---|
| `PORT` | `3000` | Puerto HTTP dentro del contenedor. Si lo cambias, cambia también la asignación `ports:` (la comprobación de estado de la imagen llama al puerto 3000). |
| `TZ` | UTC | Zona horaria de las estadísticas y de las programaciones, por ejemplo `Europe/Madrid` o `America/Mexico_City`. Ver más abajo. |
| `DISABLE_DASHBOARD` | `false` | `true` sirve solo la API y `/metrics`: ni panel ni página «Mis estadísticas». |
| `METRICS_API_KEY` | — | En cada arranque, añade este valor como clave API con el nombre `metrics` si aún no existe. Necesaria con `DISABLE_DASHBOARD=true`, donde no hay página para crear claves. |
| `JELLYSTICS_TRUSTED_PROXIES` | — | Direcciones IP o rangos CIDR de tus proxies inversos, separados por comas. Consulta [proxy inverso](/docs/administration/reverse-proxy#indica-tu-proxy-a-jellystics). |

### Jellyfin

| Variable | Por defecto | Descripción |
|---|---|---|
| `JF_HOST` | — | URL de Jellyfin, p. ej. `http://jellyfin:8096`. Se usa al arrancar **solo cuando aún no hay ningún servidor configurado**. Un servidor guardado en la página de configuración inicial o en los ajustes siempre tiene prioridad. |
| `JF_API_KEY` | — | Clave API de Jellyfin. Se usa con `JF_HOST`, solo cuando aún no hay ninguna clave guardada y el servidor guardado es `JF_HOST`. |
| `JELLYSTICS_PUBLIC_URL` | detectada automáticamente | La dirección de Jellystics **vista desde el servidor Jellyfin**, enviada al plugin para la página [Mis estadísticas](/docs/plugin/my-statistics). Se detecta automáticamente como `http://<IP local que usa Jellystics para llegar a Jellyfin>:<PORT>`. Defínela cuando esa deducción es incorrecta (redes Docker, proxy inverso). |

Cuando se aplica `JF_HOST` o `JF_API_KEY`, el registro indica `Jellyfin config initialised from the environment
(JF_HOST: true, JF_API_KEY: true)`.

### Geolocalización por IP

| Variable | Por defecto | Descripción |
|---|---|---|
| `JS_GEOLITE_ACCOUNT_ID` | — | Id de cuenta de MaxMind GeoLite. |
| `JS_GEOLITE_LICENSE_KEY` | — | Clave de licencia de MaxMind GeoLite. |

Con las dos definidas, Jellystics localiza (país y ciudad) las IP remotas de las reproducciones de los últimos 90 días
mediante el servicio web MaxMind GeoLite y las muestra en la [página Reproducción](/docs/dashboard/playback). Sin
ellas, las reproducciones se siguen clasificando como locales o remotas. Crea una cuenta gratuita y una clave de
licencia en el sitio web de MaxMind.

## TZ: la zona horaria

Cada «día», «hora» y «día de la semana» de las estadísticas se calcula en esta zona horaria, y las programaciones cron
la siguen. Defínela según donde vives:

```yaml
    environment:
      TZ: Europe/Paris
```

Sin `TZ`, o con un nombre que Jellystics no conoce, las estadísticas se calculan en UTC y el registro indica:

```txt
TZ is not set: days, hours and plugin import dates are computed in UTC (set TZ, e.g. TZ=Europe/Paris)
```

La zona horaria en uso se muestra en **Ajustes → Configuración → Zona horaria**. Cambiarla más adelante desplaza los
límites de los días de todo el historial: una reproducción a las 23:30 UTC pasa al día siguiente en Madrid.

## Secretos de Docker: `FILE__`

En la imagen Docker, cualquier variable puede leerse desde un archivo: añade el prefijo `FILE__` a su nombre e indica
la ruta.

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

- Un archivo que falta detiene el contenedor: `Error: Secret file '/run/secrets/jwt_secret' does not exist`.
- Si están definidas `X` y `FILE__X`, gana el archivo y se muestra un aviso:
  `Warning: JWT_SECRET was already set but is being overwritten by FILE__JWT_SECRET`.
- Crea un archivo de secreto con, por ejemplo, `openssl rand -hex 32 > secrets/jwt_secret.txt`. El salto de línea
  final se elimina al leer el archivo.

## Modo solo métricas

Para ejecutar Jellystics únicamente como exportador de Prometheus, sin panel:

```yaml title="docker-compose.yml"
    environment:
      JWT_SECRET: "a-long-random-secret"
      DISABLE_DASHBOARD: "true"
      METRICS_API_KEY: "a-long-random-key"
      JF_HOST: http://jellyfin:8096
      JF_API_KEY: your-jellyfin-api-key
      TZ: Europe/Paris
```

El registro indica `Dashboard disabled (DISABLE_DASHBOARD=true) — running as metrics exporter only`. Lee `/metrics`
con el valor de `METRICS_API_KEY`: consulta [Prometheus](/docs/integrations/prometheus).

## Fuera de Docker

Cuando ejecutas tú mismo el binario, Jellystics también lee un archivo `.env` del directorio actual (líneas
`KEY=value`). Las variables de entorno reales tienen prioridad sobre el archivo. El prefijo `FILE__` es una función
exclusiva de la imagen Docker.

## Siguientes pasos

::: cards
- [Instalar Jellystics](/docs/getting-started/install) El archivo compose completo.
- [Proxy inverso](/docs/administration/reverse-proxy) HTTPS y `JELLYSTICS_PUBLIC_URL`.
:::
