---
title: Claves API
description: Crea, usa, renueva y elimina las claves API que permiten a Prometheus y a otras herramientas leer las métricas de Jellystics.
---

Una clave API permite a una herramienta leer Jellystics sin iniciar sesión. Hoy las claves API abren una sola puerta:
el endpoint de Prometheus `/metrics`. La API de estadísticas que usa el panel requiere, en cambio, un administrador
con la sesión iniciada (consulta la [API HTTP](/docs/reference/http-api)).

![Ajustes, claves API](shot:settings-apikeys "Las claves API con su nombre y su fecha de creación.")

## Crear una clave

::: steps
### Abre las claves API
**Ajustes → Claves API**.

### Haz clic en Crear una clave API
Dale un **Nombre** que diga quién la usa, por ejemplo `prometheus` o `grafana-cloud`. Haz clic en **Crear**.

### Copia la clave ahora
El diálogo **Clave API creada** muestra la clave completa, una cadena hexadecimal de 64 caracteres. Haz clic en
**Copiar la clave** y guárdala en tu gestor de contraseñas o en el secreto de Prometheus. *Copia esta clave ahora y
guárdala en un lugar seguro.*

### Comprueba que funciona
Desde una máquina que pueda llegar a Jellystics:

```bash
curl -s -o /dev/null -w "%{http_code}\n" \
  -H "Authorization: Bearer 3f9a…your-key…c21e" \
  http://jellystics:3000/metrics
```

`200` significa que la clave funciona. `401` significa que la clave es incorrecta o falta.
:::

Crear una clave escribe una entrada *Create API Key* en [los registros](/docs/administration/logs) y puede avisar a un
[webhook](/docs/integrations/webhooks) de Discord (**Clave API creada**).

## Usar una clave

Envíala como token bearer:

```http
GET /metrics HTTP/1.1
Host: jellystics:3000
Authorization: Bearer <key>
```

Para Prometheus:

```yaml title="prometheus.yml"
scrape_configs:
  - job_name: jellystics
    scrape_interval: 60s
    static_configs:
      - targets: ['jellystics:3000']
    authorization:
      credentials: <key>
```

La configuración completa, con Grafana, está en [Prometheus](/docs/integrations/prometheus).

::: warning Sin clave no hay métricas
`/metrics` siempre requiere una clave. Si aún no se ha creado ninguna, todas las peticiones reciben `401`.
:::

## Crear una clave sin el panel

Con `DISABLE_DASHBOARD=true` no hay página de ajustes. Define en su lugar `METRICS_API_KEY`: en cada arranque,
Jellystics añade ese valor como clave con el nombre `metrics` si aún no existe. Genera un valor robusto:

```bash
openssl rand -hex 32
```

```yaml title="docker-compose.yml"
    environment:
      METRICS_API_KEY: "9c1e…64 hex characters…7b0d"
```

Quitar la variable más adelante no borra la clave: elimínala desde **Ajustes → Claves API** si el panel está activado.

## Renovar una clave

::: steps
### Crea la clave nueva
Crea una clave llamada, por ejemplo, `prometheus-2027`.

### Actualiza la herramienta
Pon la clave nueva en Prometheus y recárgalo. Comprueba que el destino está **UP**.

### Elimina la clave antigua
De vuelta en **Ajustes → Claves API**, abre el menú **⋮** de la clave antigua → **Eliminar**. *Dejará de funcionar de
inmediato.*
:::

## Eliminar una clave

**⋮** → **Eliminar** → confirma. Cualquier herramienta que la siga usando recibe `401` a partir de la siguiente
petición. Se puede avisar a un webhook de Discord (**Clave API eliminada**).

## Buenas prácticas

- Una clave por herramienta: puedes revocar una sin romper las demás.
- Mantén `/metrics` en tu red local, o detrás de tu proxy inverso con TLS. La clave viaja en una cabecera: nunca la
  envíes por HTTP simple a través de Internet.
- Las claves se guardan en la base de datos de Jellystics y se incluyen en un volcado de la base de datos, no en una
  copia JSON de Jellystics.

## Siguientes pasos

::: cards
- [Prometheus](/docs/integrations/prometheus) Lee las métricas.
- [Grafana](/docs/integrations/grafana) Importa el panel listo para usar.
:::
