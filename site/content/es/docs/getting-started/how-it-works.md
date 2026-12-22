---
title: Cómo funciona
description: El recorrido de una reproducción desde que alguien pulsa Reproducir hasta que aparece en un gráfico, en Prometheus y en la página del propio usuario.
---

No necesitas esta página para instalar Jellystics, pero explica la mayor parte de lo que verás después: por qué una
reproducción aparece unos segundos después de empezar, por qué el plugin importa y por qué el ajuste de zona horaria
es importante.

## Visión general

```txt title="Flujo de datos"
                    ┌──────────────────────── Servidor Jellyfin ────────────────────────┐
  Apps de Jellyfin  │  eventos de reproducción ──► plugin Jellystics ──► jellystics.db  │
  (TV, teléfono,  ──┤                                                    (SQLite)       │
   navegador…)      │  /Sessions (reproducciones en curso)                              │
                    └────────────┬──────────────────────────────────┬───────────────────┘
                                 │ cada 5 s (seguimiento)           │ cada 30 s (sincronización del plugin)
                                 ▼                                  ▼
                    ┌─────────────────────────────── Jellystics ──────────────────────────┐
                    │   una tabla de reproducciones (PostgreSQL) ──► estadísticas en SQL  │
                    └───────┬───────────────┬────────────────┬─────────────────┬──────────┘
                            ▼               ▼                ▼                 ▼
                          Panel         /metrics      Webhooks, notif.   Mis estadísticas
                     (administradores) (Prometheus)        push          (vía el plugin)
```

## 1. Registrar una reproducción

Jellystics tiene dos registradores. Solo uno escribe reproducciones a la vez.

| | Seguimiento integrado | Plugin Jellystics |
|---|---|---|
| Se ejecuta en | Jellystics | Jellyfin |
| Cómo | Consulta `/Sessions` de Jellyfin cada **5 segundos** | Recibe en tiempo real los eventos de reproducción de Jellyfin (inicio, progreso, parada) |
| Tiempo de reproducción | Preciso a unos segundos | Exacto |
| Pausas, saltos, tiempo saltado | Pausas excluidas | Contados, con el tiempo saltado |
| «Reproducido hasta el final» | Estimado (detenido a ≥ 90 % de la duración) | Lo indica Jellyfin |
| Si Jellystics está detenido | No se registra nada mientras tanto | No se pierde nada: el plugin sigue registrando |
| Eventos de biblioteca, inicios de sesión, marcas de visto | – | Registrados |

Ambos aplican la misma contabilidad: el tiempo visto nunca supera el tiempo real transcurrido, y las pausas, el búfer y
los retrocesos no suman nada. Solo se siguen películas, episodios y pistas de música; los tráileres, los extras y las
canciones temáticas se ignoran.

Cuando el plugin está **en buen estado** (respondió hace menos de 2 minutos), se encarga de las reproducciones y el
seguimiento solo vigila las sesiones para la página En directo y las notificaciones. Cuando el plugin deja de
responder, el seguimiento toma el relevo automáticamente, y los duplicados se eliminan cuando el plugin vuelve.
Detalles: [Seguimiento de las reproducciones](/docs/plugin/tracking) y
[Sincronización con Jellystics](/docs/plugin/sync).

## 2. Bibliotecas, elementos y usuarios

Jellystics también copia tu catálogo y tus usuarios desde la API de Jellyfin, para poder mostrar pósteres, duraciones,
series y temporadas, y los elementos que nunca se han visto:

- **Full Jellyfin Sync**: todas las bibliotecas, elementos, temporadas, episodios, pistas y usuarios. Está pensada para
  ejecutarse cada noche (consulta [Tareas](/docs/administration/tasks)).
- **Recently Added Sync**: solo los elementos más recientes de cada tipo en cada biblioteca. Desactivada por defecto;
  actívala para ver los elementos nuevos en menos de una hora.

::: note
Un usuario existe en Jellystics después de una sincronización completa. Ejecútala una vez justo después de instalar, y
de nuevo después de crear usuarios en Jellyfin si no quieres esperar a la noche:
[primeros pasos](/docs/getting-started/first-steps).
:::

## 3. De las reproducciones a las estadísticas

Todas las reproducciones, sea cual sea su origen, acaban en una única tabla. Cada estadística se calcula a partir de
ella en SQL al abrir una página, de modo que el panel, la API y `/metrics` siempre coinciden.

| Noción | Regla |
|---|---|
| Clic | Cualquier reproducción registrada. |
| Vista | Una reproducción con al menos **30 segundos** realmente vistos. |
| Tiempo de reproducción | Suma del tiempo visto de todas las reproducciones. |
| Finalización | Hasta dónde llegó la reproducción respecto a la duración, por usuario, título y día. |
| Terminado | Finalización de al menos el **90 %**, o el «reproducido hasta el final» de Jellyfin para las reproducciones medidas por el plugin. |
| Maratón | Al menos **3 episodios distintos** de una misma serie por un mismo usuario en un mismo día. |

Los días, las horas y los días de la semana se calculan en la zona horaria definida con la variable `TZ`. Sin ella,
todo está en UTC. La lista completa de definiciones está en el [glosario](/docs/help/glossary).

## 4. Adónde van los datos

- El **panel** es para los administradores de Jellyfin. Lee la API HTTP `/api/v2` y recibe las sesiones en directo por
  un WebSocket.
- **Prometheus** lee [`/metrics`](/docs/integrations/metrics) con una clave API.
- Los **webhooks de Discord** y las **notificaciones push** te avisan de tareas, copias de seguridad y reproducciones:
  [webhooks](/docs/integrations/webhooks), [notificaciones push](/docs/integrations/push-notifications).
- **Cada usuario de Jellyfin** abre **Mis estadísticas** desde el menú de Jellyfin. El navegador solo habla con
  Jellyfin; el plugin transmite la petición a Jellystics con un secreto compartido:
  [Mis estadísticas](/docs/plugin/my-statistics).

## Siguientes pasos

::: cards
- [Requisitos](/docs/getting-started/requirements) Comprueba lo que necesitas.
- [Instalar Jellystics](/docs/getting-started/install) Ejecútalo con Docker Compose.
:::
