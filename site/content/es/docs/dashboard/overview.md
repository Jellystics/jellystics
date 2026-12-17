---
title: Resumen
description: La página de inicio de Jellystics, indicador por indicador y gráfico por gráfico, con cómo se calcula cada cifra.
---

El resumen responde a **«¿cuánto se usa mi servidor, quién lo usa y para qué?»** en el periodo seleccionado. Es la
primera página tras iniciar sesión y la que conviene mirar una vez por semana.

![Resumen, últimos 30 días](shot:overview "El resumen de los últimos 30 días: los indicadores, el tiempo de reproducción por día, todas las reproducciones y las reproducciones por biblioteca.")

El subtítulo bajo el título lo resume, por ejemplo *1284 vistas · 9 usuarios activos en el periodo*.

## Los cinco indicadores

| Indicador | Qué cuenta | Cómo leerlo |
|---|---|---|
| **Tiempo de reproducción** | El tiempo realmente dedicado a ver o escuchar, pausas excluidas, sumado sobre todas las reproducciones (incluso las de menos de 30 s). | La mejor medida de cuánto se usa el servidor. |
| **Vistas** | Reproducciones con al menos **30 segundos** realmente vistos. | «Cuántas veces se vio algo de verdad». |
| **Clics** | Todas las reproducciones iniciadas, sea cual sea su duración. | Clics menos vistas = falsos inicios: alguien pulsó reproducir y luego cambió de idea. |
| **Usuarios activos** | Personas con al menos una reproducción en el periodo. | |
| **Finalización media** | Hasta dónde llega la gente, de media, en lo que empieza (ver más abajo). | 70 % significa que, de media, se ve el 70 % de lo que se abre. |

Cada uno de los tres primeros indicadores tiene una pequeña curva (su tendencia diaria). **Haz clic en un indicador**
para elegir qué muestra el gráfico grande de abajo: tiempo de reproducción, vistas o clics. La elección se guarda en la
dirección (`?metric=views`).

### Cómo se calcula la finalización

Para una reproducción, finalización = el punto más lejano alcanzado ÷ la duración del título, con un máximo del 100 %.
El «punto más lejano» es el mayor entre la posición de parada y el tiempo visto, así que saltarse los créditos finales
sigue contando como terminado.

Una persona que ve el mismo episodio en dos veces el mismo día cuenta **una sola vez**, con su mejor valor: la media se
hace sobre *una persona × un título × un día*. Los títulos sin duración conocida quedan fuera.

::: note
Las reproducciones aún en curso (reproducciones abiertas registradas por el plugin) no cuentan en la finalización
hasta que terminan.
:::

## Tiempo de reproducción, vistas o clics por día

El gráfico grande muestra la métrica seleccionada (**Tiempo de reproducción por día**, **Vistas por día** o **Clics
por día**) para cada día del periodo. Los periodos de más de unos 13 meses se dibujan por semana, para que el gráfico
siga siendo legible.

Con [Comparar con el período anterior](/docs/dashboard/navigation) activado, el periodo anterior se dibuja encima como
una línea gris, alineado día a día: el primer día de este periodo frente al primer día del anterior.

## Todas las reproducciones

Un punto por reproducción: en horizontal, **cuándo empezó**; en vertical, **cuántos minutos se vieron**; con un color
por tipo (película, serie, música). Muestra de un vistazo:

- las concentraciones de las noches y los fines de semana;
- las largas sesiones de cine (puntos arriba) frente a las reproducciones cortas de música (puntos abajo);
- los falsos inicios (una línea de puntos en cero).

Pasa el ratón por un punto para ver el título, el usuario y la duración. **Haz clic en un punto** para abrir el título.
El gráfico muestra como máximo las 5000 reproducciones más recientes del periodo; una nota lo indica cuando se alcanza
el límite.

## Reproducciones por biblioteca

Vistas por día (por semana en los periodos largos) y por biblioteca, en áreas apiladas. Sirve para ver qué biblioteca
impulsa la actividad: una nueva temporada en *Series*, una racha musical, la biblioteca infantil los miércoles por la
tarde.

## Contenido más visto

Los 8 títulos con más vistas y después con más tiempo de reproducción. El selector de arriba filtra **Todo**,
**Películas**, **Series** o **Música**. Una serie suma las vistas de todos sus episodios; la música se agrupa por álbum.
Haz clic en una barra para abrir el título.

## En directo

Las dos primeras reproducciones en curso, actualizadas en tiempo real, con un enlace **Ver todo →** a la
[página En directo](/docs/dashboard/live).

## Usuarios

Las 8 personas con más tiempo de reproducción en el periodo. Haz clic en un nombre para abrir su página.

## Por tipo

Dos barras:

1. el reparto del **tiempo de reproducción** por tipo (series, películas, música);
2. el reparto de las **vistas** por método de reproducción: **Directo** (el archivo se envía tal cual), **Directo
   stream** (reempaquetado, mismos códecs), **Transcodificación** (recodificado por el servidor).

Una parte grande de transcodificación es la primera pista de un problema de cliente o de ancho de banda. La
[página Reproducción](/docs/dashboard/playback) explica el porqué.

## Cuándo

Una cuadrícula de los 7 días de la semana por las 24 horas del día. Cuanto más oscura es una celda, más vistas
empezaron en esa hora. Las horas son las de la zona horaria del servidor.

## Pico de flujos simultáneos

Para cada día, el mayor número de reproducciones en curso al mismo tiempo. Una reproducción que cruza la medianoche se
cuenta en los dos días. Sirve para dimensionar el servidor: si el pico suele ser 4 y dos de ellas se transcodifican, tu
CPU o GPU debe asumir dos transcodificaciones a la vez.

## Tal día como hoy

Lo que se vio en la fecha de hoy en años anteriores, con quién lo vio y el año. Una pequeña tarjeta de nostalgia: no
tiene en cuenta el selector de periodo.

## Consejos

- Cambia el gráfico principal a **Clics** y compáralo con **Vistas**: una diferencia creciente significa más falsos
  inicios, a menudo un cliente que no consigue reproducir un archivo.
- **Últimos 7 días** con **Comparar con el período anterior** es la revisión semanal más rápida.
- Cada gráfico tiene un botón **CSV** para obtener sus cifras.

## Siguientes pasos

::: cards
- [En directo](/docs/dashboard/live) Lo que se reproduce ahora mismo y cómo se transmite.
- [Historial](/docs/dashboard/history) Cada reproducción, una fila por reproducción, con filtros.
- [Glosario](/docs/help/glossary) Todas las definiciones en una tabla.
:::
