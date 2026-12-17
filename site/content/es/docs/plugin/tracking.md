---
title: Cómo se miden las reproducciones
description: Las reglas exactas que usa el plugin para convertir los eventos de reproducción de Jellyfin en reproducciones, tiempo de reproducción, pausas, saltos y tiempo saltado.
---

El plugin convierte los eventos de reproducción de Jellyfin en un registro por reproducción. Esta página da las reglas
exactas, para que sepas qué significa una cifra y por qué dos reproducciones de la misma película pueden mostrar
tiempos de reproducción distintos.

## Qué eventos cuentan

El plugin escucha los eventos `PlaybackStart`, `PlaybackProgress` y `PlaybackStopped` de Jellyfin. Los clientes
informan de su progreso con regularidad durante la reproducción.

Un evento se ignora cuando:

- no tiene elemento o no tiene usuario;
- es **automático**: un progreso generado por el propio servidor, no informado por un cliente;
- el elemento es un **extra** (tráiler, featurette…) o un **medio temático** (canciones y vídeos temáticos).

## Una reproducción, una clave

Una reproducción se identifica por el `PlaySessionId` que Jellyfin asigna a la reproducción, o por
`device | user | item` cuando el cliente no envía ninguno. Una *parada* sin id de sesión se asocia a la reproducción
abierta del mismo dispositivo, usuario y elemento.

| Situación | Resultado |
|---|---|
| *Inicio* con una clave nueva | Se abre una nueva reproducción de inmediato. |
| *Inicio* en un dispositivo en el que el mismo usuario ya tiene una reproducción abierta | La reproducción anterior se cierra en ese momento (reproducción automática del episodio siguiente, por ejemplo). |
| Nuevo *inicio* con la misma clave y el mismo elemento | Se trata como progreso: la reproducción no se divide. |
| Evento de una reproducción cerrada hace menos de 2 minutos | Se ignora (eventos tardíos). |
| Ningún evento durante **5 minutos** en reproducción | La reproducción se cierra en su último evento. |
| Ningún evento durante **60 minutos** en pausa | La reproducción se cierra en su último evento. |

## Tiempo de reproducción, pausas y saltos

Cada evento se aplica en el orden en que llega. Con `dt` el tiempo real desde el evento anterior y `dp` el cambio de
posición en el medio:

```txt title="Reglas de contabilidad"
if the player was playing:
    WatchedMs += (dp unknown) ? dt : min(dt, max(dp, 0) + 2 s)
if the player was paused:
    PausedMs  += dt

expected = real time since the last known position while playing, 0 while paused
if dp > expected + 5 s:   SeekCount += 1, SkippedMs += dp - expected   # salto hacia delante
if dp < -5 s:             SeekCount += 1                               # salto hacia atrás

playing → paused (not on stop): PauseCount += 1
WatchedMs is always capped at the real time since the start.
```

En la práctica:

- **El tiempo de reproducción nunca supera el tiempo real**, ni lo que avanzó la posición, más 2 segundos de margen.
- Una pausa, el búfer o un salto hacia atrás no suman nada al tiempo de reproducción.
- Un salto hacia delante cuenta como salto **y** registra el tiempo saltado. Así se detectan las intros omitidas.
- Un cliente que pausa justo antes de detenerse no añade una pausa.

### Un ejemplo

Alguien empieza un episodio, salta la intro de 90 segundos al cabo de 5 segundos, pausa 10 minutos para cenar, sigue
viendo hasta los créditos finales y se detiene.

| Valor | Resultado |
|---|---|
| Tiempo de reproducción | El tiempo realmente dedicado a ver, sin la pausa de 10 minutos ni los 90 segundos saltados. |
| Tiempo en pausa / pausas | 10 minutos / 1 pausa. |
| Saltos / tiempo saltado | 1 salto / unos 90 segundos saltados. |
| Reproducido hasta el final | Lo que indica Jellyfin al detenerse. |

## Pistas y transcodificación

- Las **pistas de audio y subtítulos** se leen al inicio y en cada evento de progreso. Cada cambio se registra con su
  hora, su tipo, su índice y su idioma. El tiempo de reproducción se cuenta por pista de audio: al final, la pista vista
  durante más tiempo pasa a ser la pista de audio y el idioma de la reproducción.
- La **transcodificación**, a partir de la información de transcodificación de Jellyfin, actualizada en cada progreso:
  método de reproducción, códecs de vídeo y audio de origen y de destino, si el vídeo y el audio son directos,
  resolución de salida, tasa de bits y fotogramas por segundo, aceleración por hardware, motivos de transcodificación,
  rango de vídeo (SDR, HDR10, Dolby Vision…) y resolución de origen.
- **Local o remoto**, a partir de la IP del cliente. Las direcciones de loopback, los rangos IPv4 privados (10/8,
  172.16/12, 192.168/16), las de enlace local, y las direcciones IPv6 de ámbito local único y de sitio son locales;
  todo lo demás es remoto; desconocido si no hay dirección.

## Fin de una reproducción

- Al *detenerse*: se registran la hora de fin, la posición final y el indicador **reproducido hasta el final** de
  Jellyfin.
- Cuando la reproducción se cierra por uno de los tiempos de espera anteriores, o al arrancar tras una caída, el
  indicador **reproducido hasta el final** queda desconocido y el fin es el último evento.

Jellystics cuenta una vista como *terminada* cuando el indicador de Jellyfin lo dice (para películas y episodios de 5
minutos o más) y, en los demás casos, cuando la reproducción llegó al 90 % de la duración. El umbral propio de Jellyfin
es del 90 % por defecto.

## Guardado y caídas

- Las reproducciones abiertas se guardan cada **15 segundos** (punto de control); las cerradas, de inmediato.
- En un apagado limpio, las reproducciones en curso se guardan como abiertas.
- Al arrancar, cada reproducción aún abierta se cierra en su último punto de control: **como mucho se pierden unos 15
  segundos** tras una caída.
- Todas las escrituras pasan por una única cola en segundo plano, con un reintento en caso de fallo. La reproducción de
  Jellyfin nunca espera a la base de datos.

## Comparación con el seguimiento de Jellystics

El seguimiento integrado en Jellystics, que se usa cuando el plugin no está o no está en buen estado, aplica la misma
idea a instantáneas tomadas cada 5 segundos: cada consulta suma el avance de la posición, con un máximo del tiempo
transcurrido más 2 segundos, y un cliente que se queda en silencio más de 45 segundos deja de contar. No puede ver los
saltos, la parada exacta ni nada de lo que ocurre mientras Jellystics está caído. Las reproducciones registradas por
cada fuente se cuentan en **Ajustes → Configuración → Calidad de los datos**.

## Siguientes pasos

::: cards
- [Datos recopilados](/docs/plugin/collected-data) Todos los campos que guarda el plugin.
- [Sincronización con Jellystics](/docs/plugin/sync) Cómo llegan estas reproducciones al panel.
:::
