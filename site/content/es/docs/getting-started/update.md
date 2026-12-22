---
title: Actualizar
description: Actualiza Jellystics y su plugin, fija una versión y entiende qué ocurre con tus datos durante una actualización.
---

Actualizar Jellystics consiste en descargar una imagen más reciente y volver a crear el contenedor. Tu historial está
en el volumen de PostgreSQL y se conserva; los cambios de la base de datos se aplican automáticamente al arrancar la
nueva versión.

## Saber cuándo sale una actualización

**Ajustes → Acerca de** muestra la **Versión instalada** y la **Última versión**, con **Buscar actualizaciones**.
Cuando hay una versión más reciente, indica **Actualización disponible**, y **Descargar la actualización** abre la
última versión en GitHub, con sus notas.

![Ajustes Acerca de](shot:settings-about "Ajustes → Acerca de: la versión instalada, la última versión publicada y enlaces.")

## Actualizar Jellystics

::: steps
### Crea una copia de seguridad

Abre **Ajustes → Copias** y haz clic en **Crear una copia**. Si algo sale mal, podrás restaurarla. Consulta
[copia de seguridad y restauración](/docs/administration/backup-restore) para saber qué contiene una copia.

### Descarga la nueva imagen

En la carpeta de tu `docker-compose.yml`:

```bash
docker compose pull
```

### Vuelve a crear los contenedores

```bash
docker compose up -d
```

Compose solo vuelve a crear los contenedores cuya imagen ha cambiado. Jellystics se detiene unos segundos; las
reproducciones en curso se recuperan en la siguiente consulta, o las conserva el plugin si está instalado.

### Revisa los registros y la versión

```bash
docker compose logs --tail 50 jellystics
```

Los registros terminan con `Jellystics listening on :3000`. **Ajustes → Acerca de** muestra la nueva **Versión
instalada** y *Al día*.

### Limpia las imágenes antiguas (opcional)

```bash
docker image prune
```
:::

## Desde la versión 1.8.0 o anterior

Revisa estos puntos antes de descargar una versión más nueva:

- **El contenedor ya no se ejecuta como root.** Jellystics se ejecuta ahora con el uid `10001` y se apropia de
  `/app/data` (volumen o carpeta montada) en el primer arranque. Los archivos que lee, como los certificados TLS de la
  base de datos, deben poder leerlos ese usuario. Un archivo compose con `user:` (o `docker run --user`) no se modifica.
- **Un `POSTGRES_PASSWORD` vacío** hacía que se usara la base con el nombre de `POSTGRES_USER` (normalmente `postgres`)
  en lugar de `POSTGRES_DB`. Si tu base de datos no tiene contraseña, define `POSTGRES_DB: postgres`, o Jellystics
  arrancará con una base vacía.
- **PostgreSQL 18.7** sustituye a 18.1 en el archivo compose. Es una versión menor: cambia la etiqueta y ejecuta
  `docker compose up -d`; los datos se conservan.
- **El `docker-compose.yml` del repositorio** publica ahora PostgreSQL solo en `127.0.0.1`. Cambia esa línea si otra
  máquina debe llegar a la base de datos.

## Etiquetas de imagen

| Etiqueta | Contenido | Úsala cuando |
|---|---|---|
| `latest` | La última versión estable. | Quieres actualizar con `docker compose pull`. |
| `v1.7.0` (cualquier etiqueta de versión) | Exactamente esa versión. | Quieres elegir cuándo actualizar. Cambia la etiqueta en el archivo compose y después descarga la imagen. |
| `beta` | La última beta o versión candidata. | Quieres probar lo que viene. No para tu servidor principal. |

```yaml title="docker-compose.yml (versión fijada)"
  jellystics:
    image: ghcr.io/jellystics/jellystics:v1.7.0
```

Las versiones y sus notas están en [GitHub](https://github.com/Jellystics/Jellystics/releases).

::: warning No actualices PostgreSQL cambiando su etiqueta
La imagen `postgres:18.7` es el servidor de la base de datos. Una nueva versión **mayor** de PostgreSQL (19, 20…) no
puede leer los archivos de la anterior: cambiar la etiqueta dejaría la base de datos ilegible. Mantén la etiqueta del
archivo compose salvo que una nota de versión indique lo contrario.
:::

## Actualizar el plugin

Jellyfin muestra las actualizaciones de los plugins en **Panel de control → Complementos**. Instala la actualización y
reinicia Jellyfin. Mientras Jellyfin se reinicia, Jellystics marca el plugin como sin sincronizar al cabo de 2 minutos
y registra las reproducciones por sí mismo; vuelve al plugin en cuanto este responde. Detalles:
[instalar el plugin](/docs/plugin/install#actualizar-el-plugin).

::: tip Actualiza los dos
Las nuevas versiones de Jellystics pueden usar datos que solo envían las versiones recientes del plugin. Cuando
actualices uno, comprueba si el otro también tiene una actualización. La tarjeta del plugin en **Ajustes →
Configuración** muestra la versión del plugin y su **Esquema de API**; si el esquema no es compatible, la tarjeta lo
indica.
:::

## Siguientes pasos

::: cards
- [Copia de seguridad y restauración](/docs/administration/backup-restore) Guarda una copia de tu historial.
- [Solución de problemas](/docs/help/troubleshooting) Si algo parece incorrecto tras una actualización.
:::
