---
title: Descubrir
description: "Lo que duerme en tus bibliotecas: títulos nunca vistos, títulos abandonados a mitad, incorporaciones recientes y el espacio en disco que ocupan."
---

Descubrir responde a **«¿qué hay en mis bibliotecas que nunca se ve, o que se dejó a mitad?»**. Sirve para recomendar
algo a tu casa o para liberar espacio en disco.

![Página Descubrir](shot:discover "Títulos nunca vistos, abandonados y añadidos, y el almacenamiento frente al visionado.")

La página abarca películas y series (álbumes en una biblioteca de música). Los títulos archivados (eliminados de
Jellyfin) quedan fuera.

## Nunca vistos

*Del más antiguo al más reciente.* Títulos que nadie ha visto nunca, desde el principio, con la fecha en que se
añadieron. El indicador bajo el título da su número, su parte del catálogo y su tamaño en disco, por ejemplo
*38 % del catálogo · 1,9 TB*.

La lista no tiene en cuenta el selector de periodo: «nunca» significa nunca.

## Abandonados

*Última reproducción hace más de 60 días.* Títulos que alguien empezó y dejó, con quién y hasta dónde:

- una **película** se considera abandonada cuando la mejor finalización de esa persona está entre el **10 % y el 80 %**
  y su última reproducción fue hace más de 60 días (*detenido en 42 %*);
- una **serie** se considera abandonada cuando esa persona vio entre el **10 % y el 80 %** de sus episodios y su último
  episodio fue hace más de 60 días (*7 de 18 ep.*).

Se muestran los 20 más recientes. Por debajo del 10 % fue un simple vistazo; por encima del 80 %, la persona casi
terminó. Como **Nunca vistos**, la lista abarca desde el principio.

::: tip Úsala como lista de pendientes
**Abandonados** suele ser una lista de cosas que la gente pensaba terminar. Enviar *«dejaste Shōgun en el episodio
7»* funciona mejor que cualquier algoritmo de recomendación.
:::

## Añadidos en el periodo

Títulos añadidos al catálogo durante el periodo seleccionado, con cuántos se han visto desde entonces (*12 ya vistos*).
Una cifra baja tras una gran importación significa que las incorporaciones no coinciden con lo que quiere la gente.

## Almacenamiento vs visionado

*Archivos grandes nunca vistos.* Un punto por título entre los 300 más grandes en disco: en horizontal, su tamaño; en
vertical, sus vistas en el periodo. Los títulos sin ninguna vista en el periodo se dibujan en rojo y los demás en el
color de acento; la esquina inferior derecha (*grandes y nunca vistos ↘*) es donde tu espacio en disco se va para nada.
Pasa el ratón por un punto para ver su título.

El botón **CSV** exporta los títulos con su tamaño en GB y sus vistas.

## Cómo se conocen los tamaños

Los tamaños vienen de la información de archivo que Jellyfin envía durante la sincronización: una película es su
archivo, una serie es la suma de sus episodios y un álbum la suma de sus pistas. Los títulos sin tamaño conocido quedan
fuera del gráfico de almacenamiento.

## Siguientes pasos

::: cards
- [Bibliotecas](/docs/dashboard/libraries) La lista de títulos nunca vistos de cada biblioteca, y su crecimiento.
- [Reproducción](/docs/dashboard/playback) Cómo se transmiten los títulos vistos.
:::
