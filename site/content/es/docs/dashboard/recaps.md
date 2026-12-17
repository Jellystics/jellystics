---
title: Resúmenes anuales y mensuales
description: Un resumen anual o mensual de una persona, al estilo de «Wrapped»: horas, favoritos, récords y una clasificación.
---

Un resumen responde a **«¿cómo fue mi año (o mi mes) en el servidor?»**. Resume a una persona durante un año natural
o un mes natural: horas totales, series, películas y artistas favoritos, récords y cómo evolucionó su clasificación.
Enséñaselo a tu familia a finales de diciembre.

![Resumen anual](shot:recap "El resumen 2026 de un usuario.")

## Abrir un resumen

- Desde una página de usuario, haz clic en **Resumen 2026** (el año en curso), arriba a la derecha.
- Desde la dirección: `/users/<id>/recap/2026` para un año, `/users/<id>/recap/2026-11` para un mes.

El selector bajo el título alterna entre el año y sus tres últimos meses (nunca en el futuro). Un resumen tiene sus
propias fechas: el selector de periodo está oculto. Los meses y los años empiezan a medianoche en la zona horaria del
servidor.

## Qué muestra

**El titular**: las horas reproducidas y, después, *«de reproducción, es decir 9 días completos · 412 vistas · 187 días
activos»*. Los «días completos» son el tiempo de reproducción dividido entre 24 horas.

**Top series**, **Top películas**, **Top artistas**: los 5 favoritos del periodo. Las series y los artistas se
clasifican por tiempo; las películas, por vistas. Haz clic en uno para abrir su página.

**Por mes** (resumen anual) o **Por día** (resumen mensual): horas reproducidas por mes o por día. La barra con más
actividad aparece resaltada.

**Récords**

| Récord | Significado |
|---|---|
| **Mes récord** / **Día récord** | El mes o el día con más horas. |
| **Maratón récord** | El mayor número de episodios de una serie vistos en un día, con la serie y la fecha. |
| **Racha más larga** | La serie más larga de días consecutivos con al menos una vista. |

**Descubrimiento de artistas**: por mes o por día, los artistas que esta persona escuchó **por primera vez**.

**Clasificación con evolución**: los 10 títulos más vistos del periodo con su puesto en el periodo anterior (el año o
el mes previo): **sube**, **baja**, **igual**, o **nuevo** cuando el título no se había reproducido antes.

## Errores

- **Periodo no válido** con *Usa un año (2026) o un mes (2026-11)*: la dirección no contiene un periodo válido.
- **Usuario no encontrado**: el id de usuario es desconocido. Abre el resumen desde la página del usuario.
- **Nada en este periodo**: no hay ninguna reproducción registrada en ese año o mes.

::: tip Para todos los usuarios de Jellyfin, no solo los administradores
El resumen es una página del panel, así que solo lo ven los administradores. Tus usuarios pueden seguir sus propias
cifras con la página [Mis estadísticas](/docs/plugin/my-statistics) del plugin, dentro de Jellyfin.
:::

## Siguientes pasos

::: cards
- [Usuarios](/docs/dashboard/users) La página completa de una persona.
- [Análisis](/docs/dashboard/insights) Cómo ve la casa entera.
:::
