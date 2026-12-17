---
title: Reproducción y transcodificación
description: "Cómo entrega tu servidor sus flujos: direct play, transcodificaciones y sus motivos, clientes, resoluciones, HDR, red y tasa de bits."
---

La página de reproducción responde a **«¿mi servidor transmite bien y, si no, por qué?»**. Una transcodificación
consume CPU o GPU y, a menudo, calidad de imagen. Esta página muestra cuántas reproducciones se transcodifican, qué
clientes las provocan y los motivos que da Jellyfin, para que corrijas la causa (un ajuste del cliente, un formato de
subtítulos, un límite de tasa de bits) en lugar de comprar hardware.

![Página Reproducción](shot:playback "Métodos de reproducción, motivos de transcodificación, resoluciones, HDR y tasa de bits de los últimos 30 días.")

## Los tres métodos de reproducción

| Método | Qué hace el servidor | Coste |
|---|---|---|
| **Direct play** (**Directo**) | Envía el archivo tal cual. | Ninguno. |
| **Direct stream** (**Directo stream**) | Reempaqueta el archivo en otro contenedor, sin cambiar los códecs. | Muy ligero. |
| **Transcodificación** | Recodifica el vídeo y/o el audio. | Pesado para el vídeo, ligero si solo es el audio. |

## Los indicadores

| Indicador | Significado |
|---|---|
| **Direct play** | Parte de las vistas reproducidas directamente. |
| **Transcodificaciones** | Parte de las vistas transcodificadas. |
| **Causa n.º 1** | El motivo de transcodificación más frecuente, con su parte de las transcodificaciones. |
| **Cliente más transcodificado** | La aplicación con la mayor parte de reproducciones transcodificadas (entre las aplicaciones con al menos 5 vistas), y esa parte. |

Con **Comparar con el período anterior** activado, los indicadores **Direct play** y **Transcodificaciones** muestran
la variación en puntos.

## Método de reproducción por día

Vistas por día repartidas por método. Un aumento repentino de las transcodificaciones un día concreto suele coincidir
con un dispositivo nuevo o una actualización de un cliente.

## Clientes y falsos inicios

**Clientes** muestra las aplicaciones con la parte de sus reproducciones que se transcodificaron. **Falsos inicios por
cliente** cuenta, por aplicación, las reproducciones detenidas antes de 30 s, con su parte transcodificada: una
aplicación con muchos falsos inicios *y* muchas transcodificaciones probablemente no consigue iniciar algunos archivos.

## Resolución realmente servida

La resolución del vídeo enviado al cliente (**4K**, **1080p**, **720p**, **SD**), para las vistas de vídeo. La nota
bajo el gráfico indica cuántas reproducciones de archivos 4K se sirvieron por debajo de 4K, por culpa del cliente o
del ancho de banda.

## HDR

**HDR nativo** (enviado en HDR), **HDR → SDR (tone mapping)** (convertido por el servidor, pesado) y **SDR**. Muchos
tone mappings indican archivos HDR reproducidos en pantallas SDR: una versión SDR del archivo, o un cliente que hace el
tone mapping por sí mismo, le ahorra mucho trabajo al servidor.

## Por qué se transcodifica

Los motivos que indica Jellyfin para cada transcodificación, con su parte. Los más habituales:

| Motivo | Causa habitual y solución |
|---|---|
| **Contenedor no compatible** | El cliente no puede leer el contenedor (a menudo MKV en un navegador). Normalmente, un direct stream poco costoso. |
| **Códec de vídeo no compatible** | HEVC o AV1 en un dispositivo antiguo. Usa una aplicación cliente que lo admita, o conserva una versión H.264. |
| **Códec de audio no compatible** | DTS o TrueHD en un televisor o un navegador. Transcodificación solo del audio: ligera. |
| **Subtítulos no compatibles (incrustados)** | Subtítulos de imagen (PGS, VobSub) o ASS con estilos incrustados en la imagen: una transcodificación completa del vídeo. Elige subtítulos SRT, o un cliente que los renderice. |
| **Tasa de bits demasiado alta** | El límite de calidad o de ancho de banda del cliente es inferior al del archivo. Sube el límite en el cliente, o revisa el límite de transmisión remota en Jellyfin. |
| **Rango de vídeo no compatible (HDR)** | HDR en una pantalla SDR: tone mapping. |

Los demás motivos (perfil, nivel, profundidad de bits, canales de audio, pista de audio externa, fallo de la
reproducción directa…) aparecen con su nombre de Jellyfin traducido.

## Vídeo o solo audio

*Una transcodificación solo del audio es ligera; una de vídeo, no.* Las transcodificaciones se reparten entre **Solo
audio**, **Solo vídeo** y **Vídeo + audio**, con la parte que usa **aceleración por hardware**. Si la mayoría de tus
transcodificaciones son solo de audio, tu servidor va bien; si la mayoría son de vídeo sin aceleración por hardware,
actívala en Jellyfin.

## Conversiones

**Conversiones** muestra los códecs de origen → salida (vídeo y audio), y **Conversiones origen → salida** presenta los
códecs de vídeo en forma de matriz: por ejemplo, HEVC → H.264 en la mayoría de las transcodificaciones.

## Local o remoto

*Parte de reproducciones por Internet.* Cada reproducción es **Red local** o **Remoto** según la dirección del cliente
que indica Jellyfin:

- las direcciones privadas (192.168.x.x, 10.x.x.x, 172.16–31.x.x, IPv6 ULA), de loopback y de enlace local son
  locales;
- todo lo demás es remoto, **incluidas las direcciones CGNAT** (100.64.0.0/10, que usa por ejemplo Tailscale).

Con credenciales de MaxMind GeoLite (consulta las
[variables de entorno](/docs/administration/environment-variables)), **Lugar (geolocalización IP)** muestra los países
y las ciudades de las reproducciones remotas. Sin ellas, las reproducciones se siguen clasificando como locales o
remotas.

::: warning ¿Todo aparece como local?
Si Jellyfin está detrás de un proxy inverso que no reenvía la dirección del cliente, Jellyfin ve a todos los clientes
con la dirección del proxy. Configura los proxies conocidos en Jellyfin (**Panel de control → Redes**) para que lea
`X-Forwarded-For`.
:::

## Tasa de bits

La distribución de las tasas de bits de las vistas (de **< 2 Mb/s** a **≥ 40 Mb/s**), con la **media** y el
**percentil 95** (el 95 % de las vistas estuvieron por debajo). Compara el percentil 95 con tu velocidad de subida para
saber si los espectadores remotos pueden ver tus mejores archivos.

## Datos recopilados desde…

Los motivos, los códecs, la red y la tasa de bits se registran con cada reproducción nueva, pero las reproducciones
antiguas (importaciones, reproducciones registradas antes de que existieran estos detalles) no los tienen. Cuando el
periodo empieza antes del primer detalle registrado, las tarjetas indican *Datos recopilados desde el…* y solo cuentan
las reproducciones que los tienen.

## Siguientes pasos

::: cards
- [En directo](/docs/dashboard/live) Sigue las transcodificaciones mientras ocurren.
- [Datos recopilados](/docs/plugin/collected-data) Qué detalles registran el plugin y el seguimiento.
:::
