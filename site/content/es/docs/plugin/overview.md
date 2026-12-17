---
title: Por qué el plugin
description: Qué registra el plugin Jellystics para Jellyfin, por qué es más preciso que el sondeo y cómo trabaja junto a Jellystics.
---

El plugin Jellystics se ejecuta dentro de Jellyfin. Registra cada reproducción a partir de los propios eventos del
servidor, conserva el historial completo en su propia base de datos y ofrece a cada usuario de Jellyfin una página
**Mis estadísticas** en el menú de Jellyfin.

Jellystics funciona sin él. El plugin es lo que convierte unas buenas estadísticas en estadísticas exactas.

## Sondeo frente a eventos

Sin el plugin, Jellystics **sondea**: cada 5 segundos pregunta a Jellyfin qué sesiones se están reproduciendo y en qué
punto están. Es preciso, pero solo ve instantáneas:

- lo que pasa entre dos instantáneas se deduce (un salto, una pausa corta, el momento de la parada);
- cuando Jellystics está detenido o reiniciándose, nadie vigila: las reproducciones de ese intervalo se pierden;
- lo que no es una sesión de reproducción es invisible: un archivo añadido a una biblioteca, un inicio de sesión, un
  episodio marcado como visto a mano.

Con el plugin, Jellyfin le **envía** cada evento en el momento en que ocurre: inicio de reproducción, cada informe de
progreso, parada, cambios en las bibliotecas, inicios de sesión, marcas de visto y de favorito. El plugin está dentro
de Jellyfin, así que nunca se pierde ninguno, ni siquiera cuando Jellystics está caído.

## Qué añade el plugin

| | Sin el plugin | Con el plugin |
|---|---|---|
| Fuente | `/Sessions` consultado cada 5 s | Eventos de Jellyfin, en tiempo real |
| Tiempo de reproducción | Preciso a unos segundos | Exacto, a partir de los eventos de reproducción |
| Pausas | Excluidas del tiempo de reproducción | Excluidas, contadas y cronometradas |
| Saltos y tiempo saltado | – | Contados, con el tiempo saltado hacia delante (intros omitidas) |
| Cambios de audio y subtítulos | Pista en el momento de la consulta | Cada cambio, con la pista vista durante más tiempo |
| «Reproducido hasta el final» | Estimado (≥ 90 % de la duración) | Lo indica Jellyfin |
| Jellystics detenido o actualizándose | Reproducciones perdidas | No se pierde nada |
| Caída de Jellyfin | Reproducción cerrada cuando desaparece | Como mucho unos 15 s perdidos |
| Elementos añadidos y eliminados de las bibliotecas | Fechas del catálogo (aproximadas) | Eventos reales |
| Inicios de sesión, incluidos los fallidos | – | Registrados |
| Marcado como visto a mano | – | Registrado, con el motivo |
| Copia del historial dentro de Jellyfin | – | Historial completo en `jellystics.db` |
| Mis estadísticas para los usuarios | – | Sí |

Dónde se nota en el panel:

- **Análisis**: las intros más saltadas.
- **Páginas de películas**: el «reproducido hasta el final» tal como lo mide Jellyfin, y quién marcó la película como
  vista a mano.
- **Páginas de episodios**: lo mismo, más los saltos hacia delante.
- **Páginas de series**: los saltos hacia delante en todos los episodios.
- **Páginas de usuarios**: los inicios de sesión, incluidos los fallidos.
- **Estadísticas de biblioteca**: incorporaciones y retiradas reales, plazo entre la incorporación y la primera vista.
- **Ajustes → Configuración → Calidad de los datos**: qué parte del periodo viene del plugin.

## Cómo trabajan juntos

```txt title="Quién registra qué"
Eventos de Jellyfin ──► plugin ──► jellystics.db ──(Jellystics lee cada 30 s)──► Jellystics
/Sessions de Jellyfin ───────────(Jellystics consulta cada 5 s)────────────────► Jellystics
```

- Jellystics **lee** del plugin cada 30 segundos, con la clave API de Jellyfin que ya tiene. El plugin nunca envía
  datos a Jellystics por su cuenta.
- Mientras el plugin responde (**en buen estado**), sus reproducciones son la fuente de referencia y el seguimiento de
  Jellystics solo alimenta la página En directo y las notificaciones.
- Si el plugin deja de responder durante 2 minutos, el seguimiento vuelve a registrar las reproducciones. Cuando el
  plugin vuelve, su versión de cada reproducción sustituye a la del seguimiento: sin huecos ni duplicados.

Detalles: [Sincronización con Jellystics](/docs/plugin/sync).

## El plugin y Playback Reporting

El plugin se basa en el plugin oficial **Playback Reporting** (GPL-3), con su propia identidad:

- los dos pueden instalarse a la vez;
- el plugin Jellystics puede **importar** el historial de Playback Reporting, con las duraciones imposibles reparadas;
- en cuanto se detecta el plugin Jellystics, Jellystics deja de importar Playback Reporting por sí mismo, para evitar
  duplicados.

Consulta [Importar Playback Reporting](/docs/integrations/import-playback-reporting) para elegir la importación
adecuada.

## Ligero para tu servidor

Los eventos se procesan en memoria y los escribe un único proceso en segundo plano, así que la reproducción nunca se
ralentiza. Las reproducciones abiertas se guardan cada 15 segundos. Una reproducción ocupa aproximadamente 1 KB en la
base de datos; no se borra nada automáticamente.

## Requisitos

- Jellyfin **10.11**.
- Jellystics conectado a ese servidor Jellyfin.
- Solo para **Mis estadísticas**: Jellyfin debe poder llegar a Jellystics por HTTP.

## Siguientes pasos

::: cards
- [Instalar el plugin](/docs/plugin/install) Desde el repositorio del plugin, paso a paso.
- [Cómo se miden las reproducciones](/docs/plugin/tracking) Las reglas exactas.
- [Mis estadísticas](/docs/plugin/my-statistics) La página que recibe cada usuario.
:::
