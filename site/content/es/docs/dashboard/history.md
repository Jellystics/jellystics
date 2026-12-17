---
title: Historial
description: Todas las reproducciones registradas por Jellystics, una fila por reproducción, con filtros, ordenación, un calendario mensual y una exportación CSV completa.
---

El historial responde a **«¿qué se reprodujo exactamente, quién, cuándo y cómo?»**. Cada reproducción es una fila:
una película, un episodio o una pista iniciada por una persona en un dispositivo. Sirve para comprobar una cifra de
otra página, para encontrar lo que alguien vio anoche o para exportar tus datos.

![Tabla del historial](shot:history "El historial de los últimos 30 días, filtrado solo en las vistas.")

El subtítulo indica el número de reproducciones que corresponden al periodo y a los filtros, por ejemplo *3412
reproducciones en el periodo*.

## La tabla

| Columna | Significado |
|---|---|
| **Fecha** | Cuándo empezó la reproducción (zona horaria del servidor). |
| **Usuario** | Quién la reprodujo. Haz clic para abrir su página. |
| **Contenido** | El título, con la serie y *T1 · E3* para un episodio, o el álbum para una pista. Haz clic para abrirlo. |
| **Visto** | Tiempo realmente visto, pausas excluidas. |
| **Finalización** | Hasta dónde llegó la reproducción, de 0 a 100 % (consulta el [glosario](/docs/help/glossary)). Vacía cuando se desconoce la duración del título, o mientras una reproducción del plugin sigue en curso. |
| **Dispositivo** | El dispositivo y la aplicación, por ejemplo *TV del salón · Jellyfin Android TV*. |
| **Reproducción** | **Directo**, **Directo stream** o **Transcodificación**. |
| **Vista o clic** | Una etiqueta **Vista** cuando se vieron al menos 30 s y **Clic** en caso contrario. |

Ordena por **Fecha**, **Visto** o **Finalización** haciendo clic en el encabezado de la columna. Elige 25, 50, 100 o
200 filas por página en la parte inferior.

## Filtros

La barra situada encima de la tabla combina:

- **Buscar en el historial**: busca en el título, la serie o el álbum, y el nombre de usuario. Escribir `bear`
  encuentra todos los episodios de *The Bear*.
- **Películas**, **Series**, **Música**: conservan un solo tipo.
- **Solo vistas**: oculta los clics (reproducciones de menos de 30 s). Actívalo antes de contar «cuántas veces se vio
  esto».
- **Usuario**, **Cliente**, **Dispositivo**, **Método**: añaden una etiqueta de filtro, por ejemplo *Cliente: Infuse*
  o *Método: Transcodificación*. Quita una etiqueta con su ×.

::: tip Filtros con un clic
Haz clic en el nombre de la aplicación o del dispositivo en la columna **Dispositivo** de una fila: se añade el filtro
correspondiente. Hacer clic en *Infuse* en una fila muestra todas las reproducciones hechas con Infuse en el periodo.
:::

Los filtros, el orden y la página están en la dirección: copia la URL para compartir exactamente esa vista.

## Vista de calendario

Cambia **Tabla** por **Calendario**, arriba a la derecha, para ver un mes cada vez.

![Calendario del historial](shot:history-calendar "Cada día muestra su número de vistas y los primeros títulos vistos.")

Cada día muestra su número de vistas y hasta seis títulos vistos ese día (los más recientes primero, *+3 más* cuando
hay más). Usa **Mes anterior**, **Mes siguiente** y **Este mes** para moverte. El calendario respeta los filtros de
tipo, usuario, cliente, dispositivo y método; el mes sustituye al selector de periodo.

## Exportar a CSV

**Exportar** descarga **todo** el historial filtrado, todas las páginas, generado por el servidor. El archivo lleva el
nombre del periodo, por ejemplo `history_2026-11-01_2026-11-30.csv`.

| Columna | Contenido |
|---|---|
| `startedAt`, `endedAt` | Inicio y fin, en ISO 8601 en la zona horaria del servidor (con su desfase, p. ej. `+01:00`). |
| `userId`, `userName` | El usuario. |
| `itemId`, `kind`, `itemName` | Lo que se reprodujo: `movie`, `episode` o `track`. |
| `parentId`, `parentName`, `season`, `episode` | La serie o el álbum, y los números de episodio. |
| `mediaType` | `Movie`, `Episode` o `Audio`. |
| `watchSeconds` | Segundos realmente vistos. |
| `completion` | De 0 a 1, con cuatro decimales; vacía cuando se desconoce. |
| `client`, `device`, `method` | Aplicación, dispositivo y método de reproducción. |
| `isView` | `true` para una vista (≥ 30 s). |
| `pausedSeconds` | Tiempo pasado en pausa. |

Las celdas que empiezan por `=`, `+`, `-` o `@` llevan un apóstrofo delante para que una hoja de cálculo nunca las
ejecute como fórmulas.

## Leer una fila

> **28 nov., 21:04 · Alice · Dune: Parte dos · 2 h 41 min · 98 % · TV del salón · Directo · Vista**

Alice empezó *Dune: Parte dos* a las 21:04 en el televisor, vio 2 h 41 min (sin contar las pausas), se detuvo al 98 %
de la duración (los créditos finales) y el archivo se reprodujo sin transcodificar. Cuenta como una vista, una vista
terminada y 2 h 41 min de tiempo de reproducción.

> **28 nov., 20:58 · Alice · Dune: Parte dos · 0 min · — · Teléfono · Transcodificación · Clic**

Seis minutos antes, Alice la abrió en su teléfono y luego pasó al televisor. Cuenta como un clic, no como una vista.

## ¿De dónde viene una reproducción?

Una reproducción la registra el [plugin Jellystics](/docs/plugin/tracking) (eventos exactos de Jellyfin), el
seguimiento integrado (consulta cada 5 segundos), o una importación o una restauración. El origen no se muestra en la
tabla; la tarjeta **Calidad de los datos** de **Ajustes → Configuración** muestra el reparto de un periodo. Consulta
[datos recopilados](/docs/plugin/collected-data).

## Siguientes pasos

::: cards
- [Bibliotecas](/docs/dashboard/libraries) Recorre el catálogo y las estadísticas de cada biblioteca.
- [Usuarios](/docs/dashboard/users) El historial de una persona, y mucho más.
- [Importar Playback Reporting](/docs/integrations/import-playback-reporting) Trae tu historial anterior.
:::
