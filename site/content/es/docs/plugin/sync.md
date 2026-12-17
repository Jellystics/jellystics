---
title: Sincronización con Jellystics
description: Cómo detecta Jellystics el plugin, lee sus datos cada 30 segundos, evita duplicados con su propio seguimiento y le devuelve su historial.
---

Jellystics **lee** los datos del plugin; el plugin nunca envía datos a Jellystics por su cuenta. Las únicas llamadas
que el plugin hace a Jellystics son la comprobación de estado del vínculo de **Mis estadísticas** y la transmisión de
esa página.

## Detección

Cada **30 segundos**, Jellystics llama a `GET /Jellystics/Info` en el servidor Jellyfin, con la clave API de Jellyfin
que ya usa.

| Respuesta | Qué hace Jellystics |
|---|---|
| `404` | El plugin no está instalado. La tarjeta indica **No detectado**; el seguimiento registra las reproducciones. |
| Un `schemaVersion` que Jellystics no admite | El plugin se ignora; la tarjeta muestra el esquema como no compatible. |
| Un `schemaVersion` compatible | El plugin se detecta y la sincronización se pone en marcha. |

## Leer los cambios

El plugin expone cuatro flujos: reproducciones, eventos de biblioteca, eventos de datos de usuario e inicios de sesión.
Para cada uno, Jellystics guarda un **cursor**, la última versión que leyó, y pide lo que ha cambiado desde entonces:

```http
GET /Jellystics/Plays?since=58231&limit=500
```

```json
{ "items": [ … ], "next": 58731, "hasMore": true }
```

Jellystics guarda `next` tras cada página y continúa mientras `hasMore` sea true, hasta 1000 páginas por pasada; el
resto llega en la siguiente pasada. Las reproducciones en curso reciben una nueva versión en cada punto de control del
plugin, así que se vuelven a leer a medida que crecen: una película larga se guarda mientras se reproduce, se actualiza
cada 30 segundos y se completa al detenerse.

## Quién registra las reproducciones

El plugin está **en buen estado** cuando su última sincronización correcta tiene menos de **2 minutos**.

| Estado del plugin | Quién escribe las reproducciones |
|---|---|
| **En buen estado** | El plugin. El seguimiento sigue vigilando las sesiones para la página En directo y las notificaciones, pero no escribe reproducciones. |
| **Sin sincronizar** | El seguimiento. Sus reproducciones se conservan, salvo que una reproducción terminada del plugin ya las cubra. |
| **De nuevo en buen estado** | El plugin. Sus reproducciones terminadas sustituyen a las del seguimiento que cubren. |

Cómo se eliminan los duplicados:

- tras cada página, se borra toda reproducción del seguimiento cubierta por una reproducción del plugin (mismo usuario,
  elemento y dispositivo, dentro de la reproducción del plugin con 10 segundos de margen);
- tras cada pasada, la misma comprobación se repite sobre las últimas 24 horas;
- cuando el plugin lleva más de una hora sin estar en buen estado, se cierran sus reproducciones abiertas desde hace
  más de una hora.

::: warning Mantén los relojes sincronizados
El emparejamiento compara las horas de inicio registradas por Jellyfin con las registradas por Jellystics. Si los
relojes de los dos hosts se desfasan, pueden quedar duplicados. Usa NTP en ambos.
:::

## Reinicio y resincronización

Jellystics vuelve a leerlo todo desde el principio cuando:

- el **id de base de datos** del plugin cambió, o su cursor retrocedió: la base de datos del plugin se borró, se
  sustituyó o se restauró;
- haces clic en **Resincronizar desde el plugin**;
- restauras una copia de seguridad de Jellystics.

Las escrituras son idempotentes: leer una reproducción dos veces la actualiza, nunca la duplica.

### Resincronizar desde el plugin

**Ajustes → Configuración → Plugin Jellystics → Resincronizar desde el plugin** vuelve a leer todas las reproducciones
y eventos que registró el plugin. Úsalo tras restaurar una copia de seguridad, o si sospechas que faltan
reproducciones. No se pierde nada: las reproducciones ya sincronizadas se actualizan y una reproducción registrada dos
veces (por el seguimiento o una importación y por el plugin) se sustituye por la versión del plugin.

## Guardar el historial en el plugin

Si usabas Jellystics antes de instalar el plugin, sus reproducciones más antiguas solo existen en Jellystics.
**Guardar el historial en el plugin** las copia en la base de datos del plugin, para que el plugin contenga todo tu
historial.

::: steps
### Inicia el guardado

En Jellystics, abre **Ajustes → Configuración → Plugin Jellystics** y haz clic en **Guardar el historial en el
plugin**.

### Sigue el progreso

La tarjeta muestra `enviadas / total reproducciones enviadas`. Jellystics envía, en orden y en lotes de 500, las
películas, los episodios y las pistas que tienen un usuario, un elemento y una fecha de inicio.

### Lee el resultado

Cuando termina, la tarjeta muestra cuántas reproducciones se **añadieron**, cuántas estaban **ya presentes** y cuántas
se **rechazaron**.
:::

- El plugin las guarda con el origen `import-jellystics` y omite los ids que ya tiene: volver a lanzarlo no supone
  ningún riesgo.
- El progreso se guarda tras cada lote. Tras un error o un reinicio de Jellystics, **Reanudar el guardado** continúa
  donde se detuvo.
- Las reproducciones vuelven a Jellystics mediante la sincronización normal y se emparejan con las filas existentes:
  sin duplicados.

## El vínculo de Mis estadísticas

Tras cada sincronización correcta, Jellystics comprueba que el plugin conoce su dirección y su secreto, y se los envía
(`POST /Jellystics/Link`) cuando:

- el plugin no está vinculado;
- el plugin tiene otra dirección, o un secreto con otra huella;
- el plugin indica que su secreto fue rechazado (como máximo cada 5 minutos).

La dirección es `JELLYSTICS_PUBLIC_URL`, o la detectada automáticamente `http://<IP>:<PORT>`. Un vínculo fallido se
reintenta al cabo de 30 segundos y después espera cada vez más tras cada fallo, hasta 30 minutos; un vínculo fallido
nunca detiene la sincronización de los datos.

Consulta [configurar el plugin](/docs/plugin/configuration#la-direccion-de-jellystics) para elegir la dirección, y
[Mis estadísticas](/docs/plugin/my-statistics) para la transmisión.

## Calidad de los datos

**Ajustes → Configuración → Calidad de los datos** muestra de dónde vienen las reproducciones de un periodo y qué
capturó cada fuente.

| Fuente | Precisión |
|---|---|
| Plugin Jellystics | Exacta: eventos de reproducción de Jellyfin (inicio, pausas, saltos, parada). |
| Seguimiento Jellystics | Sesiones consultadas cada 5 s: tiempo de reproducción preciso a unos segundos. |
| Importaciones Playback Reporting | Hora de inicio aproximada, sin pausas; las duraciones imposibles se reparan. |
| Otras importaciones | Por ejemplo, el historial de Jellystics que vuelve del plugin: como mucho, la precisión del seguimiento. |
| Copia restaurada | Filas restauradas sin su origen: precisión desconocida. |

La tarjeta también indica desde cuándo existen datos del plugin, cuántas duraciones importadas se repararon y cuántas
reproducciones no tienen una fecha utilizable (se excluyen de todas las estadísticas).

## Siguientes pasos

::: cards
- [Mis estadísticas](/docs/plugin/my-statistics) La página que recibe cada usuario.
- [API del plugin](/docs/plugin/api) Las rutas que usa la sincronización.
:::
