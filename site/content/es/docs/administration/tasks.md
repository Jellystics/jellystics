---
title: Tareas programadas
description: Las cuatro tareas de Jellystics, qué hace cada una, cómo lanzarlas ahora, cómo programarlas con cron y los trabajos que siempre se ejecutan en segundo plano.
---

Las tareas mantienen el catálogo de Jellystics al día con Jellyfin y hacen las copias de seguridad. Abre **Ajustes →
Tareas**.

![Ajustes, tareas](shot:settings-tasks "Las cuatro tareas con su última ejecución, el interruptor de programación y la expresión cron.")

## Las cuatro tareas

| Tarea | Qué hace | Programación por defecto |
|---|---|---|
| **Full Jellyfin Sync** | Lee de Jellyfin todos los usuarios, bibliotecas, películas, series, temporadas, episodios, álbumes y pistas. Marca como archivado lo que se eliminó de Jellyfin. Después, la ejecución programada actualiza la caché de geolocalización por IP. | Todos los días a medianoche (`0 0 * * *`). Siempre activa. |
| **Recently Added Sync** | Lee los usuarios, las bibliotecas y los **100 últimos elementos** de cada biblioteca. Rápida: úsala para ver enseguida los títulos nuevos. | Cada hora (`0 * * * *`), **desactivada** hasta que la actives. |
| **Backup** | Escribe un archivo de copia de seguridad. Consulta [copia de seguridad y restauración](/docs/administration/backup-restore). | Todos los días a las 3:00 (`0 3 * * *`), **desactivada** hasta que la actives. |
| **Jellyfin Playback Reporting Plugin Sync** | Importa el historial del plugin oficial Playback Reporting a través de la API de Jellyfin. Se omite cuando se detecta el plugin Jellystics (el plugin importa ese historial por sí mismo). | Todos los días a las 4:00 (`0 4 * * *`), **desactivada** hasta que la actives. |

Solo se sincronizan las bibliotecas de tipo películas, series y música. Las demás se omiten (la salida de la tarea
indica *Skipping library … not tracked*).

::: tip La sincronización no registra reproducciones
Las reproducciones las registra de forma continua el [plugin](/docs/plugin/tracking) o el seguimiento integrado, al
margen de las tareas. La sincronización trae el catálogo (títulos, duraciones, géneros, tamaños) y los usuarios. Activa
**Recently Added Sync** si añades títulos a menudo y quieres que sus páginas de biblioteca estén al día en menos de una
hora.
:::

## Lanzar una tarea ahora

::: steps
### Abre las tareas
**Ajustes → Tareas**.

### Haz clic en Ejecutar
Haz clic en **Ejecutar** junto a la tarea. Aparece un mensaje *Tarea iniciada* y el botón se convierte en una etiqueta
**En curso**.

### Sigue la salida
La tarjeta **Salida de las tareas**, al final, muestra en directo lo que hace la tarea, por ejemplo:

```txt
[Full Jellyfin Sync] Task started
[0%] Starting full Jellyfin sync...
[5%] Syncing users...
[15%] Found 4 libraries.
[15%] Syncing library: Movies (movies)...
[92%] Refreshing statistics views...
[100%] Full sync complete in 48213ms.
[Full Jellyfin Sync] Task completed in 48220ms
```

### Comprueba el resultado
Cuando termina, la línea muestra **Última ejecución** con la fecha. Una ejecución fallida aparece en rojo en
[los registros](/docs/administration/logs).
:::

También puedes lanzar una **Full Jellyfin Sync** desde cualquier página con <kbd>Ctrl</kbd> <kbd>K</kbd> →
**Sincronizar**.

::: warning Una tarea cada vez
Jellystics ejecuta una sola tarea a la vez. Una tarea lanzada mientras otra está en curso se omite sin aviso: espera a
que desaparezca la etiqueta **En curso** y vuelve a lanzarla. La etiqueta aparece en todas las tareas mientras una de
ellas se ejecuta.
:::

## Programar una tarea

::: steps
### Activa la programación
Para **Recently Added Sync**, **Backup** y **Jellyfin Playback Reporting Plugin Sync**, activa **Programar**. La **Full
Jellyfin Sync** no tiene interruptor: siempre está programada.

### Escribe la expresión cron
**Expresión cron** admite cinco campos: `minute hour day month weekday` (minuto, hora, día, mes, día de la semana). Las
horas están en la zona horaria del servidor (`TZ`).

| Expresión | Se ejecuta |
|---|---|
| `0 * * * *` | Cada hora, en punto. |
| `*/30 * * * *` | Cada 30 minutos. |
| `0 3 * * *` | Todos los días a las 3:00. |
| `30 2 * * 1` | Todos los lunes a las 2:30. |
| `0 4 1 * *` | El día 1 de cada mes a las 4:00. |

### Guarda
Haz clic en **Guardar**. *Programación guardada* lo confirma, y el programador se recarga al momento.
:::

::: warning Instalación nueva: guarda una vez la sincronización completa
En una instalación totalmente nueva, la **Full Jellyfin Sync** nocturna solo queda programada cuando se ha guardado
algún ajuste de tarea. Abre **Ajustes → Tareas** y haz clic en **Guardar** en la **Full Jellyfin Sync** (el valor por
defecto `0 0 * * *` sirve).
:::

El formulario rechaza una expresión no válida (`Se esperan 5 campos, p. ej. 0 * * * *`). Una expresión que el
programador no puede leer se ignora, y el registro del contenedor indica `invalid cron expression`.

## Importar un archivo de Playback Reporting

**Importar datos de Playback Reporting** acepta un archivo `.tsv` o `.txt` exportado desde el plugin oficial Playback
Reporting de Jellyfin. Cada línea se convierte en una reproducción; las reproducciones ya registradas por otra fuente
se omiten. Consulta [importar Playback Reporting](/docs/integrations/import-playback-reporting).

## Trabajos en segundo plano

Estos trabajos no aparecen en la lista. Siempre se ejecutan:

| Trabajo | Cuándo | Qué hace |
|---|---|---|
| Seguimiento integrado | Cada 5 segundos | Lee las sesiones de Jellyfin, registra las reproducciones terminadas (cuando el plugin no está activo) y envía las sesiones en directo al panel. |
| Sincronización del plugin | Cada 30 segundos | Lee las nuevas reproducciones y eventos del [plugin Jellystics](/docs/plugin/sync). No hace nada sin el plugin. |
| Geolocalización por IP | 2 minutos después del arranque, luego a diario, y tras cada sincronización completa programada | Localiza las nuevas IP remotas cuando hay credenciales de GeoLite. |
| Limpieza de sesiones | A diario | Revoca las sesiones del panel sin usar desde hace 400 días. |

## Siguientes pasos

::: cards
- [Registros](/docs/administration/logs) Averigua por qué falló una tarea.
- [Copia de seguridad y restauración](/docs/administration/backup-restore) Programa tus copias de seguridad.
:::
