---
title: Orientarse
description: La barra lateral, la paleta de búsqueda, el selector de periodo y la comparación, las exportaciones CSV, los temas, los idiomas y el menú de usuario.
---

Todas las páginas del panel comparten el mismo marco: una barra lateral a la izquierda y una barra superior con la ruta
de navegación, el botón de búsqueda, el selector de periodo y tu menú de usuario. Apréndelos una vez y todas las
páginas se leen igual.

![La página de resumen en su marco](shot:overview "La barra lateral a la izquierda; la barra superior con la ruta de navegación, el selector de periodo y el menú de usuario.")

## La barra lateral

Las páginas se agrupan según la pregunta que responden:

| Grupo | Páginas | Sirve para… |
|---|---|---|
| **Observar** | [Resumen](/docs/dashboard/overview), [En directo](/docs/dashboard/live), [Historial](/docs/dashboard/history) | ver lo que pasa ahora y lo que pasó en un periodo. |
| **Explorar** | [Bibliotecas](/docs/dashboard/libraries), [Usuarios](/docs/dashboard/users) | profundizar en una biblioteca, un título o una persona. |
| **Comprender** | [Análisis](/docs/dashboard/insights), [Descubrir](/docs/dashboard/discover), [Reproducción](/docs/dashboard/playback) | encontrar hábitos, contenido olvidado y problemas de transmisión. |

**En directo** muestra un punto rojo con el número de reproducciones activas en cuanto alguien pulsa reproducir. En un
teléfono, la barra lateral se convierte en un botón de menú (☰) arriba a la izquierda.

![Resumen en un teléfono](shot:overview-mobile "En un teléfono, la barra lateral se abre desde el botón de menú.")

## Búsqueda y comandos: <kbd>Ctrl</kbd> <kbd>K</kbd>

Pulsa <kbd>Ctrl</kbd> <kbd>K</kbd> (<kbd>⌘</kbd> <kbd>K</kbd> en Mac), o haz clic en **Buscar** en la barra lateral o
en la lupa de la barra superior. Se abre la paleta de comandos.

![Paleta de comandos](shot:search "Escribe unas letras: aparecen títulos, episodios, pistas y usuarios, y después las páginas y las acciones.")

- **Escribe un título o un nombre.** Busca películas, series, episodios, álbumes, artistas, pistas y usuarios (8 de
  cada tipo como máximo, primero los nombres que empiezan por lo que escribiste). Cada resultado muestra su tipo y su
  elemento padre, por ejemplo *Episodio · Severance · 2025*.
- **Ve a una página.** Escribe `hist` y pulsa <kbd>Enter</kbd> para abrir **Historial**.
- **Ejecuta una acción.** **Sincronizar** lanza al momento una **Full Jellyfin Sync**; **Cambiar tema** alterna entre
  claro y oscuro.
- Usa <kbd>↑</kbd> <kbd>↓</kbd> para moverte, <kbd>Enter</kbd> para abrir y <kbd>Esc</kbd> para cerrar.

::: tip El periodo te acompaña
Abrir una página o un título desde la paleta conserva el periodo seleccionado. Si estás viendo los últimos 7 días en el
resumen y buscas *Dune: Parte dos*, la película se abre sobre esos mismos 7 días.
:::

## El selector de periodo

Casi todas las cifras de Jellystics se calculan sobre un periodo. El selector de la barra superior lo fija para todo el
panel.

![Selector de periodo](shot:period-picker "Periodos predefinidos, un rango personalizado y el interruptor de comparación.")

| Opción | Periodo |
|---|---|
| **Hoy** | Desde medianoche. |
| **Últimos 7 días**, **Últimos 30 días**, **Últimos 90 días** | Los últimos 7, 30 o 90 días, hoy incluido. **Últimos 30 días** es el valor por defecto. |
| **Mes en curso** | Desde el día 1 del mes actual. |
| **Año en curso** | Desde el 1 de enero. |
| **Todo** | Desde la primera reproducción registrada. |
| **Rango personalizado…** | Elige **Desde** y **Hasta** y después **Aplicar**. Los dos días se incluyen. |

Los días empiezan a medianoche en la zona horaria del servidor (la variable `TZ`, consulta las
[variables de entorno](/docs/administration/environment-variables)), no en la zona horaria de tu navegador.

La página En directo, los resúmenes y los ajustes tienen sus propias fechas: allí el selector está oculto.

### Comparar con el período anterior

Activa **Comparar con el período anterior** para poner cada cifra junto a la misma cifra del periodo inmediatamente
anterior (mismo número de días). En el resumen, el gráfico dibuja el periodo anterior como una línea gris y cada
indicador muestra una variación:

- los recuentos (tiempo de reproducción, vistas, clics, usuarios) muestran un cambio relativo, por ejemplo **+12 %**;
- las proporciones (finalización) muestran un cambio en **puntos**, por ejemplo **+3 pts** cuando 61 % pasa a 64 %.

La comparación la usan el resumen, las páginas de usuario y la página de reproducción. No está disponible con **Todo**.

![Resumen con la comparación](shot:overview-compare "El periodo anterior aparece como una línea gris y cada indicador muestra su variación.")

## Todo está en la dirección

El periodo, los filtros, la pestaña abierta, el orden y la vista del historial se guardan en la URL. Guarda una vista
en marcadores, compártela con otro administrador o usa el botón Atrás del navegador: obtienes exactamente la misma
página.

Por ejemplo, `/history?range=7d&view=calendar` abre el calendario del historial sobre los últimos 7 días, y
`/users/<id>?tab=taste` abre la pestaña **Gustos** de un usuario.

## Descargar cualquier gráfico en CSV

Cada tarjeta de gráfico tiene un botón **CSV** en su esquina superior derecha. Descarga las cifras del gráfico tal como
se dibujan (fechas, valores, etiquetas), listas para una hoja de cálculo. El archivo está en UTF-8 con una fila de
encabezado.

La tabla del historial tiene un botón **Exportar** más completo: pide al servidor todo el historial filtrado, todas las
filas, no solo la página que ves. Consulta [Historial](/docs/dashboard/history).

## Elementos en los que se puede hacer clic

Una regla válida en todas partes: si es un título, un usuario o una barra con un nombre, es un enlace.

- Las barras de **Contenido más visto** abren el título; las barras de **Usuarios** abren el usuario.
- Los puntos de **Todas las reproducciones** abren el título de esa reproducción.
- Las barras de episodio de **Retención por episodio** abren el episodio.
- Las celdas de cliente y dispositivo del historial añaden un filtro.
- La ruta de navegación de arriba te lleva hacia atrás: *Bibliotecas › Películas › Dune: Parte dos*.

## El menú de usuario

Haz clic en tu nombre, arriba a la derecha.

| Entrada | Qué hace |
|---|---|
| **Tema claro** / **Tema oscuro** | Cambia el tema. Si no eliges, el panel sigue el ajuste de tu sistema. La elección se guarda en este navegador. |
| **Idioma** | **English**, **Français**, **Español**. Se guarda en este navegador. |
| **Ajustes** | Abre [los ajustes](/docs/administration/settings). |
| **Cerrar sesión** | Termina esta sesión y revoca su token de Jellyfin. Consulta [inicio de sesión y sesiones](/docs/administration/sign-in-and-sessions). |

![Resumen con el tema claro](shot:overview-light "El tema claro.")

## Estados vacíos y errores

- **Sin datos en este periodo**: no se registró nada en el periodo. Amplíalo o espera nuevas reproducciones.
- **Datos recopilados desde el…**: la tarjeta usa detalles que Jellystics solo registra a partir de cierta versión
  (tasa de bits, red, motivos de transcodificación). Las reproducciones anteriores no se cuentan en esa tarjeta.
- **No se pudo cargar…** con **Reintentar**: la petición falló. Comprueba que Jellystics y su base de datos están en
  marcha; consulta la [solución de problemas](/docs/help/troubleshooting).

## Siguientes pasos

::: cards
- [Resumen](/docs/dashboard/overview) Qué significa cada indicador y cada gráfico de la página de inicio.
- [Glosario](/docs/help/glossary) Clics, vistas, finalización y las demás definiciones.
:::
