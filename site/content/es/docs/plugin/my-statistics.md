---
title: Mis estadísticas
description: La página de estadísticas personales que recibe cada usuario de Jellyfin en el menú de Jellyfin, cómo se transmite de forma segura y cómo solucionarlo cuando no carga.
---

Con el plugin, cada usuario de Jellyfin tiene una entrada **Mis estadísticas** en el menú de su avatar, la segunda
después de **Perfil**. Abre una página en el servidor Jellyfin que solo muestra sus propias cifras. Los usuarios no
necesitan una cuenta de Jellystics, y Jellystics no tiene por qué estar expuesto a Internet.

![Mis estadísticas](shot:me "Mis estadísticas, abierta desde el menú del avatar de Jellyfin: las cifras clave, los gráficos y el historial del propio usuario.")

## Qué ven los usuarios

| Sección | Contenido |
|---|---|
| Encabezado | *Espectador desde* la primera reproducción registrada, un selector de periodo y **Volver a Jellyfin**. |
| **Cifras clave** | Tiempo de visionado, vistas, clics, vistas terminadas, finalización media y la racha actual de días (con el récord), comparados con el periodo anterior. |
| Por día | Tiempo de visionado, vistas o clics por día (por semana en los periodos largos). |
| **Contenidos favoritos** | Los títulos más vistos, filtrados por películas, series o música. |
| **Por tipo de medio** | Tiempo de visionado, vistas y vistas terminadas por tipo, y el modo de reproducción. |
| **Cuándo ves** | Vistas por día de la semana y hora, con la franja más activa. |
| **Todas tus reproducciones** | Un punto por reproducción: cuándo empezó y cuánto se vio. |
| **Dispositivos** y **Aplicaciones** | Dónde ven; clics, vistas, transcodificación y falsos inicios por aplicación. |
| **Historial** | Todas las reproducciones del periodo. |

Periodos: **7 días**, **30 días**, **90 días**, **1 año**, **Desde el principio**. La página sigue el idioma de
Jellyfin del usuario (inglés, francés o español) y su tema, y funciona en teléfonos.

![Mis estadísticas en un teléfono](shot:me-mobile "La misma página en un teléfono.")

## Activarla

No hay nada que activar: funciona en cuanto se cumplen estas tres condiciones.

::: steps
### El plugin está instalado y activo

**Ajustes → Configuración → Plugin Jellystics**, en Jellystics, indica **Activo**. Consulta
[instalar el plugin](/docs/plugin/install).

### Jellyfin llega a Jellystics

La línea **Página «Mis estadísticas»** de la misma tarjeta indica **Activa**, y la página del plugin en Jellyfin indica
*Linked to … · reachable*. Si no es así, define la
[dirección de Jellystics](/docs/plugin/configuration#la-direccion-de-jellystics).

### Jellystics conoce al usuario

Los usuarios se copian con la **Full Jellyfin Sync**. Un usuario nuevo de Jellyfin ve *Tus estadísticas están en
camino* hasta la siguiente sincronización completa. Lánzala a mano en **Ajustes → Tareas** si no quieres esperar a la
noche.
:::

El panel también debe estar activado: con `DISABLE_DASHBOARD=true`, Jellystics no sirve la página.

## Cómo funciona

```txt title="La transmisión"
Navegador ──► Jellyfin /Jellystics/Me/…      ──► Jellystics /me/…        página y recursos
Navegador ──► Jellyfin /Jellystics/Me/api/…  ──► Jellystics /api/me/…    estadísticas, con el secreto
```

1. El plugin añade un pequeño script (`/Jellystics/Me/client.js`) a la interfaz web de Jellyfin. Este añade la entrada
   del menú, con el texto en el idioma de la página.
2. El navegador **solo habla con Jellyfin**. Las peticiones de estadísticas requieren que el usuario haya iniciado
   sesión en Jellyfin.
3. El plugin las reenvía a Jellystics con dos cabeceras: `X-Jellystics-Secret`, el
   [secreto compartido](/docs/plugin/configuration#el-secreto-compartido), y `X-Jellystics-User`, el id del usuario tomado
   de la sesión de Jellyfin, nunca del navegador.
4. Jellystics solo responde con el secreto correcto y para un usuario que conoce. Por tanto, un usuario solo puede leer
   sus propios datos.

Por eso solo Jellyfin tiene que llegar a Jellystics: los navegadores de tus usuarios nunca lo hacen.

## Solución de problemas

| La página indica | Causa | Solución |
|---|---|---|
| Estadísticas no disponibles: *Jellystics aún no está vinculado a este servidor Jellyfin* | Jellystics no se ha vinculado. | Comprueba que la tarjeta del plugin en Jellystics está **Activo**; espera 30 segundos. |
| Estadísticas no disponibles: *Jellyfin no puede contactar con Jellystics* | La dirección enviada al plugin no es accesible desde Jellyfin. | Define `JELLYSTICS_PUBLIC_URL` o la URL forzada: [la dirección de Jellystics](/docs/plugin/configuration#la-direccion-de-jellystics). |
| Estadísticas no disponibles: *Jellystics se está reconectando* | El secreto fue rechazado; Jellystics vuelve a vincularse. | Espera un minuto. Si sigue ocurriendo, comprueba que solo una instancia de Jellystics apunta a este Jellyfin. |
| Tus estadísticas están en camino | Jellystics aún no conoce a este usuario. | Lanza **Full Jellyfin Sync** en **Ajustes → Tareas**. |
| Inicia sesión en Jellyfin | No hay sesión de Jellyfin en este navegador, o ha caducado. | Inicia sesión en Jellyfin y vuelve a abrir la página. |
| Falta la entrada del menú | El navegador guardó en caché la página de Jellyfin de antes del plugin. | Recarga sin caché (<kbd>Ctrl</kbd> <kbd>Shift</kbd> <kbd>R</kbd>); comprueba que el plugin está activado. |
| Nada visto en este periodo | El usuario no tiene ninguna reproducción en el periodo. | Elige **Desde el principio**. |

::: note Aplicaciones de Jellyfin
La entrada se añade a la interfaz web de Jellyfin. Las aplicaciones que la usan (en un navegador, o aplicaciones
basadas en la interfaz web) la muestran; las aplicaciones nativas con su propia interfaz pueden no mostrarla.
:::

## Seguridad

La página y sus scripts vienen de Jellystics, pero se ejecutan en el origen de Jellyfin, donde podrían usar la sesión
de Jellyfin del usuario conectado. Por tanto, Jellyfin confía en la instancia de Jellystics a la que está vinculado
tanto como en su propio cliente web. Ejecuta Jellystics en una red de confianza (red local o red Docker), o dale una
dirección `https://`.

Lo que hace el plugin para limitar el riesgo:

- solo transmite la página, sus recursos, sus archivos de traducción y las imágenes de la raíz, cada uno con un tipo
  de contenido permitido;
- aplica a la página una Content-Security-Policy estricta (`script-src 'self'`, `connect-src 'self'`,
  `frame-ancestors 'self'`), `X-Content-Type-Options: nosniff` y `Referrer-Policy: same-origin`;
- no sigue redirecciones, y aplica un tiempo de espera de 15 segundos y un límite de tamaño de 10 MB;
- las estadísticas nunca se guardan en caché (`Cache-Control: private, no-store`);
- los parámetros de consulta como `userId` o `api_key` se eliminan antes del reenvío;
- el secreto solo existe en la configuración del plugin y su API nunca lo devuelve.

## Siguientes pasos

::: cards
- [Configurar el plugin](/docs/plugin/configuration) Dirección, secreto, URL forzada.
- [API del plugin](/docs/plugin/api) Las rutas de transmisión y sus errores.
:::
