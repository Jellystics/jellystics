---
title: Grafana
description: Importa en Grafana el panel de Jellystics listo para usar y adáptalo, paso a paso.
---

El repositorio [Jellystics-Grafana](https://github.com/Jellystics/Jellystics-Grafana) contiene un panel listo para usar
construido sobre las [métricas de Prometheus](/docs/integrations/metrics). Es útil si ya usas Grafana, quieres tener
Jellystics junto a tus otros servidores o necesitas tendencias a largo plazo y alertas.

::: note Antes de empezar
Prometheus ya debe hacer scrape de Jellystics: sigue primero [Prometheus](/docs/integrations/prometheus) y comprueba
que la consulta `jellyfin_total_plays` devuelve un valor.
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

El panel se abre sobre los últimos 30 días y se actualiza cada 5 minutos. La fila superior (sesiones activas,
reproducciones, horas vistas, usuarios, bibliotecas, tasa de finalización) debe mostrar valores de inmediato.
:::

## Qué contiene el panel

| Sección | Paneles |
|---|---|
| Parte superior | Sesiones activas, reproducciones, horas vistas, usuarios, bibliotecas, tasa de finalización, reproducciones a lo largo del tiempo, reparto por tipo de medio. |
| Users | Usuarios principales por reproducciones y por horas vistas. |
| Libraries & Content | Bibliotecas principales, los 20 elementos más reproducidos. |
| Clients & Playback | Clientes, método de reproducción. |
| Time Patterns (All Time) | Reproducciones por hora del día y por día de la semana. |
| Library Inventory | Elementos por tipo, elementos sin ver por tipo, sesiones de maratón, terminadas frente a abandonadas, % de finalización. |
| Trends over Time | Reproducciones por biblioteca, por tipo de medio y por método de reproducción, horas vistas por usuario. |

## Por qué algunos paneles empiezan vacíos

La mayoría de las métricas son **totales históricos**. Los paneles que muestran un total (usuarios principales,
patrones horarios, inventario) están completos desde el primer scrape. Los paneles que muestran la **evolución en el
tiempo** (*Plays over Time*, *Trends over Time*) usan `increase()` entre scrapes: empiezan en el momento en que
Prometheus empezó a leer Jellystics y se van llenando con el tiempo. Tu historial anterior está en los totales, no en
estas curvas.

::: tip El historial está en Jellystics
Para periodos pasados, usa el panel de Jellystics: calcula cualquier periodo a partir del historial completo. Grafana
es ideal para lo que ocurre a partir de ahora, junto a tus otras métricas.
:::

## Adaptarlo

- **Varias instancias de Jellystics**: añade una etiqueta por instancia en la configuración de scrape y filtra las
  consultas por ella.
- **Tus propios paneles**: cada consulta es PromQL simple sobre las métricas `jellyfin_*`. Consulta los
  [ejemplos de PromQL](/docs/integrations/metrics#ejemplos-de-promql).
- **Alertas**: las alertas de Grafana funcionan con las mismas consultas, por ejemplo `jellyfin_active_sessions > 5`.

## Siguientes pasos

::: cards
- [Referencia de métricas](/docs/integrations/metrics) Todas las métricas y sus etiquetas.
- [Prometheus](/docs/integrations/prometheus) Configuración de scrape y modo sin interfaz.
:::
