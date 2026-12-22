---
title: Requisitos
description: Lo que necesitas antes de instalar Jellystics y su plugin, y qué conexiones de red deben estar abiertas.
---

Revisa esta lista antes de empezar: la mayoría de los problemas de instalación vienen de una conexión de red que falta,
no del propio Jellystics.

## Software

| Necesitas | Para qué | Notas |
|---|---|---|
| **Docker** con **Docker Compose** v2 | Jellystics se distribuye como imagen Docker. | Imágenes para `linux/amd64` y `linux/arm64` (Raspberry Pi 4/5, equipos Apple Silicon, NAS ARM). |
| Un servidor **Jellyfin** | El origen de todo. | El plugin necesita **Jellyfin 10.11**. Jellystics por sí solo solo usa la API HTTP de Jellyfin. |
| **PostgreSQL** | Guarda el historial y las estadísticas. | Incluido en el archivo compose (`postgres:18.7`); no tienes que instalarlo. También puedes usar tu propio servidor con `DATABASE_URL`. |

El contenedor de Jellystics se ejecuta con un usuario sin privilegios, uid `10001`, propietario de `/app/data`.

## Cuentas y claves

| Necesitas | Dónde se obtiene | Para qué se usa |
|---|---|---|
| Una **clave API** de Jellyfin | Jellyfin: **Panel de control → Claves API → +** | Jellystics lee con ella las bibliotecas, los usuarios y las sesiones, y se comunica con el plugin. |
| Una cuenta de **administrador** de Jellyfin | Tu propia cuenta de Jellyfin | Iniciar sesión en el panel de Jellystics. Solo los administradores pueden hacerlo. |

Los usuarios normales de Jellyfin nunca necesitan una cuenta de Jellystics: ven sus propias cifras en Jellyfin con la
página [Mis estadísticas](/docs/plugin/my-statistics) del plugin.

## Conexiones de red

Hay tres conexiones importantes. Apunta las direcciones antes de instalar.

| Desde | Hacia | Necesaria para | Dirección típica |
|---|---|---|---|
| Tu navegador | Jellystics, puerto `3000` | El panel | `http://192.168.1.20:3000` |
| Jellystics | Jellyfin, puerto `8096` | Todo | `http://192.168.1.10:8096` o `http://jellyfin:8096` |
| Jellyfin | Jellystics, puerto `3000` | Solo la página **Mis estadísticas** del plugin | `http://192.168.1.20:3000` o `http://jellystics:3000` |

::: warning «localhost» dentro de un contenedor es el propio contenedor
Si Jellyfin y Jellystics se ejecutan en Docker, `http://localhost:8096` escrito en Jellystics apunta al contenedor de
Jellystics, no a Jellyfin. Usa la IP de red local del host, o pon los dos contenedores en la misma red Docker y usa el
nombre del contenedor. La [guía de instalación](/docs/getting-started/install#conecta-jellystics-y-jellyfin) muestra
ambas opciones.
:::

Jellystics no tiene por qué ser accesible desde Internet. Los usuarios de Jellyfin llegan a **Mis estadísticas** a
través de Jellyfin, así que solo el servidor Jellyfin tiene que poder llegar a Jellystics.

### Acceso saliente opcional

Jellystics funciona totalmente sin conexión. Estas funciones necesitan acceso saliente a Internet desde el contenedor
de Jellystics:

| Función | Contacta con |
|---|---|
| Comprobación de actualizaciones en **Ajustes → Acerca de** | `api.github.com` |
| [Webhooks de Discord](/docs/integrations/webhooks) | `discord.com` |
| [Notificaciones push](/docs/integrations/push-notifications) | El servicio push del navegador del teléfono (Apple, Google, Mozilla) |
| Geolocalización por IP de las reproducciones remotas | MaxMind GeoLite, con tu propia cuenta ([variables de entorno](/docs/administration/environment-variables)) |

## Reloj y zona horaria

- Define `TZ` con tu zona horaria (por ejemplo `Europe/Madrid`). Todos los días, horas y días de la semana de las
  estadísticas, y todas las tareas programadas, la siguen.
- Mantén sincronizados los relojes de los hosts de Jellyfin y Jellystics (NTP). Las reproducciones registradas por el
  plugin se emparejan con las registradas por Jellystics por su hora de inicio.

## HTTPS (opcional)

HTTP simple en tu red local está bien. Solo necesitas HTTPS, normalmente mediante un
[proxy inverso](/docs/administration/reverse-proxy), para instalar Jellystics como aplicación en un teléfono y recibir
[notificaciones push](/docs/integrations/push-notifications), o para exponer el panel fuera de tu red.

## Siguientes pasos

::: cards
- [Instalar Jellystics](/docs/getting-started/install) Docker Compose, paso a paso.
- [Variables de entorno](/docs/administration/environment-variables) Todos los ajustes que puedes pasar al contenedor.
:::
