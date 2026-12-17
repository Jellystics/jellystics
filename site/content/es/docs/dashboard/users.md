---
title: Usuarios
description: La lista de usuarios de Jellyfin con su actividad, su retención y su parte a lo largo del tiempo, y después la página de cada persona.
---

Las páginas de usuarios responden a **«¿quién usa el servidor, cuánto y qué le gusta?»**. La lista compara a todo el
mundo; la página de un usuario cuenta su historia: hábitos, dispositivos, idiomas, rachas y series en curso.

::: note Solo los administradores inician sesión
Jellystics muestra las estadísticas de todos los usuarios de Jellyfin, pero solo los administradores de Jellyfin
pueden abrir el panel. Los demás usuarios ven sus propias cifras dentro de Jellyfin con la página
[Mis estadísticas](/docs/plugin/my-statistics) del plugin.
:::

## La lista de usuarios

![Lista de usuarios](shot:users "Cada usuario con su tiempo de reproducción, sus vistas, el reparto por tipo y su última actividad.")

El subtítulo indica *9 cuentas seguidas · 6 activa(s) en el periodo*.

| Columna | Significado |
|---|---|
| **Usuario** | Nombre y avatar. Haz clic en la fila para abrir el usuario. |
| **Tiempo** | Tiempo de reproducción en el periodo. |
| **Vistas** | Vistas en el periodo. |
| **Reparto** | Tiempo de reproducción repartido entre series, películas y música. |
| **Última actividad** | Última reproducción, sea cual sea el periodo (*nunca* si no hay ninguna). |
| **Últimos 14 días** | Tiempo de reproducción por día durante los últimos 14 días del periodo. |

Haz clic en un encabezado de columna para ordenar. Por defecto, primero quien tiene más tiempo de reproducción.

### Retención de usuarios

*¿La gente vuelve?* Una fila por semana (las últimas 8 semanas del periodo). **Activos** es el número de personas que
reprodujeron algo esa semana (**S0**); **S+1**, **S+2**… indican cuántas de ellas volvieron a reproducir algo 1, 2…
semanas después. Una fila como *8 · 7 · 7 · 6* indica un público fiel; *8 · 3 · 1*, gente que probó y se fue.

### La parte de cada uno en el tiempo

La parte de cada persona en el tiempo de reproducción total, semana a semana (mes a mes en los periodos de más de 120
días), en áreas apiladas. **Parte en el periodo** da el total. Sirve para ver a un usuario nuevo que toma el relevo, o
cómo cambian los hábitos de la casa en vacaciones.

## La página de un usuario

![Página de usuario](shot:user "La pestaña Resumen de una página de usuario.")

El encabezado muestra la fecha de la primera reproducción, el dispositivo favorito, una etiqueta roja **Viendo…**
cuando está reproduciendo algo en ese momento, y un botón **Resumen 2026** (consulta los
[resúmenes](/docs/dashboard/recaps)).

### Pestaña Resumen

**Indicadores**

| Indicador | Significado |
|---|---|
| **Tiempo de reproducción**, **Vistas** | Del periodo, con una variación cuando la comparación está activada. |
| **Días activos** | Días con al menos una reproducción, sobre los días del periodo, p. ej. *18 / 30*. |
| **Racha actual** | Días consecutivos con al menos una reproducción, que terminan hoy o ayer, con el récord. |
| **Finalización media** | Hasta dónde llega esta persona en lo que empieza. |

**Actividad en 12 meses**: un calendario de los últimos 12 meses, un cuadrado por día, más oscuro cuanto más tiempo de
reproducción.

**En curso**: las series que esta persona empezó y no ha terminado, las más recientes primero, con el episodio
siguiente (*T2 · E5 a continuación*) y una barra de progreso (episodios vistos ÷ episodios de la serie). Haz clic para
abrir ese episodio.

**Reloj**: vistas por hora del día, con la hora punta.

**Perfil**: cuatro puntuaciones del periodo, de 0 a 100 %:

| Puntuación | Significado |
|---|---|
| **Regularidad** | Días activos ÷ días del periodo. 100 % = todos los días. |
| **Descubrimiento** | Parte de las vistas de títulos que esta persona nunca había visto antes del periodo. Alta = siempre algo nuevo; baja = revisionados. |
| **Concentración** | Parte de las vistas de sus 3 títulos principales. Alta = unos pocos favoritos. |
| **Vistas terminadas** | Parte de las vistas reproducidas al 90 % o más. |

**Racha y récords**: la racha actual, la mejor racha, el día con más actividad y los días activos de los últimos 14.

**Dispositivos y versiones**: cada dispositivo, aplicación y versión de la aplicación con sus vistas. Una versión más
antigua que la más reciente vista para la misma aplicación se marca como **obsoleta**: un buen motivo para actualizar
esa aplicación del televisor.

**VO o doblaje**: vistas en versión original (con o sin subtítulos) o dobladas, los idiomas de audio y los subtítulos
utilizados. «Original» significa que se reprodujo la primera pista de audio del archivo, ya que los archivos suelen
listar primero el idioma original. Las vistas de archivos con un solo idioma de audio no se cuentan.

**Inicios de sesión**: con el [plugin](/docs/plugin/overview), los inicios de sesión en Jellyfin por dispositivo, el
último y los intentos fallidos.

**Comparación**: elige otro usuario en **Comparar con…** para ponerlos lado a lado: tiempo, vistas, regularidad y parte
de series. La elección se guarda en la dirección (`?vs=…`).

![Usuario comparado con otro usuario](shot:user-compare "La tarjeta de comparación con otro usuario.")

### Pestaña Historial

El [historial](/docs/dashboard/history) de este usuario únicamente, con los mismos filtros.

### Pestaña Gustos

Los géneros principales del periodo por tiempo de reproducción, en tres columnas: **Series**, **Películas** y
**Música**. Un título cuenta para cada uno de sus géneros.

![Pestaña Gustos](shot:user-taste "Los géneros principales por tipo de un usuario.")

## Consejos

- Un usuario con una puntuación de **Descubrimiento** alta y de **Vistas terminadas** baja prueba mucho y termina
  poco: la lista **Abandonados** de la [página Descubrir](/docs/dashboard/discover) estará llena de sus títulos.
- Ordena la lista de usuarios por **Última actividad** para encontrar las cuentas que ya nadie usa.
- Para dejar de registrar a un usuario (una cuenta de demostración compartida, una cuenta de pruebas), desactívalo en
  **Ajustes → Configuración → Seguimiento**. Consulta los [ajustes](/docs/administration/settings).

## Siguientes pasos

::: cards
- [Resúmenes](/docs/dashboard/recaps) Un año o un mes de una persona, al estilo «Wrapped».
- [Mis estadísticas](/docs/plugin/my-statistics) Permite que cada usuario de Jellyfin vea sus propias cifras.
:::
