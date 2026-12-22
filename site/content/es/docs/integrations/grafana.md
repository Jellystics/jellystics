---
title: Grafana
description: Importa en Grafana el panel de Jellystics listo para usar y adáptalo, paso a paso.
---

El repositorio [Jellystics-Grafana](https://github.com/Jellystics/Jellystics-Grafana) contiene un panel listo para usar
de 51 paneles construido sobre las [métricas de Prometheus](/docs/integrations/metrics). Es útil si ya usas Grafana,
quieres tener Jellystics junto a tus otros servidores o necesitas tendencias a largo plazo y alertas.

::: note Antes de empezar
Necesitas Grafana 11.5 o posterior y Prometheus 2.33 o posterior, y Prometheus ya debe hacer scrape de Jellystics: sigue
primero [Prometheus](/docs/integrations/prometheus) y comprueba que la consulta `jellystics_views` devuelve un valor.
:::

::: steps
### Añade Prometheus como origen de datos

Sáltate este paso si Grafana ya tiene tu Prometheus. Si no: **Connections → Data sources → Add data source →
Prometheus**, introduce su URL (por ejemplo `http://prometheus:9090`) y haz clic en **Save & test**.

### Descarga el panel

Descarga `dashboards/jellystics.json` desde el
[repositorio Jellystics-Grafana](https://github.com/Jellystics/Jellystics-Grafana):

```bash
curl -LO https://raw.githubusercontent.com/Jellystics/Jellystics-Grafana/main/dashboards/jellystics.json
```

### Impórtalo

En Grafana: **Dashboards → New → Import**, haz clic en **Upload dashboard JSON file** y elige `jellystics.json`.
Selecciona tu origen de datos Prometheus y haz clic en **Import**.

### Revisa los paneles

El panel se abre sobre los últimos 30 días y se actualiza cada minuto. La fila **Overview** (vistas, tiempo de
reproducción, usuarios, bibliotecas, sesiones en directo, tasa de finalización) debe mostrar valores de inmediato.
:::

El uid del panel es `jellystics-main-v2`: volver a importarlo sustituye la versión anterior. El panel antiguo
(`jellystics-main-v1`) no se toca; bórralo cuando hayas hecho el cambio.

## Qué contiene el panel

| Fila | Paneles |
|---|---|
| Overview | Vistas, tiempo de reproducción, usuarios, bibliotecas, sesiones en directo, tasa de finalización, sesiones de maratón; vistas, tiempo y sesiones a lo largo del tiempo; las sesiones en curso. |
| Users | Usuarios principales por vistas y por tiempo, vistas por usuario a lo largo del tiempo, tabla de usuarios. |
| Content & libraries | Bibliotecas principales, tipos de medio, clientes, los 20 elementos más reproducidos, vistas terminadas y abandonadas. |
| Playback quality & transcoding | Método de reproducción, origen local o remoto, rango de vídeo, aceleración por hardware, motivos de transcodificación, idiomas de audio y subtítulos, bitrate, transcodificaciones a lo largo del tiempo. |
| Activity (all time) | Mapa de calor día × hora, vistas por hora del día y por día de la semana. |
| Library inventory | Elementos y elementos sin ver, por tipo. |
| Exporter health | Última reproducción, antigüedad y duración del cálculo, errores de consulta, tamaño de la base de datos, orígenes de los datos. |

Las variables de la parte superior eligen el origen de datos, filtran por **usuario** o **biblioteca** y definen
`jellystics_url`, la dirección que abre el enlace **Open Jellystics**.

## Cómo funcionan las gráficas a lo largo del tiempo

Las métricas `jellystics_*` son gauges calculados a partir de todo el historial, así que pueden **bajar** tras una
purga, una restauración o una reimportación. Los paneles temporales muestran la diferencia entre dos puntos
(`valor - valor un intervalo antes`), y no `increase()` ni `rate()`, que interpretarían una bajada como un reinicio del
contador y dibujarían un pico falso.

- Empiezan en el momento en que Prometheus empezó a leer Jellystics y se van llenando con el tiempo. Tu historial
  anterior está en los totales, no en estas curvas.
- Los elementos más reproducidos, el mapa de calor y las gráficas por hora y por día cubren todo el historial e ignoran
  el periodo del panel.

::: tip El historial está en Jellystics
Para periodos pasados, usa el panel de Jellystics: calcula cualquier periodo a partir del historial completo. Grafana
es ideal para lo que ocurre a partir de ahora, junto a tus otras métricas.
:::

## Adaptarlo

- **Varias instancias de Jellystics**: añade una etiqueta por instancia en la configuración de scrape y filtra las
  consultas por ella.
- **Tus propios paneles**: cada consulta es PromQL simple. Consulta los
  [ejemplos de PromQL](/docs/integrations/metrics#ejemplos-de-promql).
- **Alertas**: las alertas de Grafana funcionan con las mismas consultas, por ejemplo
  `sum(jellystics_live_sessions{state="playing"}) > 5`.

## Siguientes pasos

::: cards
- [Referencia de métricas](/docs/integrations/metrics) Todas las métricas y sus etiquetas.
- [Prometheus](/docs/integrations/prometheus) Configuración de scrape y modo sin interfaz.
:::
