---
title: Configurar el plugin
description: La página de ajustes del plugin en Jellyfin, la dirección que usa Jellyfin para llegar a Jellystics, el secreto compartido, la importación del historial y la purga.
---

El plugin funciona sin ningún ajuste: instálalo, reinicia Jellyfin y Jellystics se vincula solo. Esta página explica
lo que puedes cambiar, y el único ajuste que a menudo requiere atención: **la dirección con la que Jellyfin llega a
Jellystics**.

Hay dos sitios donde mirar:

| Dónde | Qué encuentras |
|---|---|
| **Jellyfin → Panel de control → Complementos → Jellystics** (o **Jellystics** en la sección de servidor del menú del panel de control) | La página propia del plugin: estado, vínculo con Jellystics, URL forzada, importación del historial, purga. |
| **Jellystics → Ajustes → Configuración → Plugin Jellystics** | Lo que ve Jellystics: estado de la sincronización, versión, estado del vínculo, la dirección enviada al plugin, envío del historial y resincronización. |

## La página de ajustes del plugin

La página de Jellyfin tiene cuatro bloques.

### Estado (Status)

Lo que contiene el plugin en este momento:

```txt
Version 0.2.1.0
1 840 plays, 3 512 library events, 412 marks, 96 logins
First play 2024-03-02
Sync cursor 58 231
```

El **cursor de sincronización** (*Sync cursor*) es un número de versión que crece con cada escritura. Jellystics lo usa
para pedir «todo lo nuevo desde la última vez» (consulta [sincronización](/docs/plugin/sync)).

### Página My statistics

Muestra si Jellystics se ha vinculado al plugin y si Jellyfin puede llegar a él.

| Mensaje | Significado | Qué hacer |
|---|---|---|
| Not linked | Jellystics aún no ha enviado su dirección. | Espera 30 s. Comprueba que la tarjeta del plugin en Jellystics está **Activo**. |
| Linked to `<url>` · reachable | Todo funciona. | – |
| UNREACHABLE from Jellyfin | Jellyfin no puede abrir esa dirección. | Corrige la dirección: consulta [más abajo](#la-direccion-de-jellystics). |
| Jellystics rejected the shared secret | El secreto guardado en el plugin no es el que espera Jellystics. | Jellystics vuelve a vincularse en pocos minutos. Si persiste, comprueba que solo un Jellystics apunta a este Jellyfin. |

El campo **Jellystics URL override** (URL forzada de Jellystics) está en este bloque; consulta
[más abajo](#opcion-2-la-url-forzada-en-el-plugin).

### Importar el historial (Import history)

Importa el historial del plugin oficial **Playback Reporting** en el plugin Jellystics.

| Campo | Valor |
|---|---|
| Path of playback_reporting.db | Déjalo vacío para usar `<jellyfin data>/playback_reporting.db`, o indica la ruta de una copia. |

**Import history** guarda la ruta e importa en segundo plano. La línea de estado muestra
`read / imported / skipped / repaired` (leídas / importadas / omitidas / reparadas).

Qué hace la importación:

- abre el archivo en **solo lectura**, 500 filas cada vez: Playback Reporting nunca se modifica;
- da a cada fila un id estable (`pbr-<rowid>`): volver a lanzar la importación nunca duplica nada;
- fija el inicio en la hora registrada menos 20 segundos (Playback Reporting registra una reproducción tras sus 20
  primeros segundos), en la zona horaria del servidor;
- repara las duraciones imposibles: negativa → 0, más de 1,5 × la duración del título → la duración del título, más de
  12 h cuando se desconoce la duración → 12 h. Las filas reparadas se marcan y se cuentan en **Calidad de los datos**;
- omite las filas que se solapan con una reproducción que el propio plugin registró;
- completa la serie, la temporada, el álbum, la duración y la biblioteca a partir de la biblioteca actual de Jellyfin
  cuando el elemento sigue existiendo.

Las reproducciones importadas llegan a Jellystics mediante la sincronización normal. Compáralo con los demás métodos de
importación en [Importar Playback Reporting](/docs/integrations/import-playback-reporting).

### Purgar las reproducciones anteriores a (Purge plays before)

Borra definitivamente las reproducciones **cerradas** que empezaron antes de la fecha elegida (medianoche en la zona
horaria de tu navegador).

::: danger La purga solo afecta al plugin
Las reproducciones ya sincronizadas con Jellystics **no** se borran allí. Volver a lanzar la importación de Playback
Reporting restaura las filas purgadas que venían de ella. Úsala para reducir la base de datos del plugin, no para
limpiar tus estadísticas.
:::

## La dirección de Jellystics

Jellystics envía al plugin su dirección y un secreto, para que el plugin pueda transmitir la página **Mis
estadísticas**. El plugin llama a esa dirección **desde el servidor Jellyfin**. Por tanto, debe ser accesible desde
Jellyfin, y no siempre es la dirección que escribes en tu navegador.

Por defecto, Jellystics la deduce: `http://<IP de Jellystics en la conexión con Jellyfin>:<PORT>`. Puedes ver el
resultado en Jellystics, **Ajustes → Configuración → Plugin Jellystics → Dirección enviada al plugin**, seguido de
*detectada automáticamente* o *JELLYSTICS_PUBLIC_URL*.

| Tu instalación | ¿Funciona la deducción? | Dirección que usar |
|---|---|---|
| Los dos contenedores en la misma red Docker | Normalmente sí, pero la IP del contenedor cambia cuando se vuelve a crear | `http://jellystics:3000` (nombre del contenedor) |
| Jellyfin instalado directamente en el host Docker | A menudo | `http://<IP de red local del host>:3000` |
| Jellyfin en otra máquina | **No**: la deducción es una IP interna de Docker | `http://<IP de red local del host de Jellystics>:<puerto publicado>` |
| Jellystics solo detrás de un proxy inverso | Depende | Su URL `https://`, si Jellyfin puede resolverla y alcanzarla |

### Opción 1: JELLYSTICS_PUBLIC_URL (recomendada)

Define la dirección en el archivo compose de Jellystics, para que sea la misma para cualquier plugin y sobreviva a una
reinstalación:

```yaml title="docker-compose.yml (servicio jellystics)"
    environment:
      # …
      JELLYSTICS_PUBLIC_URL: http://jellystics:3000
```

```bash
docker compose up -d
```

En menos de un minuto, **Dirección enviada al plugin** muestra el nuevo valor con *JELLYSTICS_PUBLIC_URL*, y la
página del plugin en Jellyfin indica *Linked to … · reachable*.

### Opción 2: la URL forzada en el plugin

En la página del plugin en Jellyfin, rellena **Jellystics URL override** y guarda. Tiene prioridad sobre la dirección
enviada por Jellystics. Déjalo vacío para volver a usar la dirección enviada.

El valor debe ser una URL absoluta `http://` o `https://`, sin parámetros de consulta, fragmento ni credenciales, por
ejemplo `http://192.168.1.20:3000`.

### Comprobar que Jellyfin llega a Jellystics

Desde el contenedor de Jellyfin (si su imagen incluye `curl`):

```bash
docker exec jellyfin curl -s http://jellystics:3000/api/me/health
```

| Respuesta | Significado |
|---|---|
| `{"error":"invalid secret"}` | **Bien**: Jellystics respondió; solo rechaza la petición porque la prueba no envía ningún secreto. |
| `Could not resolve host` | El nombre es desconocido: los contenedores no comparten una red Docker. |
| `Connection refused` o un tiempo de espera agotado | IP o puerto incorrectos, o un cortafuegos entre los dos. |

::: warning Dos Jellystics, un Jellyfin
Cada instancia de Jellystics genera su propio secreto. Si dos instancias (por ejemplo, una de pruebas) están conectadas
al mismo Jellyfin, se sustituyen el secreto mutuamente sin parar, y **Mis estadísticas** no deja de reconectarse.
Conecta una sola instancia a un mismo servidor Jellyfin.
:::

## El secreto compartido

- Jellystics lo genera una vez (32 bytes aleatorios) y lo guarda en su base de datos.
- Lo envía al plugin junto con su dirección (`POST /Jellystics/Link`), y de nuevo cada vez que el plugin indica otro
  secreto, otra dirección o ningún vínculo.
- El plugin solo lo guarda en su configuración XML y nunca lo devuelve: su API solo muestra una huella (los 16
  primeros caracteres hexadecimales de su SHA-256), que Jellystics compara con la suya.
- El plugin lo añade a cada petición de **Mis estadísticas** que transmite; Jellystics rechaza cualquier petición sin
  él.

Nunca tienes que escribirlo en ningún sitio.

## La tarjeta del plugin en Jellystics

**Ajustes → Configuración → Plugin Jellystics**:

| Elemento | Significado |
|---|---|
| **Activo** / **Sin sincronizar** / **No detectado** | En buen estado (respondió hace menos de 2 minutos) / ninguna sincronización correcta desde hace 2 minutos, el seguimiento registra las reproducciones / el plugin no está instalado. |
| Versión, Esquema de API | La versión del plugin y la API que habla, junto a la que admite Jellystics. |
| Última sincronización, Reproducciones sincronizadas | Cuándo leyó Jellystics el plugin por última vez, y cuántas reproducciones del plugin contiene. |
| Último error | El último error de sincronización, si lo hay. |
| Página «Mis estadísticas» | **Activa**, **Jellystics inaccesible desde Jellyfin**, **Reconectando** o **Aún no vinculada**, con la **Dirección enviada al plugin**. |
| **Guardar el historial en el plugin** | Copia en el plugin las reproducciones que Jellystics registró por sí mismo: [detalles](/docs/plugin/sync#guardar-el-historial-en-el-plugin). |
| **Resincronizar desde el plugin** | Vuelve a leer todo lo que registró el plugin: [detalles](/docs/plugin/sync#resincronizar-desde-el-plugin). |

![Tarjeta del plugin](shot:settings-plugin "La tarjeta del plugin en Jellystics, con el vínculo de Mis estadísticas y las acciones sobre el historial.")

## Siguientes pasos

::: cards
- [Cómo se miden las reproducciones](/docs/plugin/tracking) Las reglas del plugin.
- [Mis estadísticas](/docs/plugin/my-statistics) Lo que ven los usuarios y cómo funciona la transmisión.
:::
