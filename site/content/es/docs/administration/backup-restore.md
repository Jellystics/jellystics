---
title: Copia de seguridad y restauración
description: Crea, programa, descarga y restaura copias de seguridad de Jellystics, migra a un servidor nuevo y haz un volcado completo de la base de datos.
---

Tu historial de visionado es lo único que Jellystics no puede reconstruir: el catálogo vuelve con una sincronización,
las reproducciones no. Esta página muestra las dos formas de protegerlo:

| | Copia de Jellystics (JSON) | Volcado de la base de datos (`pg_dump`) |
|---|---|---|
| Se hace desde | **Ajustes → Copias**, o la tarea **Backup** | Un comando en el host |
| Contiene | Bibliotecas, títulos, temporadas, episodios, música, usuarios, **todas las reproducciones**, eventos del plugin, filas de Playback Reporting aún no importadas | **Todo**: reproducciones, catálogo, ajustes, claves API, webhooks, programaciones, sesiones |
| Se restaura en | Cualquier Jellystics, aunque ya tenga datos (fusión) | Una base de datos vacía (sustitución) |
| También lee | Copias antiguas de Jellystics y copias de **Jellystat** | — |
| Ideal para | Copias automáticas periódicas, fusionar historiales, venir de Jellystat | Migrar a un servidor nuevo, recuperación ante desastres |

::: tip Con el plugin, tienes una tercera copia
El [plugin Jellystics](/docs/plugin/sync) guarda dentro de Jellyfin su propia copia de cada reproducción que registra.
Usa una vez **Guardar el historial en el plugin** para copiar allí también las reproducciones que Jellystics registró
por sí mismo (seguimiento, importaciones).
:::

## Copias de Jellystics

![Ajustes, copias de seguridad](shot:settings-backup "La lista de copias de seguridad con el menú de acciones de una copia.")

### Crear una copia ahora

::: steps
### Abre las copias
**Ajustes → Copias**.

### Haz clic en Crear una copia
El botón muestra **Creando…** y después *Copia creada*. El nuevo archivo aparece en la lista con su fecha y su tamaño.

### Comprueba el archivo
El archivo se escribe en el contenedor, en `/app/data/backups/`, con la fecha como nombre, por ejemplo
`backup_2026-12-17 03-00-00.json`. Lístalo desde el host:

```bash
docker exec jellystics ls -lh /app/data/backups
```
:::

El archivo se escribe primero con un nombre temporal y se renombra cuando está completo: una copia que falla a mitad
nunca deja un archivo dañado.

### Programar una copia diaria

::: steps
### Abre las tareas
**Ajustes → Tareas**.

### Activa la programación de Backup
Activa **Programar** en **Backup**. El valor por defecto `0 3 * * *` se ejecuta todos los días a las 3:00 (zona
horaria del servidor).

### Guarda
Haz clic en **Guardar**. Para recibir un aviso cuando termine, añade un [webhook](/docs/integrations/webhooks) de
Discord con **Copia completada**.
:::

::: warning Solo se conservan las 5 copias más recientes
Tras cada copia nueva, Jellystics borra todos los archivos `.json` de `/app/data/backups` más allá de los 5 más
recientes (por fecha del archivo). Copia en otro sitio las copias que quieras conservar.
:::

### Sacar las copias del servidor

Las copias están en el volumen `jellystics-backup-data`, en el mismo disco que la base de datos. Cópialas en otro sitio
con regularidad:

```bash
mkdir -p ~/jellystics-backups
docker cp "jellystics:/app/data/backups/." ~/jellystics-backups/
```

o descarga una desde **Ajustes → Copias**: abre el menú **⋮** de la fila → **Descargar**.

::: danger Mantén las copias en privado
Una copia contiene el historial de visionado completo de todos los usuarios de tu servidor. Guárdala como datos
personales.
:::

### Lo que no contiene una copia

Los ajustes (URL y clave API de Jellyfin, usuarios y bibliotecas sin seguimiento), las programaciones de las tareas, las
claves API, los webhooks, las suscripciones push y las sesiones del panel. Tras restaurar en una instalación nueva,
vuelve a configurarlos y lanza una **Full Jellyfin Sync**.

También se pueden excluir tablas de las copias nuevas desde la API (`GET /api/getBackupTables`,
`POST /api/setExcludedBackupTable`). Una tabla excluida falta de verdad en el archivo: sin la tabla de reproducciones, la
copia no contiene historial.

## Restaurar una copia

Una restauración **fusiona** la copia con la base de datos actual:

- los títulos, los usuarios y las reproducciones de la copia sobrescriben las filas con el mismo id;
- las reproducciones de la copia que corresponden a una reproducción ya registrada por otra fuente (misma persona,
  mismo título, iniciada con menos de 2 minutos de diferencia, duración similar) se omiten, así que una restauración
  nunca crea duplicados;
- no se borra nada que no esté en la copia.

::: steps
### Abre las copias
**Ajustes → Copias**.

### Elige la copia
Abre el menú **⋮** de la copia → **Restaurar**.

### Confirma
El diálogo indica *Restaurar "backup_….json" sobrescribe los datos actuales.* Haz clic en **Restaurar**.

### Espera a que termine
*N filas restauradas* aparece cuando se han escrito las filas. Después, las estadísticas se actualizan en segundo
plano: dale un minuto si el historial es grande. La restauración aparece como **Import JSON Backup** en
[los registros](/docs/administration/logs).

### Vuelve a leer el plugin
Si el plugin está instalado, Jellystics vuelve a leer todo lo que registró tras una restauración (automáticamente). Su
versión de una reproducción sustituye a la restaurada.
:::

### Restaurar un archivo de otra máquina

Para restaurar una copia hecha en otro sitio (otro Jellystics, o Jellystat), pon el archivo en la carpeta de copias del
contenedor y restáuralo desde la lista:

::: steps
### Copia el archivo en el contenedor
```bash
docker cp "backup_2026-12-01 03-00-00.json" "jellystics:/app/data/backups/"
```

El usuario del contenedor (uid `10001`) debe poder leer el archivo: haz un `chmod 644` antes de copiarlo si hace falta.

### Recarga la página
**Ajustes → Copias**: el archivo aparece en la lista.

### Restáuralo
**⋮** → **Restaurar**, como antes.
:::

::: tip O súbelo
**Subir una copia** en **Ajustes → Copias** acepta un archivo `.json`: aparece en la lista, listo para restaurar, descargar
o borrar. Los archivos subidos se guardan en `/app/data/imports`, nunca sobrescriben un archivo con el mismo nombre y no
cuentan entre las 5 copias más recientes.
:::

### Si vienes de Jellystat

Una copia de Jellystat también es un archivo JSON. Restáurala del mismo modo: Jellystics reconoce el formato de
Jellystat y lee sus bibliotecas, títulos, usuarios y reproducciones. Después, lanza una **Full Jellyfin Sync** para que
el catálogo esté completo.

## Volcado completo de la base de datos

Para una copia completa (ajustes incluidos), vuelca la base de datos PostgreSQL. Con el archivo compose por defecto
(contenedor de base de datos `jellystics-db`, usuario `postgres`, base de datos `jellystics`):

::: steps
### Vuelca la base de datos
```bash
docker exec jellystics-db pg_dump -U postgres -Fc jellystics > jellystics-$(date +%F).dump
```

### Comprueba el volcado
```bash
ls -lh jellystics-*.dump
```
De unos pocos megabytes a unos cientos, según tu historial. Un archivo vacío o diminuto significa que el comando
falló: lee su error.
:::

### Restaurar un volcado en un servidor nuevo

::: steps
### Arranca solo la base de datos
En el servidor nuevo, con el mismo archivo compose:

```bash
docker compose up -d jellystics-db
```

### Restaura el volcado
```bash
docker exec -i jellystics-db pg_restore -U postgres -d jellystics --clean --if-exists < jellystics-2026-12-17.dump
```

### Arranca Jellystics
```bash
docker compose up -d
```
Usa el mismo `JWT_SECRET` que antes para conservar las sesiones del panel; con uno nuevo, todo el mundo vuelve a
iniciar sesión.

### Comprueba
Abre el panel: el historial, los ajustes y las claves API han vuelto. Si Jellyfin tiene una dirección nueva,
actualízala en **Ajustes → Configuración**.
:::

::: warning Detén Jellystics durante una restauración
Nunca restaures un volcado mientras Jellystics funciona sobre esa base de datos. Detenlo antes:
`docker compose stop jellystics`.
:::

## Siguientes pasos

::: cards
- [Tareas](/docs/administration/tasks) Programa la tarea de copia de seguridad.
- [Webhooks](/docs/integrations/webhooks) Recibe un mensaje de Discord tras cada copia.
- [Actualizar Jellystics](/docs/getting-started/update) Haz una copia antes de cada actualización.
:::
