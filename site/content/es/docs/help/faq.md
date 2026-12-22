---
title: Preguntas frecuentes
description: "Respuestas breves a las preguntas habituales sobre Jellystics: el plugin, la privacidad, la precisión, la migración, el hardware y más."
---

## General

### ¿Necesito el plugin Jellystics?

No. Jellystics funciona por sí solo: lee las sesiones de Jellyfin cada 5 segundos y registra las reproducciones. El
[plugin](/docs/plugin/overview) hace que las cifras sean exactas (usa los propios eventos de reproducción de Jellyfin),
registra las reproducciones incluso mientras Jellystics está detenido, añade los saltos hacia delante, los inicios de
sesión, las incorporaciones reales a las bibliotecas y el «marcado como visto», guarda una copia del historial dentro
de Jellyfin y ofrece a cada usuario una página [Mis estadísticas](/docs/plugin/my-statistics).

### ¿Funciona con Emby o Plex?

No. Jellystics está hecho solo para Jellyfin.

### ¿Qué versión de Jellyfin necesito?

Jellystics solo necesita la API HTTP de Jellyfin. El plugin necesita Jellyfin **10.11**. Consulta los
[requisitos](/docs/getting-started/requirements).

### ¿Funciona en una Raspberry Pi o en un NAS ARM?

La imagen se publica para `linux/amd64` y `linux/arm64`. Un Raspberry Pi OS de 64 bits funciona.

### ¿Un mismo Jellystics puede seguir varios servidores Jellyfin?

No: un Jellystics sigue un servidor Jellyfin. Ejecuta un Jellystics (con su propia base de datos) por servidor.

### ¿Mis usuarios pueden ver el panel?

Solo los administradores de Jellyfin pueden iniciar sesión. Cualquier otro usuario puede ver sus propias cifras en la
página [Mis estadísticas](/docs/plugin/my-statistics) dentro de Jellyfin, con el plugin.

## Privacidad

### ¿Se envían mis datos a algún sitio?

Jellystics lo guarda todo en tu base de datos PostgreSQL. Solo se conecta a:

- tu servidor Jellyfin;
- `api.github.com`, cuando **Ajustes → Acerca de** busca una nueva versión;
- el servicio MaxMind GeoLite, solo si defines las credenciales de GeoLite;
- la dirección de cada [webhook](/docs/integrations/webhooks) que crees (Discord);
- el servicio push del navegador de tu teléfono, solo si activas las
  [notificaciones push](/docs/integrations/push-notifications).

No hay telemetría.

### ¿Puedo dejar de seguir a una persona?

Sí: desactívala en **Ajustes → Configuración → Seguimiento**. Sus reproducciones dejan de registrarse, vengan del
seguimiento, del plugin o de una importación. Sus reproducciones pasadas se quedan en el historial.

## Cifras

### ¿Por qué Jellystics cuenta menos vistas que Playback Reporting de Jellyfin?

Porque una reproducción de menos de 30 segundos es un **clic**, no una vista, y las pausas no cuentan como tiempo de
reproducción. Las reproducciones de menos de 30 s siguen en el historial (como clics). Consulta el
[glosario](/docs/help/glossary).

### ¿Qué significa «terminado»?

Una vista que llegó al 90 % de la duración. Con el plugin, para películas y episodios de 5 minutos o más, decide en su
lugar el «reproducido hasta el final» del propio Jellyfin.

### ¿Qué precisión tiene el tiempo de reproducción?

Con el plugin: exacta, a partir de los eventos de reproducción. Sin él: a unos segundos, ya que Jellystics lee las
sesiones cada 5 segundos. **Ajustes → Configuración → Calidad de los datos** muestra qué fuente registró las
reproducciones de un periodo.

### ¿Por qué mis días o mis horas son incorrectos?

Define la variable `TZ` con tu zona horaria, por ejemplo `TZ: Europe/Madrid`. Sin ella, todo se calcula en UTC.

### Falta una reproducción que hice mientras Jellystics estaba caído

Sin el plugin, Jellystics solo ve lo que se reproduce mientras funciona. Con el plugin, las reproducciones se
registran dentro de Jellyfin y vuelven en cuanto Jellystics está de nuevo en marcha.

## Migración y datos

### ¿Puedo importar mi historial desde Jellystat?

Sí. Haz una copia de seguridad en Jellystat, copia el archivo JSON en `/app/data/backups/` del contenedor de
Jellystics y restáuralo desde **Ajustes → Copias**. Consulta
[copia de seguridad y restauración](/docs/administration/backup-restore).

### ¿Puedo importar el historial del plugin Playback Reporting?

Sí, de tres formas: a través del plugin de Jellystics, con la tarea **Jellyfin Playback Reporting Plugin Sync** o subiendo una exportación TSV. Consulta
[importar Playback Reporting](/docs/integrations/import-playback-reporting).

### ¿Una importación creará duplicados?

No. Una reproducción ya registrada por otra fuente (misma persona, mismo título, iniciada con unos 2 minutos de
diferencia como máximo, duración similar) se omite.

### ¿Cómo traslado Jellystics a un servidor nuevo?

Vuelca la base de datos, restáurala en el servidor nuevo y conserva el mismo `JWT_SECRET`. Paso a paso en
[copia de seguridad y restauración](/docs/administration/backup-restore).

### ¿Puedo borrar una reproducción?

No desde el panel. La [API HTTP](/docs/reference/http-api) tiene un endpoint para borrar reproducciones por id, para
usos avanzados.

## Puesta en marcha

### ¿Dónde cambio el puerto?

Cambia la parte izquierda de la asignación `ports:` en el archivo compose (`"8080:3000"`). Deja `PORT` en 3000: la
comprobación de estado de la imagen llama al puerto 3000.

### ¿Puedo ponerlo detrás de HTTPS o de un nombre de dominio?

Sí, en la raíz de un nombre de host (`https://stats.example.com/`, no en una subruta). Consulta
[proxy inverso](/docs/administration/reverse-proxy).

### ¿Cómo actualizo?

```bash
docker compose pull
docker compose up -d
```

Las migraciones de la base de datos se ejecutan solas al arrancar. Haz antes una copia de seguridad. Consulta
[actualizar Jellystics](/docs/getting-started/update).

### ¿Cómo uso las versiones beta?

Usa la etiqueta `beta` en lugar de `latest`: `ghcr.io/jellystics/jellystics:beta`. Las betas pueden tener errores:
haz antes una copia de seguridad.

### ¿Puedo automatizar tareas con Jellystics?

Sí. `/metrics` acepta una [clave API](/docs/administration/api-keys); la API de estadísticas acepta un token de sesión
obtenido al iniciar sesión. Consulta la [API HTTP](/docs/reference/http-api).

## Siguientes pasos

::: cards
- [Solución de problemas](/docs/help/troubleshooting) Cuando algo no funciona.
- [Glosario](/docs/help/glossary) Todas las definiciones que hay detrás de las cifras.
:::
