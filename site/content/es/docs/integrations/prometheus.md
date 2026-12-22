---
title: Prometheus
description: Expón las estadísticas de Jellystics a Prometheus en /metrics con una clave API, paso a paso, incluido un modo de exportador sin interfaz.
---

Jellystics expone un endpoint de Prometheus en `/metrics`. Los valores se calculan a partir de la base de datos en
cada lectura (scrape), con las mismas definiciones que el panel, de modo que Grafana y Jellystics siempre coinciden.
La lista de métricas está en la [referencia de métricas](/docs/integrations/metrics).

::: steps
### Crea una clave API

En Jellystics, abre **Ajustes → Claves API** y haz clic en **Crear una clave API**. Llámala `prometheus` y haz clic en
**Crear**.

![Ajustes de claves API](shot:settings-apikeys "Ajustes → Claves API: la clave solo se muestra completa una vez, justo después de crearla.")

Copia la clave con **Copiar la clave**: solo se muestra una vez. Si la pierdes, bórrala y crea otra.

### Prueba el endpoint

Desde la máquina que ejecuta Prometheus:

```bash
curl -s -H "Authorization: Bearer <key>" http://192.168.1.20:3000/metrics | head
```

Deberías ver líneas como estas:

```txt
# HELP jellystics_views Counted views (>= 30 s watched), all time
# TYPE jellystics_views gauge
jellystics_views 4507
```

| Respuesta | Significado |
|---|---|
| Métricas | Todo funciona. |
| `401` | Falta la cabecera `Authorization: Bearer`, o la clave es desconocida. |
| `503` | Jellystics no puede leer su base de datos. |

::: warning Siempre hace falta una clave API
`/metrics` responde `401` sin una clave válida, incluso cuando aún no existe ninguna clave. No hay modo anónimo.
:::

### Añade un trabajo de scrape

Añade un trabajo a `prometheus.yml`:

```yaml title="prometheus.yml"
scrape_configs:
  - job_name: jellystics
    scrape_interval: 60s
    static_configs:
      - targets: ["192.168.1.20:3000"]
    authorization:
      type: Bearer
      credentials: "<key>"
```

Para no dejar la clave en el archivo, ponla en un archivo que Prometheus pueda leer y usa `credentials_file`:

```yaml title="prometheus.yml"
    authorization:
      type: Bearer
      credentials_file: /etc/prometheus/jellystics.key
```

Si Prometheus se ejecuta en Docker en la misma red que Jellystics, el destino es `jellystics:3000`.

### Recarga Prometheus y comprueba el destino

Recarga o reinicia Prometheus y abre **Status → Targets** en su interfaz. El destino `jellystics` debe estar **UP**.
Ejecuta la consulta `jellystics_views`: devuelve el número de vistas.
:::

::: tip Haz scrape cada 60 segundos
La mayoría de las métricas son totales históricos que cambian despacio, y calcularlas ejecuta consultas SQL sobre la
base de datos (con un límite de 30 segundos). El resultado se reutiliza durante 30 segundos: 60 segundos es más que
suficiente y no se gana nada por debajo de 30.
:::

## Modo sin interfaz

Para ejecutar Jellystics solo como exportador de Prometheus, sin el panel, define `DISABLE_DASHBOARD=true`. En ese caso
no hay interfaz para crear una clave, así que dale una con `METRICS_API_KEY`: en cada arranque, Jellystics añade este
valor como clave API con el nombre `metrics`.

```yaml title="docker-compose.yml (servicio jellystics)"
    environment:
      # …
      DISABLE_DASHBOARD: "true"
      METRICS_API_KEY: "a-long-random-key"
      JF_HOST: http://jellyfin:8096
      JF_API_KEY: "your-jellyfin-api-key"
```

`JF_HOST` y `JF_API_KEY` sustituyen a la pantalla de configuración. En este modo, Jellystics sigue registrando las
reproducciones y sincronizando el plugin, pero solo sirve la API y `/metrics`: ni panel ni página **Mis estadísticas**.

::: tip Llenar el catálogo sin esperar
La **Full Jellyfin Sync** llena el catálogo y los usuarios; se ejecuta cada noche a medianoche. Para tenerlos enseguida,
arranca una vez con el panel activado, lánzala en **Ajustes → Tareas**
([primeros pasos](/docs/getting-started/first-steps)) y después define `DISABLE_DASHBOARD=true`. Los ajustes se
conservan en la base de datos.
:::

## Ejemplos de alertas

```yaml title="jellystics-rules.yml"
groups:
  - name: jellystics
    rules:
      - alert: JellysticsDown
        expr: up{job="jellystics"} == 0
        for: 5m
        annotations:
          summary: "Jellystics does not answer to Prometheus"
      - alert: ManyStreams
        expr: sum(jellystics_live_sessions{state="playing"}) > 5
        for: 10m
        annotations:
          summary: "More than 5 streams for 10 minutes"
```

## Siguientes pasos

::: cards
- [Grafana](/docs/integrations/grafana) Importa el panel listo para usar.
- [Referencia de métricas](/docs/integrations/metrics) Todas las métricas, sus etiquetas y ejemplos de PromQL.
:::
