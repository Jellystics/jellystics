---
title: Instalar el plugin
description: Añade el plugin Jellystics a Jellyfin en cinco minutos para tener estadísticas exactas y una página Mis estadísticas para cada usuario.
---

El plugin es opcional, pero recomendable. Registra las reproducciones desde dentro de Jellyfin, de modo que las cifras
son exactas y no se pierde nada mientras Jellystics se reinicia. También ofrece a cada usuario de Jellyfin una página
**Mis estadísticas**. Lee [por qué existe el plugin](/docs/plugin/overview) para ver la comparación completa.

Esta página es el camino corto. La [guía de instalación completa](/docs/plugin/install) cubre la instalación manual,
las actualizaciones y la desinstalación.

::: note Requisitos
Jellyfin **10.11** y una cuenta de administrador de Jellyfin. Jellystics ya debe estar conectado a Jellyfin.
:::

::: steps
### Copia la URL del repositorio

Jellyfin instala los plugins desde repositorios. Añade el de Jellystics:

```txt
https://raw.githubusercontent.com/Jellystics/jellystics-plugin-playbackreporting/master/manifest.json
```

La misma URL aparece, con un botón para copiarla, en Jellystics: **Ajustes → Configuración → Plugin Jellystics**,
mientras el plugin no se detecte.

### Añade el repositorio en Jellyfin

En Jellyfin, abre **Panel de control → Complementos → Repositorios**, haz clic en **+**, ponle un nombre
(`Jellystics`) y pega la URL. Guarda.

### Instala el plugin

Abre la pestaña **Catálogo**, busca **Jellystics** y haz clic en **Instalar**.

### Reinicia Jellyfin

Jellyfin solo carga los plugins nuevos al arrancar. Reinícialo desde **Panel de control → Reiniciar**, o reinicia su
contenedor:

```bash
docker restart jellyfin
```

Tras el reinicio, **Jellystics** aparece en **Panel de control → Complementos**.

### Compruébalo en Jellystics

Espera hasta 30 segundos y abre **Ajustes → Configuración** en Jellystics. La tarjeta **Plugin Jellystics** pasa a
**Activo** y muestra la versión del plugin y la última sincronización.

![Tarjeta del plugin](shot:settings-plugin "La tarjeta del plugin cuando todo funciona: Activo, última sincronización hace unos segundos y la página Mis estadísticas Activa.")

### Comprueba Mis estadísticas

En la misma tarjeta, la línea **Página «Mis estadísticas»** debe indicar **Activa**. En Jellyfin, abre el menú de tu
avatar: **Mis estadísticas** es la segunda entrada.

Si indica **Jellystics inaccesible desde Jellyfin**, Jellyfin no llega a la dirección que aparece en **Dirección
enviada al plugin**. Define `JELLYSTICS_PUBLIC_URL` con una dirección que Jellyfin pueda alcanzar y vuelve a crear el
contenedor, como se explica en la [configuración del plugin](/docs/plugin/configuration#la-direccion-de-jellystics).
:::

A partir de ahora, el plugin registra las reproducciones. Si deja de responder, Jellystics las registra por sí mismo
hasta que vuelva.

## Opcional: llevar tu historial al plugin

- Si usabas el plugin oficial **Playback Reporting**, el plugin Jellystics puede importar su historial:
  [importar el historial](/docs/plugin/configuration#importar-el-historial-import-history).
- Jellystics puede copiar en la base de datos del plugin las reproducciones que registró antes del plugin, para que el
  plugin contenga el historial completo:
  [guardar el historial en el plugin](/docs/plugin/sync#guardar-el-historial-en-el-plugin).

## Siguientes pasos

::: cards
- [Primeros pasos](/docs/getting-started/first-steps) Sincroniza, programa las tareas y comprueba los datos.
- [Cómo mide el plugin las reproducciones](/docs/plugin/tracking) Las reglas exactas.
- [Mis estadísticas](/docs/plugin/my-statistics) Lo que ven tus usuarios.
:::
