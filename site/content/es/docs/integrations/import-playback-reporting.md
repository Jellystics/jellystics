---
title: Importar Playback Reporting
description: Trae a Jellystics el historial del plugin oficial Playback Reporting de Jellyfin, con el método que se adapta a tu instalación.
---

Si usabas el plugin oficial **Playback Reporting** antes de Jellystics, tus reproducciones pasadas están en su base de
datos. Puedes importarlas para que tus estadísticas empiecen hace años y no hoy. Las importaciones nunca crean
duplicados: una reproducción ya registrada por otra fuente se omite.

## Elegir un método

| Método | Úsalo cuando | Dónde |
|---|---|---|
| **1. A través del plugin Jellystics** (recomendado) | El plugin Jellystics está instalado. | Jellyfin: ajustes del plugin → **Import history** |
| **2. Tarea programada** | Playback Reporting sigue instalado y **no** usas el plugin Jellystics. | Jellystics: **Ajustes → Tareas** |
| **3. Subida de archivo** | Solo tienes un archivo de exportación (TSV o TXT), por ejemplo de un servidor antiguo. | Jellystics: **Ajustes → Tareas → Importar datos de Playback Reporting** |

Usa **un solo** método. En cuanto se detecta el plugin Jellystics, la tarea programada (método 2) no hace nada, para
no importar dos veces el mismo historial.

## 1. A través del plugin Jellystics

El plugin lee directamente el archivo de base de datos de Playback Reporting, repara lo que haya que reparar y guarda el
resultado en su propia base de datos. Después, Jellystics lo recibe con la sincronización normal.

::: steps
### Abre los ajustes del plugin

En Jellyfin, abre **Panel de control → Complementos → Jellystics** (o **Jellystics** en el menú del panel de control).

### Comprueba la ruta

En **Import history**, deja **Path of playback_reporting.db** vacío para usar el archivo del servidor actual
(`<jellyfin data>/playback_reporting.db`), o introduce la ruta de una copia, por ejemplo de un servidor antiguo.

### Lanza la importación

Haz clic en **Import history**. La importación se ejecuta en segundo plano; la línea de estado muestra
`read / imported / skipped / repaired` (leídas / importadas / omitidas / reparadas).

### Comprueba el resultado en Jellystics

En menos de un minuto, las reproducciones llegan a Jellystics. **Ajustes → Configuración → Calidad de los datos** las
cuenta en **Importaciones Playback Reporting**, con el número de duraciones reparadas.
:::

Qué hace:

- abre el archivo en **solo lectura**: Playback Reporting no se modifica y puede seguir instalado;
- da a cada fila un id estable: volver a lanzar la importación nunca duplica nada;
- fija el inicio en la hora registrada menos 20 segundos (Playback Reporting registra una reproducción tras sus 20
  primeros segundos);
- repara las duraciones imposibles: negativa → 0, más de 1,5 × la duración del título → la duración del título, más de
  12 h cuando se desconoce la duración → 12 h;
- omite las filas que se solapan con una reproducción que el propio plugin registró;
- completa la serie, la temporada, el álbum, la duración y la biblioteca a partir de la biblioteca actual cuando el
  elemento sigue existiendo.

## 2. Tarea programada

Jellystics pide sus filas al plugin Playback Reporting a través de la API de Jellyfin, con la clave que ya usa.

::: steps
### Comprueba que Playback Reporting está instalado

Debe estar instalado y activo en el servidor Jellyfin al que está conectado Jellystics.

### Ejecuta la tarea

En Jellystics, abre **Ajustes → Tareas** y haz clic en **Ejecutar** en **Jellyfin Playback Reporting Plugin Sync**.
Sigue la **Salida de las tareas**: indica *PlaybackReporting plugin detected*, el número de filas devueltas y después
*PlaybackReporting plugin sync complete*.

### Prográmala (opcional)

Para seguir importando mientras sigas usando Playback Reporting, activa **Programar** (por defecto `0 4 * * *`, cada
noche a las 4:00) y haz clic en **Guardar**.
:::

Conviene saber:

- Cada ejecución lee solo las filas nuevas, más los 2 últimos días (Playback Reporting sigue actualizando la duración de
  las filas recientes).
- Las reproducciones de menos de un día las importa una ejecución posterior, cuando su duración es definitiva.
- Se omiten las filas ya registradas por el seguimiento de Jellystics o que se están reproduciendo en ese momento.
  También se reconoce un desfase de una zona horaria completa (`TZ` ausente o incorrecta).
- Solo se importan películas, episodios y pistas de música.

| La salida de la tarea indica | Significado |
|---|---|
| *Jellystics plugin detected: skipping…* | Usa el método 1 en su lugar. |
| *PlaybackReporting plugin not detected. Skipping.* | Playback Reporting no está instalado en este servidor. |

## 3. Subida de archivo

Úsala para un archivo de exportación de Playback Reporting: texto separado por tabuladores, una reproducción por línea.

::: steps
### Consigue el archivo

Exporta los datos desde Playback Reporting, o toma un archivo que guardaste antes. Jellystics espera al menos 9
columnas separadas por tabuladores en cada línea, en el orden de Playback Reporting: fecha, id de usuario, id de
elemento, tipo de elemento, nombre del elemento, método de reproducción, cliente, dispositivo y duración en segundos.
Una primera línea que contenga `DateCreated` se trata como encabezado y se omite.

### Súbelo

En Jellystics, abre **Ajustes → Tareas**. En **Importar datos de Playback Reporting**, haz clic en **Elegir un
archivo**, selecciona el archivo `.tsv` o `.txt` y haz clic en **Importar**.

### Lee el resultado

Un mensaje indica *N entradas importadas*. Las reproducciones ya registradas por otra fuente (seguimiento, plugin,
otras importaciones) no se cuentan.
:::

- Las duraciones negativas pasan a 0, y las excesivas se limitan a la duración del medio.
- Las líneas con menos de 9 columnas se ignoran.
- Volver a subir el mismo archivo no duplica nada.

## Después de la importación

- **Calidad de los datos**, en **Ajustes → Configuración**, muestra la parte del historial que viene de Playback
  Reporting. Estas reproducciones no tienen pausas, saltos ni posición de parada: su finalización y su estado
  «terminado» se estiman.
- Las reproducciones importadas cuentan en todas las estadísticas, como las demás.
- Con el plugin Jellystics instalado, puedes copiar en el plugin todo lo que contiene Jellystics, importaciones
  incluidas: [guardar el historial en el plugin](/docs/plugin/sync#guardar-el-historial-en-el-plugin).

## Siguientes pasos

::: cards
- [Instalar el plugin](/docs/plugin/install) La forma recomendada de importar y registrar.
- [Tareas](/docs/administration/tasks) Programaciones y salida de las tareas.
:::
