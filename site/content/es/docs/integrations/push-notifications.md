---
title: Notificaciones push
description: Recibe una notificación en el teléfono cuando alguien inicia o detiene una película o un episodio, con Jellystics instalado como aplicación.
---

Jellystics puede avisar a tu teléfono cuando alguien inicia o detiene una película o un episodio en tu servidor
Jellyfin. Usa Web Push estándar: sin aplicación adicional y sin cuenta en un servicio de terceros. La notificación
procede de Jellystics instalado en tu pantalla de inicio.

![Ajustes de notificaciones](shot:settings-notifications "Ajustes → Notificaciones en la aplicación instalada: activa las notificaciones en este dispositivo y envía una prueba.")

## Qué recibes

| Cuándo | Título | Texto |
|---|---|---|
| Empieza una película | *Alice está viendo* | *Inception (2010)* |
| Empieza un episodio | *Alice está viendo* | *Severance · S02E05 – Trojan's Horse* |
| Se detiene una reproducción | *Alice ha parado* | El título y, después, el tiempo visto y hasta dónde llegó: *1 h 52 (94 %)* |

- La parada **sustituye** a la notificación de inicio de la misma reproducción, así que no se acumulan dos mensajes por
  reproducción.
- Al tocar una notificación se abre la página **En directo**.
- Solo **películas y episodios**: ni música ni tráileres.
- **Nunca recibes avisos de tus propias reproducciones**, y los usuarios y bibliotecas no seguidos no envían nada.
- Las notificaciones se redactan en el idioma que tenía la aplicación cuando las activaste (inglés, francés o
  español).

## Requisitos

| Requisito | Por qué |
|---|---|
| Jellystics servido por **HTTPS** | Los navegadores solo permiten aplicaciones instaladas y push en orígenes seguros. Usa un [proxy inverso](/docs/administration/reverse-proxy) con un certificado. |
| Jellystics **instalado** en la pantalla de inicio y abierto desde su icono | Los ajustes solo ofrecen las notificaciones en la aplicación instalada. |
| Un teléfono compatible con Web Push | En iPhone y iPad, iOS o iPadOS **16.4** o posterior. Android con Chrome, Firefox o Edge. |
| Acceso saliente a Internet desde el contenedor de Jellystics | Las notificaciones pasan por el servicio push del navegador del teléfono (Apple, Google o Mozilla). |
| Una cuenta de administrador de Jellyfin | Como el resto del panel. |

## Activarlas

::: steps
### Abre Jellystics en tu teléfono

Abre la dirección HTTPS de Jellystics en **Safari** en iPhone, o en **Chrome** en Android, e inicia sesión.

### Instálalo en la pantalla de inicio

::: tabs
@tab iPhone y iPad
Toca **Compartir**, luego **Añadir a pantalla de inicio** y después **Añadir**.
@tab Android
Abre el menú del navegador (⋮) y elige **Instalar aplicación** o **Añadir a pantalla de inicio**.
:::

### Ábrelo desde su icono

Cierra el navegador y abre **Jellystics** desde el nuevo icono. Se abre sin la barra de direcciones del navegador: esa
es la aplicación instalada. Vuelve a iniciar sesión si se te pide.

### Activa las notificaciones

Ve a **Ajustes → Notificaciones** y activa **Activar las notificaciones en este dispositivo**. El teléfono pide
permiso: toca **Permitir**.

### Envía una prueba

Toca **Enviar una notificación de prueba**. En pocos segundos el teléfono muestra *Las notificaciones de reproducción
están activadas en este dispositivo.* y la aplicación indica *Notificación de prueba enviada.*
:::

Repite la operación en cada dispositivo que quieras avisar. Cada administrador puede activar las notificaciones en sus
propios dispositivos.

## Mensajes que puedes ver

| Mensaje en Ajustes → Notificaciones | Causa | Solución |
|---|---|---|
| *Las notificaciones solo funcionan en la aplicación instalada…* | Jellystics está abierto en una pestaña del navegador. | Instálalo en la pantalla de inicio y ábrelo desde su icono. |
| *Este dispositivo no admite notificaciones push…* | iOS antiguo, o un navegador sin Web Push. | Actualiza iOS a la 16.4 o posterior, o usa un navegador compatible. |
| *Las notificaciones están bloqueadas para Jellystics…* | El permiso se denegó una vez. | Permite las notificaciones de Jellystics en los ajustes del teléfono y vuelve a activar el interruptor. |
| *Ningún dispositivo suscrito recibió la notificación.* | La prueba no llegó a ningún dispositivo. | Desactiva y vuelve a activar el interruptor; comprueba el acceso saliente a Internet desde el contenedor. |

## Conviene saber

- **Cerrar sesión** en Jellystics elimina la suscripción a notificaciones de ese dispositivo. Volver a iniciar sesión en
  la aplicación instalada la renueva si el permiso sigue concedido.
- Las notificaciones las envía el vigilante de sesiones propio de Jellystics, cada 5 segundos, esté o no instalado el
  plugin. Un inicio se notifica en unos 5 segundos.
- El servicio push descarta las notificaciones de más de 10 minutos: si el teléfono estuvo sin conexión un tiempo, no
  recibes una ráfaga de mensajes antiguos.
- Las claves de firma (VAPID) las genera Jellystics en el primer uso y las guarda en su base de datos. Si reinicias la
  base de datos, desactiva y vuelve a activar las notificaciones en cada dispositivo.

## Siguientes pasos

::: cards
- [Proxy inverso](/docs/administration/reverse-proxy) Sirve Jellystics por HTTPS.
- [La página En directo](/docs/dashboard/live) Lo que se abre al tocar una notificación.
- [Webhooks](/docs/integrations/webhooks) Avisos de tareas y copias de seguridad en Discord.
:::
