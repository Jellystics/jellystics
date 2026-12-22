---
title: Webhooks
description: Envía notificaciones a Discord cuando una tarea empieza, termina o falla, cuando termina una copia de seguridad, o cuando se crea o se elimina una clave API.
---

Los webhooks publican un mensaje en un canal de **Discord** cuando ocurre algo en Jellystics: una sincronización
nocturna falló, terminó una copia de seguridad, alguien creó una clave API. Son la forma más sencilla de saber que tus
tareas programadas siguen funcionando.

![Ajustes de webhooks](shot:settings-webhooks "Ajustes → Webhooks: cada webhook con sus eventos, un botón de prueba y la última vez que se disparó.")

::: note Notificaciones de reproducción
Los webhooks tratan de tareas, copias de seguridad y claves API. Para saber cuándo alguien empieza una película, usa
las [notificaciones push](/docs/integrations/push-notifications).
:::

## Eventos

| Evento | Se envía cuando | Campos del mensaje |
|---|---|---|
| **Tarea iniciada** | Empieza una tarea: Full Jellyfin Sync, Recently Added Sync, Backup, importación de Playback Reporting. | Tarea |
| **Tarea completada** | La tarea terminó sin errores. | Tarea, duración |
| **Tarea fallida** | La tarea se detuvo por un error. | Tarea, duración |
| **Copia completada** | Se escribió una copia de seguridad, con la tarea programada o con **Crear una copia**. | Archivo, cuando está disponible |
| **Clave API creada** | Se creó una clave en **Ajustes → Claves API**. | Nombre de la clave |
| **Clave API eliminada** | Se eliminó una clave. | Nombre de la clave |

Tanto las tareas lanzadas a mano como las programadas envían eventos. Los trabajos en segundo plano (seguimiento,
sincronización del plugin) no.

## Añadir un webhook de Discord

::: steps
### Crea el webhook en Discord

En Discord, abre los ajustes del canal que recibirá los mensajes: **Editar canal → Integraciones → Webhooks → Nuevo
webhook**. Ponle un nombre y haz clic en **Copiar URL de webhook**. Tiene este aspecto:

```txt
https://discord.com/api/webhooks/123456789012345678/AbCdEf…
```

::: danger La URL es una contraseña
Cualquiera que tenga esta URL puede publicar en tu canal. No la compartas ni la subas a un repositorio.
:::

### Añádelo en Jellystics

Abre **Ajustes → Webhooks** y haz clic en **Añadir un webhook**.

| Campo | Qué introducir |
|---|---|
| **Nombre** | Texto libre, para ti: `Canal de operaciones`. |
| **URL del webhook de Discord** | La URL copiada de Discord. Solo se aceptan URL `discord.com/api/webhooks/…`. |
| **Nombre del bot** | El nombre que se muestra en Discord. Por defecto: `jellystics_bot`. |
| **URL del avatar del bot** | Opcional: la URL de una imagen para el bot. |
| **Notificaciones** | Marca al menos un evento. |

Haz clic en **Crear**. El webhook aparece en la lista, **Activado**.

### Envía una prueba

Haz clic en el botón del avión de papel (**Enviar una prueba a …**) del webhook. Jellystics publica un mensaje de
ejemplo *Task Completed*. Deberías ver *Notificación de prueba enviada*, y el mensaje en Discord un segundo después.
*Error en la prueba* significa que Jellystics no pudo llegar a Discord, o que Discord respondió con un error: un webhook
eliminado en Discord responde `404 Unknown Webhook`.

### Compruébalo en funcionamiento

La próxima vez que ocurra un evento seleccionado, el webhook publica en Discord y muestra **Último disparo** con la
fecha.
:::

## El avatar del bot

Si **URL del avatar del bot** está vacía, Jellystics usa `<URL pública de Jellystics>/logo.png`, tomada de **Ajustes
→ Configuración → Servidor Jellyfin → URL pública de Jellystics**. Discord descarga la imagen desde sus propios
servidores, así que solo se muestra si esa dirección es accesible desde Internet. Si no, deja ambas vacías (Discord
muestra su avatar por defecto) o apunta el avatar a cualquier imagen pública.

## Gestionar los webhooks

- **Activado** desactiva un webhook sin borrarlo.
- El botón del lápiz lo edita, sin activarlo ni desactivarlo; la papelera lo borra.
- Varios webhooks pueden escuchar el mismo evento, por ejemplo los fallos en un canal de alertas y todo en un canal de
  registros.

## Otros destinos además de Discord

El panel solo crea webhooks de Discord. Para otro destino, como Home Assistant o ntfy, crea el webhook con la
[API](/docs/reference/http-api), con `POST /webhooks/`:

```json title="POST /webhooks/"
{
  "name": "ntfy",
  "url": "http://192.168.1.30/jellystics",
  "method": "POST",
  "trigger_type": "discord",
  "discord_events": ["task_failed"],
  "headers": { "Title": "Jellystics" },
  "payload": { "message": "A Jellystics task failed" },
  "enabled": true
}
```

`method` y `headers` se usan tal cual. `payload`, si está definido, se envía en lugar del mensaje de Discord: es un
objeto JSON fijo, sin los detalles del evento. Las direcciones de tu red están permitidas; las direcciones link-local y
de metadatos de la nube se rechazan.

## Cuando no llega nada

| Comprobación | Cómo |
|---|---|
| Jellystics llega a Discord | `docker exec jellystics wget -qO- https://discord.com/api/v10/gateway` debe mostrar un pequeño JSON. |
| El webhook sigue existiendo en Discord | Envía una prueba: un webhook eliminado en Discord muestra *Error en la prueba*. |
| El evento está seleccionado y el webhook está **Activado** | Mira las etiquetas bajo el nombre del webhook. |

Cada mensaje se envía una sola vez, con un tiempo de espera de 10 segundos y sin reintentos: si Discord o tu conexión
no están disponibles en ese momento, el mensaje se pierde. El registro del contenedor indica entonces
`[webhook] … not delivered`, y el resultado de la tarea sigue estando en **Ajustes → Registros**.

## Siguientes pasos

::: cards
- [Notificaciones push](/docs/integrations/push-notifications) Avisos de reproducción en tu teléfono.
- [Tareas](/docs/administration/tasks) Qué hace cada tarea y cuándo se ejecuta.
:::
