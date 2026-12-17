---
title: Bibliotecas
description: Una tarjeta por biblioteca de Jellyfin y, después, los elementos, la actividad y las estadísticas de cada biblioteca.
---

Las páginas de bibliotecas responden a **«¿qué hay en mi catálogo y qué parte se ve realmente?»**. Empieza por la lista
de bibliotecas, abre una y, desde ella, cualquier título.

## La lista de bibliotecas

![Página Bibliotecas](shot:libraries "Una tarjeta por biblioteca: tamaño del catálogo, tamaño en disco y la actividad del periodo.")

Jellystics muestra una tarjeta por cada biblioteca de Jellyfin de tipo **películas**, **series** o **música**. Los demás
tipos de biblioteca (vídeos caseros, fotos, libros, carpetas mixtas) los omite la sincronización y nunca aparecen.

Cada tarjeta muestra:

- el nombre y la etiqueta de tipo;
- el catálogo: número de películas, series o álbumes, y el tamaño en disco;
- para el periodo seleccionado: **Tiempo de reproducción**, **Vistas** y **Espectadores** (personas distintas).

Haz clic en una tarjeta para abrir la biblioteca.

::: note ¿Falta una biblioteca nueva?
Las bibliotecas y su contenido vienen de la sincronización con Jellyfin. Una biblioteca añadida en Jellyfin aparece
tras la siguiente **Full Jellyfin Sync** (cada noche por defecto) o después de lanzarla desde **Ajustes → Tareas** o
con <kbd>Ctrl</kbd> <kbd>K</kbd> → **Sincronizar**.
:::

## Una biblioteca

![Una biblioteca de películas](shot:library "La pestaña Contenidos de una biblioteca de películas, con la disposición en tabla.")

### Los indicadores

| Indicador | Significado |
|---|---|
| **Tiempo de reproducción** | Tiempo visto en esta biblioteca durante el periodo. |
| **Vistas** | Vistas del periodo, con el número de espectadores debajo. |
| **Nunca vistos** | Títulos que nadie ha visto nunca (desde el principio, todos los usuarios), y su parte del catálogo. |
| **Finalización media** | Finalización media de las vistas del periodo. |

### Pestaña Contenidos

El catálogo de la biblioteca, con, para cada título, sus **Vistas**, **Espectadores** y **Tiempo de reproducción** en
el periodo y una minigráfica de los **Últimos 14 días**.

- **Buscar en la biblioteca** filtra por nombre.
- **Disposición** alterna entre **Tabla** y **Cuadrícula** (pósteres).
- Haz clic en un encabezado de columna para ordenar por nombre, vistas, espectadores o tiempo de reproducción. Por
  defecto, primero los más vistos.
- En una biblioteca de series, **Retención T1E1 → final** indica, para cada serie, cuántas de las personas que vieron el
  primer episodio vieron también el último.

Haz clic en un título para abrir su página: consulta las [páginas de medios](/docs/dashboard/media-pages).

### Pestaña Actividad

El historial de esta biblioteca únicamente, con las mismas columnas que la [página Historial](/docs/dashboard/history).

### Pestaña Estadísticas

![Estadísticas de la biblioteca](shot:library-stats "La pestaña Estadísticas: géneros, método de reproducción, tiempo hasta verlo, décadas y crecimiento.")

| Tarjeta | Pregunta que responde | Cómo se calcula |
|---|---|---|
| **Géneros** | ¿Qué géneros se ven? | Tiempo de reproducción del periodo por género. |
| **Método de reproducción** | ¿Esta biblioteca se transmite bien? | Parte de las vistas en **Directo**, **Directo stream** y **Transcodificación**. |
| **Tiempo hasta verlo** | ¿Cuánto espera un título nuevo antes de que alguien lo vea? | Días entre la fecha en que se añadió el título y su primera vista, para los títulos vistos por primera vez en el periodo. **Mediana** (la mitad de los títulos esperaron menos), **Media** y **Contenidos vistos**. |
| **Plazo incorporación → primera vista** | La misma pregunta, con fechas reales. | Necesita el [plugin](/docs/plugin/overview): títulos realmente añadidos en el periodo, agrupados por plazo (< 1 h, 1–24 h, 1–7 d, 1–4 sem., > 4 sem.), más cuántos aún no se han visto. |
| **Décadas vistas vs catálogo** | ¿Se ven títulos recientes o antiguos? | Por década de estreno, la parte de las vistas del periodo junto a la parte del catálogo. Una década con muchas más vistas que títulos es popular. Los títulos sin año de estreno quedan fuera. |
| **Crecimiento vs consumo** | ¿La biblioteca crece más rápido de lo que se ve? | Por día, semana, mes o año (según el periodo): títulos **Añadidos** frente a títulos **Vistos por 1.ª vez**. Con el plugin, también los títulos **Retirados**. |
| **Nunca vistos** | ¿Qué está acumulando polvo? | Títulos que nadie ha visto nunca, con la fecha en que se añadieron. |

::: tip ¿Incorporaciones reales o aproximadas?
Sin el plugin, Jellystics solo conoce la «fecha de creación» de los títulos que siguen en el catálogo: un título
añadido y después eliminado es invisible, y un archivo sustituido parece nuevo. Con el plugin, las incorporaciones y
las retiradas se registran en el momento en que ocurren. La tarjeta **Crecimiento vs consumo** indica qué fuente usa y
a partir de qué fecha empiezan los datos reales.
:::

## Consejos

- Ordena la pestaña **Contenidos** por vistas con un periodo de **Últimos 90 días** para encontrar lo que está de moda
  ahora; ordena por nombre en la disposición **Cuadrícula** para navegar como en Jellyfin.
- Una biblioteca en la que **Nunca vistos** supera el 50 % es una buena candidata para una limpieza. La
  [página Descubrir](/docs/dashboard/discover) enumera los archivos más grandes sin ver de todas las bibliotecas.

## Siguientes pasos

::: cards
- [Páginas de medios](/docs/dashboard/media-pages) Páginas de película, serie, episodio, artista y álbum.
- [Descubrir](/docs/dashboard/discover) Títulos olvidados y abandonados, y el espacio en disco que ocupan.
:::
