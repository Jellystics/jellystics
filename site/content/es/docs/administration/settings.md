---
title: Ajustes
description: "Todas las secciones de los ajustes de Jellystics, campo por campo: servidor Jellyfin, plugin, calidad de los datos, seguimiento, tareas, copias de seguridad, registros, webhooks, claves API, notificaciones y acerca de."
---

Abre los ajustes desde el menú de usuario (arriba a la derecha) → **Ajustes**. Los ajustes tienen ocho secciones,
listadas a la izquierda: **Configuración**, **Tareas**, **Copias**, **Registros**, **Webhooks**, **Claves API**,
**Notificaciones** y **Acerca de**. Cada sección tiene su propia dirección (`/settings/config`, `/settings/tasks`…).

Algunas cosas **no** se configuran aquí: la base de datos, el secreto y el puerto son variables de entorno que se leen
al arrancar (consulta las [variables de entorno](/docs/administration/environment-variables)).

## Configuración

![Ajustes, configuración](shot:settings-config "La sección Configuración: servidor Jellyfin, plugin, calidad de los datos, seguimiento y zona horaria.")

### Servidor Jellyfin

*Conexión usada para leer bibliotecas, usuarios y sesiones.*

| Campo | Qué introducir |
|---|---|
| **URL de Jellyfin** | La dirección que usa Jellystics para llegar a Jellyfin, con `http://` o `https://`, por ejemplo `http://192.168.1.10:8096`, o `http://jellyfin:8096` cuando los dos se ejecutan en la misma red Docker. Sin ruta al final. |
| **Clave API** | Una clave API de Jellyfin. **Déjala vacía para conservar la clave actual.** Crea una en Jellyfin: **Panel de control → Claves API → +**. |
| **URL pública de Jellystics** | Opcional. La dirección de Jellystics tal como la abres, p. ej. `https://stats.example.com`. Solo se usa como avatar por defecto del bot en las notificaciones de Discord (`<url>/logo.png`). |

**Probar la conexión** comprueba la URL con la clave que escribiste (así que necesita la clave) y responde
*Conectado a <nombre del servidor>* o *Error de conexión: …*. **Guardar** guarda los valores.

::: warning Cambiar de servidor
Apuntar Jellystics a otro servidor Jellyfin conserva en la base de datos el historial del primero. Los ids de usuarios
y elementos del nuevo servidor no coincidirán. Usa una instancia de Jellystics (y una base de datos) distinta por cada
servidor Jellyfin.
:::

### Plugin Jellystics

El estado del [plugin Jellystics](/docs/plugin/overview) en tu servidor Jellyfin.

![Tarjeta del plugin](shot:settings-plugin "La tarjeta del plugin y la tarjeta de calidad de los datos.")

| Estado | Significado |
|---|---|
| **Activo** | El plugin respondió hace menos de 2 minutos. Registra las reproducciones; el seguimiento integrado permanece en silencio. |
| **Sin sincronizar** | Ninguna sincronización correcta desde hace más de 2 minutos. Mientras tanto, el seguimiento integrado registra las reproducciones, así que no se pierde nada. |
| **No detectado** | El plugin no está instalado. La tarjeta muestra la URL del repositorio que hay que añadir en Jellyfin. |

La tarjeta también muestra la **Versión** del plugin, el **Esquema de API**, la **Última sincronización**, las
**Reproducciones sincronizadas**, el último error, el estado de la **Página «Mis estadísticas»** y dos botones:
**Guardar el historial en el plugin** y **Resincronizar desde el plugin**. Todo ello se explica en
[sincronización con Jellystics](/docs/plugin/sync).

### Calidad de los datos

*De dónde vienen las reproducciones del periodo y qué precisión tiene cada fuente.* Para el periodo seleccionado: la
parte del tiempo de reproducción registrada por el **Plugin Jellystics**, el **Seguimiento Jellystics**, las
**Importaciones Playback Reporting**, las **Otras importaciones** y la **Copia restaurada**, y después qué detalles se
capturaron (posición de parada, pista de audio y subtítulos, detalles de reproducción, detalles de transcodificación).
Consulta [datos recopilados](/docs/plugin/collected-data).

### Seguimiento

*El seguimiento de actividad ignora las bibliotecas y usuarios sin seguimiento.* Un interruptor por biblioteca y por
usuario.

- Desactivar un **usuario** o una **biblioteca** hace que sus reproducciones dejen de registrarse a partir de ese
  momento, vengan de donde vengan: el seguimiento integrado, el plugin Jellystics, la sincronización de Playback
  Reporting o una importación TSV. Una reproducción en curso se descarta.
- Las reproducciones pasadas se quedan en el historial, y restaurar una copia devuelve todo lo que contiene.

### Zona horaria

La zona horaria del servidor (la variable `TZ`), usada para cada «día», «hora» y «día de la semana» de las
estadísticas y para las programaciones. Aquí es de solo lectura: cambia `TZ` y reinicia el contenedor.

## Tareas

Lanza las sincronizaciones y las copias de seguridad ahora o según una programación, importa un archivo de Playback
Reporting y sigue la salida. Consulta [tareas](/docs/administration/tasks).

## Copias

Crea, descarga, restaura y borra copias de seguridad. Consulta
[copia de seguridad y restauración](/docs/administration/backup-restore).

La sección también tiene una tarjeta **Retención de registros**: las entradas del registro de tareas más antiguas que
ese número de días (30 por defecto) se borran, una vez al día y al arrancar.

## Registros

Las últimas ejecuciones de tareas con su resultado. Consulta [registros](/docs/administration/logs).

## Webhooks

Notificaciones de Discord para tareas, copias de seguridad y claves API. Consulta
[webhooks](/docs/integrations/webhooks).

## Claves API

Claves para Prometheus. Consulta [claves API](/docs/administration/api-keys).

## Notificaciones

Notificaciones de reproducción en tu teléfono, a través de la aplicación instalada. Consulta las
[notificaciones push](/docs/integrations/push-notifications).

## Acerca de

![Ajustes, acerca de](shot:settings-about "Versión instalada y última versión, y enlaces.")

**Versión instalada**, **Última versión** (leída de las etiquetas de GitHub del proyecto al abrir la página) y una
etiqueta **Al día** o **Actualización disponible** con **Descargar la actualización** (las notas de la versión), o **No
se pudo comprobar si hay actualizaciones** cuando no se puede llegar a GitHub.
**Buscar actualizaciones** vuelve a consultar. **Repositorio de GitHub** y **Abrir una incidencia** abren el proyecto.
Para actualizar, consulta [actualizar Jellystics](/docs/getting-started/update).

## Siguientes pasos

::: cards
- [Tareas](/docs/administration/tasks) Programa las sincronizaciones y las copias de seguridad.
- [Copia de seguridad y restauración](/docs/administration/backup-restore) Protege tu historial.
:::
