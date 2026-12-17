---
title: En directo
description: Lo que se reproduce ahora mismo en tu servidor Jellyfin, cómo se entrega cada flujo y la actividad del día.
---

La página En directo responde a **«¿quién ve qué ahora mismo y el servidor da abasto?»**. Se actualiza sola: Jellystics
lee las sesiones de Jellyfin cada 5 segundos y las envía a la página por un WebSocket. No hay nada que recargar.

![Página En directo](shot:live "Tres personas viendo algo: un direct play, un direct stream y una transcodificación.")

El selector de periodo está oculto: esta página siempre trata del momento actual y del día de hoy.

## Los cuatro indicadores

| Indicador | Significado |
|---|---|
| **En reproducción** | Número de reproducciones activas. |
| **Transcodificaciones** | Reproducciones que el servidor está recodificando. La nota de debajo indica cuántas usan **aceleración por hardware** (una GPU, Quick Sync, VAAPI…). |
| **Tasa de salida** | Suma de las tasas de bits de los flujos activos, en Mb/s: lo que tu conexión de subida debe soportar ahora mismo. Para una transcodificación es la tasa de bits de salida; en los demás casos, la del archivo. |
| **Pico del día** | El mayor número de reproducciones simultáneas de hoy, y a qué hora. |

## Una tarjeta por reproducción

Cada tarjeta muestra el póster, el título (con *T2 · E4* para un episodio), el usuario, el dispositivo y la aplicación,
la etiqueta del método de reproducción (**Directo**, **Directo stream**, **Transcodificación**), una etiqueta **En
pausa** cuando está en pausa, y la barra de progreso. Haz clic en el título o en el usuario para abrir su página.

::: tip Detectar un cliente con dificultades
Una tarjeta **Transcodificación** en un televisor que debería reproducirlo todo directamente suele indicar un formato
de subtítulos que el televisor no puede mostrar (el servidor lo incrusta en la imagen) o un códec de audio que no
admite. La [página Reproducción](/docs/dashboard/playback) enumera los motivos que indica Jellyfin.
:::

## Tasa de salida en directo

Una línea por flujo activo, primero el más pesado, con su método de reproducción y su tasa de bits. Sirve para
encontrar el remux 4K que satura una conexión remota.

## Reproducciones simultáneas

La actividad del día en franjas de 15 minutos: cada barra es el mayor número de reproducciones en curso al mismo tiempo
en esa franja. La barra más alta aparece resaltada. El gráfico empieza en la primera hora con actividad (a las 8:00 como
muy tarde).

## Cronología del día

Una fila por persona y una barra por reproducción, de principio a fin. Las barras superpuestas muestran cuándo hubo
flujos al mismo tiempo. Las reproducciones aún en curso se extienden hasta ahora.

Los dos gráficos se actualizan cada minuto y tienen un botón **CSV**.

## ¿No aparece nada?

- **Nada en reproducción** con *Las sesiones aparecen aquí en cuanto empieza una reproducción*: nadie está
  reproduciendo, o Jellystics no llega a Jellyfin. Inicia un vídeo y espera 5 segundos.
- Si los indicadores se quedan en **—**, la página no llega a Jellystics. Si las tarjetas nunca se actualizan mientras
  el resto del panel funciona, probablemente tu proxy inverso bloquea los WebSockets: consulta
  [proxy inverso](/docs/administration/reverse-proxy).

## Qué se registra

La página En directo muestra todas las sesiones que Jellyfin indica como en reproducción. Lo que entra en el historial
se registra por separado: lo hace el [plugin Jellystics](/docs/plugin/tracking) cuando está instalado y, si no, el
seguimiento integrado (que escribe una reproducción cuando termina). Solo se registran películas, episodios y pistas de
música: un tráiler o un extra puede aparecer aquí, pero nunca en las estadísticas.

## Siguientes pasos

::: cards
- [Historial](/docs/dashboard/history) Cada reproducción terminada, con filtros y exportación CSV.
- [Notificaciones push](/docs/integrations/push-notifications) Recibe una notificación en el teléfono cuando empieza una reproducción.
:::
