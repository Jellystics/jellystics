---
title: Introducción
description: Qué es Jellystics, qué mide en tu servidor Jellyfin y cómo encajan sus dos partes.
---

Jellystics es un panel de estadísticas para [Jellyfin](https://jellyfin.org). Registra cada reproducción de tu
servidor y responde a las preguntas que Jellyfin no responde: *quién ve qué, cuándo, en qué dispositivo, hasta dónde y
con qué calidad de transmisión*. El historial se guarda en tu propia base de datos, durante todo el tiempo que quieras.

![Página de resumen](shot:overview "El resumen: cifras clave del periodo, tiempo de reproducción por día, cada reproducción y el reparto por biblioteca.")

## Qué ofrece

| Sección | Qué muestra |
|---|---|
| Resumen | Tiempo de reproducción, vistas, clics y usuarios activos de cualquier periodo, comparados con el anterior. |
| En directo | Quién reproduce qué en este momento, direct play o transcodificación, tasa de bits, reproducciones simultáneas. |
| Historial | Cada reproducción, en una tabla filtrable o en un calendario. |
| Bibliotecas y medios | Por biblioteca, película, serie, episodio, artista y álbum: espectadores, finalización, dónde se detiene la gente. |
| Usuarios | Estadísticas por usuario, gustos, comparaciones y resúmenes anuales. |
| Análisis, Descubrir, Reproducción | Hábitos y maratones, títulos abandonados o nunca vistos, motivos de transcodificación y calidad de la transmisión. |
| Integraciones | `/metrics` para Prometheus, un panel de Grafana, webhooks de Discord, notificaciones push en el teléfono. |

Cada cifra sigue reglas precisas y documentadas: un *clic* es cualquier reproducción, una *vista* es una reproducción
con al menos 30 segundos realmente vistos, y un título se considera *terminado* al 90 %. Consulta el
[glosario](/docs/help/glossary).

## Las dos partes

Jellystics se compone de un panel y de un plugin opcional que se ejecuta dentro de Jellyfin.

| Parte | Dónde se ejecuta | Función |
|---|---|---|
| **Jellystics** | Un contenedor Docker, junto a una base de datos PostgreSQL | Guarda el historial, calcula las estadísticas y sirve el panel, la API, `/metrics`, los webhooks y las copias de seguridad. |
| **Plugin Jellystics** | Dentro de Jellyfin 10.11 | Registra cada reproducción a partir de los propios eventos de Jellyfin, conserva una copia completa del historial y ofrece a cada usuario de Jellyfin una página **Mis estadísticas**. |

Jellystics funciona por sí solo: pide a Jellyfin las sesiones en curso cada 5 segundos. El plugin hace que los datos
sean exactos (pausas, saltos, intros omitidas, «reproducido hasta el final» tal como lo ve Jellyfin) y añade lo que el
sondeo no puede ver: elementos añadidos y eliminados de las bibliotecas, inicios de sesión y marcas de visto puestas a
mano.

::: tip Empieza por lo sencillo
Instala primero Jellystics, comprueba que aparecen las reproducciones y después añade el plugin. Jellystics pasa al
plugin por sí solo en cuanto lo detecta, y vuelve a su propio seguimiento si el plugin deja de responder.
:::

## Para quién es

- **Propietarios de servidores** que quieren saber cómo se usa su servidor, planificar el almacenamiento y detectar
  problemas de transcodificación.
- **Familias y amigos** que comparten un servidor: cada usuario de Jellyfin puede abrir su propia página **Mis
  estadísticas** desde el menú de Jellyfin, sin cuenta en Jellystics.
- **Usuarios de homelab** que ya utilizan Prometheus y Grafana.

Solo los **administradores** de Jellyfin pueden iniciar sesión en el panel. Tus datos se quedan en tu servidor:
Jellystics solo se comunica con Jellyfin, y con Internet para las funciones opcionales que actives (comprobación de
actualizaciones, Discord, notificaciones push, geolocalización por IP).

## Siguientes pasos

::: cards
- [Cómo funciona](/docs/getting-started/how-it-works) Sigue una reproducción desde *Reproducir* hasta los gráficos.
- [Requisitos](/docs/getting-started/requirements) Lo que necesitas antes de instalar.
- [Instalar Jellystics](/docs/getting-started/install) Docker Compose, paso a paso.
- [El plugin de Jellyfin](/docs/plugin/overview) Por qué y cuándo añadirlo.
:::
