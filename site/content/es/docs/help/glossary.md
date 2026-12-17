---
title: Glosario
description: Todos los términos que se usan en las cifras de Jellystics, definidos exactamente como los calcula Jellystics.
---

Estas definiciones son las mismas en todas partes: el panel, la página [Mis estadísticas](/docs/plugin/my-statistics)
y las [métricas de Prometheus](/docs/integrations/metrics). Los días, las horas y los días de la semana son los de la
zona horaria del servidor (`TZ`).

## Reproducciones

| Término | Definición |
|---|---|
| **Reproducción** | Una reproducción de una película, un episodio o una pista de música por una persona en un dispositivo, de principio a fin. Una fila del [historial](/docs/dashboard/history). Los tráileres, los extras y los medios temáticos nunca se cuentan. |
| **Clic** | Cualquier reproducción, sea cual sea su duración. |
| **Vista** | Una reproducción con al menos **30 segundos** realmente vistos (pausas excluidas). En música, una vista se llama **escucha**. |
| **Falso inicio** | Un clic que nunca llegó a ser una vista: detenido antes de 30 s. |
| **Salto** (música) | Un clic en una pista que nunca llegó a ser una escucha. |
| **Tasa de saltos** | Saltos ÷ clics. |
| **Tiempo de reproducción** | La suma del tiempo realmente visto en todas las reproducciones, clics incluidos. Las pausas, el búfer y los retrocesos no suman nada. |
| **Usuario activo** | Una persona con al menos una reproducción en el periodo. |
| **Espectadores**, **oyentes** | Personas distintas que vieron o escucharon un título. |

## Finalización

| Término | Definición |
|---|---|
| **Finalización** | El punto más lejano alcanzado ÷ la duración, con un máximo del 100 %. El punto más lejano es el mayor entre la posición de parada y el tiempo visto. Desconocida cuando se desconoce la duración, y mientras una reproducción del plugin sigue en curso. |
| **Unidad de visionado** | Una persona × un título × un día. La finalización, los embudos y las vistas terminadas cuentan unidades: ver un episodio en dos veces el mismo día es una sola unidad, con su mejor finalización. |
| **Finalización media** | La media de la finalización de las unidades de visionado del periodo. |
| **Vista terminada** | Una unidad con una finalización ≥ **90 %**. Para películas y episodios de 5 minutos o más registrados por el plugin, decide en su lugar el «reproducido hasta el final» del propio Jellyfin. Las reproducciones en curso nunca cuentan. |
| **Mitad alcanzada** | Una unidad con una finalización ≥ 50 % (etapa del embudo). |
| **Abandono** | Una unidad de visionado de un episodio que no se terminó. |
| **Abandonado** (Descubrir) | Una película cuya mejor finalización por una persona está entre el **10 % y el 80 %**, o una serie con entre el 10 y el 80 % de sus episodios vistos por una persona, reproducida por última vez hace más de **60 días**. |
| **Escucha completa** (álbum) | Una escucha de una pista que llegó al 90 %. *Álbum completo*: una persona escuchó todas las pistas del álbum el mismo día. |

## Hábitos

| Término | Definición |
|---|---|
| **Maratón** | Una persona que ve al menos **3 episodios distintos** de la misma serie el mismo día. |
| **Reanudada** | Una vista que empezó a **30 segundos o más** del inicio del título. |
| **Revisionado** | La misma película o el mismo episodio visto por la misma persona en dos o más días distintos; para una pista, dos o más escuchas. |
| **Duración de la sesión** | La duración de una vista; los falsos inicios quedan fuera. |
| **Racha** | Días consecutivos con al menos una reproducción. La **racha actual** termina hoy o ayer. |
| **Días activos** | Días con al menos una reproducción. |
| **Cadencia** | El tiempo entre el final de un episodio y el inicio del siguiente por la misma persona. |
| **Retraso estreno → visionado** | El tiempo entre la fecha de emisión de un episodio y su primera vista. |
| **Tiempo hasta verlo** | Días entre la fecha en que se añadió un título al catálogo y su primera vista. |

## Personas

| Término | Definición |
|---|---|
| **Regularidad** | Días activos ÷ días del periodo. |
| **Descubrimiento** | Parte de las vistas del periodo de títulos que la persona nunca había visto antes del periodo. |
| **Concentración** | Parte de las vistas del periodo de los 3 títulos principales de la persona. |
| **Retención de usuarios** | Para cada una de las últimas 8 semanas: de las personas activas esa semana (S0), cuántas vuelven a estar activas 1, 2, 3… semanas después. |
| **Retención de una serie** | Espectadores del último episodio normal ÷ espectadores del primer episodio (especiales excluidos). |
| **VO o doblaje** | *Original* cuando la pista de audio reproducida está en el idioma de la primera pista de audio principal del archivo. Los archivos con un solo idioma de audio no se cuentan. |
| **Dispositivo obsoleto** | Una versión de aplicación más antigua que la versión más reciente vista para la misma aplicación. |

## Reproducción

| Término | Definición |
|---|---|
| **Direct play** | El archivo se envía tal cual. |
| **Direct stream** | El archivo se reempaqueta en otro contenedor; los códecs no cambian. |
| **Transcodificación** | El servidor recodifica el vídeo y/o el audio. |
| **Tone mapping** | Conversión de vídeo HDR a SDR durante una transcodificación. |
| **Reproducciones simultáneas** | El mayor número de reproducciones en curso en el mismo momento. La página En directo lo cuenta por franjas de 15 minutos. |
| **Local / remoto** | Según la dirección del cliente que indica Jellyfin: las direcciones privadas (RFC 1918, IPv6 ULA), de loopback y de enlace local son locales; todo lo demás es remoto, incluido CGNAT (100.64.0.0/10, p. ej. Tailscale). |
| **Salto corto al inicio** | Con el plugin: un salto hacia delante de 10 s al 15 % de la duración (3 min como máximo) en una reproducción empezada desde el principio. Probablemente la intro: es una estimación. |

## Fuentes

| Término | Definición |
|---|---|
| **Plugin** | El [plugin Jellystics](/docs/plugin/overview) dentro de Jellyfin: registra las reproducciones a partir de los eventos de reproducción de Jellyfin. |
| **Seguimiento** | El registrador integrado en Jellystics: lee las sesiones de Jellyfin cada 5 segundos. Permanece en silencio mientras el plugin está en buen estado. |
| **En buen estado** (plugin) | El plugin respondió a una sincronización hace menos de 2 minutos. |
| **Misma reproducción** | Dos registros de la misma reproducción por dos fuentes: misma persona, mismo título, inicios con unos 2 minutos de diferencia como máximo (menos para las pistas cortas) y duraciones similares (con una diferencia de 60 s o del 20 % como máximo). Las importaciones y las restauraciones las omiten, así que una reproducción nunca se cuenta dos veces. |
| **Archivado** | Un título o una biblioteca eliminados de Jellyfin. Sus reproducciones se quedan en el historial. |
| **Catálogo** | Las bibliotecas, los títulos, las temporadas, los episodios, los álbumes y las pistas que la sincronización lee de Jellyfin. |

## Siguientes pasos

::: cards
- [Cómo funciona](/docs/getting-started/how-it-works) De pulsar Reproducir a un gráfico.
- [Datos recopilados](/docs/plugin/collected-data) Qué registra cada fuente.
:::
