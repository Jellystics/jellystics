---
title: Primeros pasos
description: Lanza la primera sincronización completa, programa las tareas, elige qué seguir y comprueba que se registran las reproducciones.
---

Jellystics está instalado y has iniciado sesión. Unos minutos de configuración ahora te dan un catálogo completo,
sincronizaciones y copias de seguridad cada noche, y estadísticas fiables.

::: steps
### Lanza la primera sincronización completa

Jellystics no copia por sí solo tus bibliotecas y usuarios justo después de la configuración. Lánzala a mano:

1. Abre **Ajustes → Tareas**.
2. En **Full Jellyfin Sync**, haz clic en **Ejecutar**.
3. Sigue el progreso en **Salida de las tareas**, al final de la página.

![Ajustes de tareas](shot:settings-tasks "Ajustes → Tareas: ejecutar una tarea a mano, programarla con una expresión cron y seguir su salida.")

Una biblioteca grande tarda unos minutos. Cuando termina, **Bibliotecas** y **Usuarios** en el menú muestran tu
contenido y tus usuarios de Jellyfin.

::: tip Más rápido: la paleta de comandos
Pulsa <kbd>Ctrl</kbd> <kbd>K</kbd> (<kbd>⌘</kbd> <kbd>K</kbd> en Mac) y elige **Sincronizar** para lanzar la misma
sincronización completa desde cualquier página.
:::

### Guarda las programaciones

Las tareas se programan con expresiones cron de 5 campos (`minute hour day month weekday`) en tu zona horaria `TZ`.

| Tarea | Programación sugerida | Para qué |
|---|---|---|
| **Full Jellyfin Sync** | `0 0 * * *` (cada noche a medianoche) | Mantiene al día el catálogo y los usuarios. |
| **Recently Added Sync** | `0 * * * *` (cada hora) | Los elementos nuevos aparecen en menos de una hora. |
| **Backup** | `0 3 * * *` (cada noche a las 3:00) | Una copia de seguridad en `/app/data/backups` cada noche. |

Para cada tarea, activa **Programar** si hace falta, revisa la **Expresión cron** y haz clic en **Guardar**. Deberías
ver *Programación guardada*.

::: warning Guarda una vez la programación de la sincronización completa
En una instalación nueva, la **Full Jellyfin Sync** nocturna solo queda programada cuando se ha guardado algún ajuste
de tarea. Haz clic una vez en **Guardar** en su expresión cron, aunque mantengas `0 0 * * *`.
:::

Deja **Jellyfin Playback Reporting Plugin Sync** desactivada salvo que quieras importar el historial del plugin oficial
Playback Reporting: consulta [Importar Playback Reporting](/docs/integrations/import-playback-reporting).

### Elige qué seguir

**Ajustes → Configuración → Seguimiento** muestra tus bibliotecas y usuarios. Desactiva los que Jellystics debe
ignorar, por ejemplo una cuenta de pruebas o una biblioteca de vídeos caseros.

::: note
El seguimiento de Jellystics ignora las bibliotecas y los usuarios desactivados. El plugin registra todo del lado de
Jellyfin, así que las reproducciones que registra se siguen sincronizando.
:::

### Comprueba la zona horaria

La tarjeta **Zona horaria**, al final de **Ajustes → Configuración**, muestra la zona horaria que usa Jellystics. Si
indica `UTC` y no estás en UTC, añade `TZ` al archivo compose y ejecuta `docker compose up -d`.

### Reproduce algo

Inicia cualquier película o episodio en Jellyfin. En menos de 5 segundos aparece en la página **En directo**, con el
usuario, el dispositivo y si se reproduce directamente o se transcodifica.

![Página En directo](shot:live "La página En directo: cada reproducción activa, su método de reproducción y su tasa de bits, y las reproducciones simultáneas del día.")

Detenla al cabo de un minuto: la reproducción aparece en **Historial**. Las reproducciones de menos de 30 segundos son
*clics*, no *vistas*, así que no cuentan en la mayoría de los gráficos.

### Instala el plugin (recomendado)

Para tener un tiempo de reproducción exacto, intros omitidas, eventos de biblioteca y una página **Mis estadísticas**
para cada usuario: [instala el plugin](/docs/getting-started/install-plugin).
:::

## Pasos opcionales

| Para | Consulta |
|---|---|
| Recuperar tu historial del plugin oficial Playback Reporting | [Importar Playback Reporting](/docs/integrations/import-playback-reporting) |
| Recibir un aviso en Discord cuando una tarea falla o termina una copia de seguridad | [Webhooks](/docs/integrations/webhooks) |
| Recibir una notificación en el teléfono cuando alguien empieza una película | [Notificaciones push](/docs/integrations/push-notifications) |
| Conectar Prometheus y Grafana | [Prometheus](/docs/integrations/prometheus) |
| Abrir el panel desde fuera de casa | [Proxy inverso](/docs/administration/reverse-proxy) |

## Siguientes pasos

::: cards
- [Orientarse](/docs/dashboard/navigation) Menú, selector de periodo, búsqueda y atajos.
- [El resumen](/docs/dashboard/overview) Leer la página principal.
- [Copias de seguridad](/docs/administration/backup-restore) Qué se guarda y cómo restaurar.
:::
