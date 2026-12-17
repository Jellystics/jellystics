---
title: Instalar el plugin
description: Instala el plugin Jellystics desde su repositorio de Jellyfin, comprueba que Jellystics lo detecta y actualízalo o desinstálalo más adelante.
---

El plugin se instala en **Jellyfin**, no en Jellystics. No hay nada que configurar del lado de Jellystics: detecta el
plugin por sí solo en menos de 30 segundos y vincula la página **Mis estadísticas**.

::: note Antes de empezar
- Jellyfin **10.11**. El plugin no aparece en el catálogo de las versiones anteriores.
- Una cuenta de administrador de Jellyfin.
- Jellystics ya [instalado y conectado](/docs/getting-started/first-login) a este servidor Jellyfin.
:::

## Instalar desde el repositorio

::: steps
### Añade el repositorio de Jellystics

Un repositorio es una lista de plugins que Jellyfin puede instalar y actualizar. En Jellyfin, abre **Panel de control
→ Complementos → Repositorios** y haz clic en **+**.

| Campo | Valor |
|---|---|
| Nombre del repositorio | `Jellystics` |
| URL del repositorio | `https://raw.githubusercontent.com/Jellystics/jellystics-plugin-playbackreporting/master/manifest.json` |

Guarda. El repositorio aparece en la lista.

::: tip Cópiala desde Jellystics
Mientras el plugin no esté instalado, **Ajustes → Configuración → Plugin Jellystics**, en Jellystics, muestra esta URL
en **URL del repositorio del plugin**, con un botón **Copiar la URL**.
:::

### Instala Jellystics desde el catálogo

Abre la pestaña **Catálogo**. Busca **Jellystics** (usa el campo de búsqueda si la lista es larga), ábrelo y haz clic
en **Instalar**. Jellyfin descarga el plugin y comprueba su suma de verificación.

### Reinicia Jellyfin

El plugin solo se carga al arrancar. Reinicia Jellyfin: **Panel de control → Reiniciar**, o el contenedor:

```bash
docker restart jellyfin
```

### Comprueba el plugin en Jellyfin

Tras el reinicio:

- **Panel de control → Complementos** muestra **Jellystics** como activo;
- el menú del panel de control tiene una entrada **Jellystics** en su sección de servidor: los
  [ajustes del plugin](/docs/plugin/configuration).

El plugin empieza a registrar de inmediato. En su primer arranque también toma una instantánea de tu catálogo, para
poder compararla con las incorporaciones y retiradas posteriores.

### Comprueba el plugin en Jellystics

En menos de 30 segundos, **Ajustes → Configuración → Plugin Jellystics**, en Jellystics, pasa a **Activo**:

![Tarjeta del plugin](shot:settings-plugin "La tarjeta Plugin Jellystics: estado, versión, esquema de API, última sincronización, reproducciones sincronizadas y el vínculo de Mis estadísticas.")

| Línea | Valor esperado |
|---|---|
| Estado | **Activo** |
| Versión | La versión del plugin, por ejemplo `0.2.1.0` |
| Esquema de API | `1 (supported: 1)` |
| Última sincronización | Hace unos segundos |
| Página «Mis estadísticas» | **Activa** |

Si la línea **Página «Mis estadísticas»** no indica **Activa**, consulta
[la dirección de Jellystics](/docs/plugin/configuration#la-direccion-de-jellystics).

### Comprueba Mis estadísticas

Abre Jellyfin en un navegador y haz clic en tu avatar: **Mis estadísticas** es la segunda entrada, después de
**Perfil**. Ábrela. Tus propias cifras aparecen en cuanto hayas visto algo.
:::

## Comprobar desde la línea de comandos

El plugin responde en el servidor Jellyfin bajo `/Jellystics`, con una clave API de Jellyfin. Esta es la llamada que
Jellystics hace cada 30 segundos:

```bash
curl -H 'Authorization: MediaBrowser Token="<your Jellyfin API key>"' \
  http://192.168.1.10:8096/Jellystics/Info
```

```json title="Respuesta (abreviada)"
{
  "pluginVersion": "0.2.1.0",
  "schemaVersion": 1,
  "cursor": 58231,
  "counts": { "plays": 1840, "libraryEvents": 3512, "userDataEvents": 412, "logins": 96 },
  "meLinked": true,
  "meReachable": true
}
```

| Respuesta | Significado |
|---|---|
| JSON como el de arriba | El plugin está instalado y en funcionamiento. |
| `404` | El plugin no está cargado: no está instalado, o Jellyfin no se reinició. |
| `401` | La clave API es incorrecta. |

Toda la API se describe en [API del plugin](/docs/plugin/api).

## Instalación manual

Úsala cuando el servidor Jellyfin no puede acceder a los archivos raw de GitHub, o para instalar una versión concreta.

::: steps
### Descarga la versión

En las [versiones del plugin](https://github.com/Jellystics/jellystics-plugin-playbackreporting/releases), descarga
`Jellyfin.Plugin.Jellystics-v<version>.zip`.

### Copia la DLL

Descomprímelo y copia `Jellyfin.Plugin.Jellystics.dll` en la carpeta de plugins de la configuración de Jellyfin:

```txt
<jellyfin config>/plugins/Jellystics/Jellyfin.Plugin.Jellystics.dll
```

Con la imagen Docker oficial, `<jellyfin config>` es la carpeta montada en `/config`.

### Reinicia Jellyfin

Después, haz las comprobaciones anteriores.
:::

Jellyfin no actualiza un plugin instalado a mano. Añade el repositorio más adelante si quieres recibir
actualizaciones.

## Actualizar el plugin

Cuando se publica una nueva versión, aparece en el repositorio y Jellyfin la ofrece en **Panel de control →
Complementos**. Instálala y reinicia Jellyfin.

- Durante el reinicio, Jellystics registra las reproducciones por sí mismo; vuelve al plugin en cuanto este responde.
- La base de datos del plugin se conserva y se migra automáticamente.
- Comprueba después que la tarjeta en Jellystics vuelve a estar **Activo**.

## Desinstalar el plugin

Quita **Jellystics** de **Panel de control → Complementos** y reinicia Jellyfin.

- Jellystics detecta que el plugin ya no está y registra las reproducciones con su propio seguimiento. Las
  reproducciones ya sincronizadas se quedan en Jellystics.
- **Mis estadísticas** desaparece del menú de Jellyfin.
- La base de datos del plugin se queda en el disco:
  `<jellyfin config>/plugins/Jellyfin.Plugin.Jellystics/jellystics.db`. Bórrala a mano si no piensas volver a
  instalarlo.

## Solución de problemas

| Síntoma | Causa | Solución |
|---|---|---|
| **Jellystics** no está en el catálogo | URL del repositorio mal escrita, o Jellyfin anterior a 10.11. | Revisa la URL carácter a carácter, y la versión de Jellyfin en el **Panel de control**. |
| La instalación falla con un error de suma de verificación | La descarga se alteró o se cortó. | Vuelve a intentarlo; revisa cualquier proxy entre Jellyfin y GitHub. |
| La tarjeta indica **No detectado** | Jellyfin responde `404` en `/Jellystics/Info`. | Reinicia Jellyfin después de instalar. Comprueba que Jellystics usa el mismo servidor Jellyfin en el que instalaste el plugin. |
| La tarjeta indica **Sin sincronizar** | Ninguna sincronización correcta desde hace más de 2 minutos. | Lee el **Último error** en la tarjeta. Causas habituales: Jellyfin reiniciándose, clave API revocada. Mientras tanto, el seguimiento registra las reproducciones. |
| **Esquema de API** marcado como no compatible | El plugin y Jellystics hablan versiones distintas de la API. | Actualiza el más antiguo de los dos. |
| **Mis estadísticas** no aparece en el menú | El navegador guardó en caché la página antigua de Jellyfin. | Recarga sin caché (<kbd>Ctrl</kbd> <kbd>Shift</kbd> <kbd>R</kbd>). |

Más casos en la [página Mis estadísticas](/docs/plugin/my-statistics#solucion-de-problemas).

## Siguientes pasos

::: cards
- [Configurar el plugin](/docs/plugin/configuration) El vínculo con Jellystics, la importación del historial y la purga.
- [Sincronización con Jellystics](/docs/plugin/sync) Lo que ocurre cada 30 segundos.
:::
