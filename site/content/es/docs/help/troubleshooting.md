---
title: Solución de problemas
description: Síntomas, causas y soluciones de los problemas que se encuentran con Jellystics, desde los errores de arranque hasta las reproducciones que faltan y la página En directo.
---

Cada entrada indica el **síntoma** que ves, su **causa** y la **solución**. La mayoría de las respuestas empiezan por
el registro del contenedor:

```bash
docker logs jellystics --tail 100
```

Consulta [registros](/docs/administration/logs) para saber cómo leerlo.

## Arranque

### El contenedor se detiene al instante con `config: JWT_SECRET is required`

**Causa.** `JWT_SECRET` no está definida, o está vacía.

**Solución.** Añádela al bloque `environment:` del servicio `jellystics`, con un valor aleatorio largo
(`openssl rand -hex 32`), y ejecuta `docker compose up -d`.

### `database: open db: … connection refused` o `no such host`

**Causa.** Jellystics no llega a PostgreSQL: el contenedor de la base de datos aún no ha arrancado, `POSTGRES_IP` es
incorrecta o los dos contenedores no están en la misma red Docker.

**Solución.**

1. `docker compose ps`: `jellystics-db` debe estar **healthy**. Conserva `depends_on: … condition: service_healthy`
   en el archivo compose para que Jellystics lo espere.
2. `POSTGRES_IP` debe ser el nombre del servicio de la base de datos (`jellystics-db` en el archivo por defecto), no
   `localhost`: dentro de un contenedor, `localhost` es el propio contenedor.
3. Reinicia: `docker compose up -d`.

### `password authentication failed for user "postgres"`

**Causa.** `POSTGRES_PASSWORD` es distinta en los dos contenedores. PostgreSQL solo lee su contraseña la **primera
vez** que crea su volumen: cambiarla después en el archivo compose no tiene ningún efecto sobre la base de datos.

**Solución.** Vuelve a poner la contraseña original en el servicio `jellystics`, o cámbiala dentro de PostgreSQL:

```bash
docker exec -it jellystics-db psql -U postgres -c "ALTER USER postgres PASSWORD 'new-password';"
```

### `Error: Secret file '/run/secrets/…' does not exist`

**Causa.** Una variable `FILE__` apunta a un archivo que no está montado en el contenedor.

**Solución.** Revisa el bloque `secrets:` del servicio y la ruta. Consulta las
[variables de entorno](/docs/administration/environment-variables).

### `migrate: …` y el contenedor se reinicia

**Causa.** Una migración de la base de datos falló al arrancar, normalmente en una base de datos restaurada a mano o
modificada fuera de Jellystics.

**Solución.** Deja la base de datos tal cual, anota la línea de error completa y abre una incidencia (**Ajustes →
Acerca de → Abrir una incidencia** en una instancia que funcione, o en GitHub). Restaura tu último
[volcado](/docs/administration/backup-restore) para volver a un estado que funcione.

### El contenedor está **unhealthy**

**Causa.** La comprobación de estado llama a `/auth/isConfigured` cada minuto. Responde `503` cuando la base de datos
es inaccesible.

**Solución.** La misma que para los errores de base de datos anteriores. Revisa también
`docker logs jellystics-db`.

## Configuración e inicio de sesión

### *No se pudo conectar con Jellyfin* en la página de configuración

**Causa.** La URL es la que usa *tu navegador*, pero Jellystics se conecta desde dentro de su contenedor.

**Solución.** Introduce una dirección que el contenedor pueda alcanzar:

| Dónde se ejecuta Jellyfin | URL que introducir |
|---|---|
| Mismo archivo compose o misma red Docker | `http://jellyfin:8096` (el nombre del servicio o del contenedor) |
| Misma máquina, fuera de Docker o en otra red | `http://192.168.1.10:8096` (la IP de red local de la máquina) |
| Otra máquina | Su IP de red local o su dirección HTTPS |

`http://localhost:8096` nunca funciona desde dentro del contenedor. Compruébalo desde el propio contenedor:

```bash
docker exec jellystics wget -qO- http://jellyfin:8096/System/Info/Public
```

### *Usuario o contraseña no válidos*

**Causa.** Jellyfin rechazó las credenciales. **Solución.** Inicia sesión en la aplicación web de Jellyfin con las
mismas credenciales para comprobarlas.

### *Se requiere acceso de administrador*

**Causa.** Solo los administradores de Jellyfin pueden usar el panel. **Solución.** Usa una cuenta de administrador.
Los demás usuarios tienen la página [Mis estadísticas](/docs/plugin/my-statistics) dentro de Jellyfin.

### *Servidor Jellyfin inaccesible* al iniciar sesión

**Causa.** Jellystics no llega a la URL de Jellyfin guardada en sus ajustes (Jellyfin detenido, dirección cambiada).

**Solución.** Arranca Jellyfin, o corrige la dirección en **Ajustes → Configuración** desde una sesión que siga
funcionando. Si no puedes iniciar sesión en absoluto, consulta la entrada siguiente.

### Cambié la dirección de Jellyfin y ya no puedo iniciar sesión

**Causa.** El inicio de sesión pasa por la URL de Jellyfin guardada, que ahora es incorrecta.

**Solución.** Actualízala en la base de datos y reinicia:

```bash
docker exec -it jellystics-db psql -U postgres -d jellystics \
  -c "UPDATE app_config SET \"JF_HOST\" = 'http://192.168.1.10:8096';"
docker compose restart jellystics
```

### Se cierra mi sesión cada vez que se reinicia el contenedor

**Causa.** `JWT_SECRET` cambia en cada arranque (por ejemplo, un valor generado por un script).

**Solución.** Usa un valor fijo en el archivo compose o un secreto de Docker.

### Se cierra mi sesión al cabo de unos minutos

**Causa.** Jellyfin revocó el token de la sesión: se eliminó el dispositivo *Jellystics (…)* en **Jellyfin → Panel de
control → Dispositivos**, o el usuario perdió el rol de administrador o se desactivó. Jellystics lo comprueba cada 5
minutos.

**Solución.** Vuelve a iniciar sesión. Consulta [inicio de sesión y sesiones](/docs/administration/sign-in-and-sessions).

### Errores con **Reintentar** por todas partes, *session check unavailable, retry later*

**Causa.** La base de datos es inaccesible. La sesión se conserva a propósito: no se cierra tu sesión.

**Solución.** Revisa el contenedor de la base de datos. El panel vuelve por sí solo en cuanto está disponible.

## Reproducciones y estadísticas

### No se registra ninguna reproducción

Haz estas comprobaciones en orden:

1. **¿Jellystics ve la reproducción?** Inicia un vídeo y abre **En directo**. Si no aparece nada, Jellystics no puede
   leer las sesiones de Jellyfin. Revisa la URL de Jellyfin y la **Clave API** en **Ajustes → Configuración** con
   **Probar la conexión**.
2. **¿El usuario está sin seguimiento?** **Ajustes → Configuración → Seguimiento**: el interruptor del usuario debe
   estar activado.
3. **¿Es una película, un episodio o una pista?** Los tráileres, los extras, las canciones temáticas, la TV en directo
   y los vídeos caseros no se registran.
4. **¿El plugin está «Sin sincronizar»?** Mientras tanto registra el seguimiento integrado, así que las reproducciones
   deberían aparecer igualmente. Revisa las líneas `[plugin-sync]` del registro.
5. **¿Duró 30 segundos?** Una reproducción más corta se registra como **clic**, no como vista: no aparece con **Solo
   vistas** activado y no cuenta en las vistas.

### Las cifras son distintas de las de Playback Reporting de Jellyfin

**Causa.** Las definiciones son distintas. Jellystics cuenta el tiempo realmente visto (pausas excluidas), separa los
clics de las vistas (30 s) y cuenta la finalización una vez por persona, título y día. Consulta el
[glosario](/docs/help/glossary).

### Los días y las horas están desplazados una o dos horas

**Causa.** `TZ` no está definida, así que Jellystics calcula en UTC. El registro indica `TZ is not set: …`.

**Solución.** Define `TZ`, por ejemplo `TZ: Europe/Madrid`, y vuelve a crear el contenedor. Todo el historial se
muestra al momento en la nueva zona horaria.

### Las bibliotecas están vacías, o falta una biblioteca nueva

**Causa.** El catálogo viene de la **Full Jellyfin Sync**, que se ejecuta a medianoche. Solo se sincronizan las
bibliotecas de tipo películas, series y música.

**Solución.** Ejecútala ahora: **Ajustes → Tareas → Full Jellyfin Sync → Ejecutar**, o <kbd>Ctrl</kbd> <kbd>K</kbd> →
**Sincronizar**. La salida de la tarea indica *Skipping library … (type "…" not tracked)* para los demás tipos.

### La sincronización nocturna nunca se ejecuta

**Causa.** En una instalación nueva, las programaciones solo se activan cuando se ha guardado algún ajuste de tarea.

**Solución.** **Ajustes → Tareas → Full Jellyfin Sync → Guardar**. El registro indica entonces
`[scheduler] scheduled "Full Jellyfin Sync" with expression "0 0 * * *"`.

### Una tarea no hace nada cuando hago clic en Ejecutar

**Causa.** Hay otra tarea en curso: Jellystics ejecuta una a la vez y omite las demás.

**Solución.** Espera a que desaparezca la etiqueta **En curso** y vuelve a ejecutarla.

### Faltan los pósteres

**Causa.** Los pósteres se obtienen de Jellyfin a través de Jellystics con la clave API del servidor. Una clave
incorrecta o eliminada, o un Jellyfin inaccesible, deja los pósteres en blanco.

**Solución.** **Ajustes → Configuración → Probar la conexión** con la clave, y después **Guardar**.

### Todas las reproducciones aparecen como locales (o como remotas)

**Causa.** La dirección viene de Jellyfin. Si Jellyfin está detrás de un proxy inverso en el que no confía, ve a todos
los clientes como el proxy.

**Solución.** En Jellyfin, **Panel de control → Redes**, añade el proxy a los proxies conocidos. Ten en cuenta que
Tailscale y las demás direcciones CGNAT (100.64.0.0/10) cuentan como remotas.

### *Datos recopilados desde el…* en una tarjeta

**No es un error.** La tarjeta usa detalles que solo se registran en las reproducciones recientes (tasa de bits, red,
motivos de transcodificación). Las reproducciones anteriores a esa fecha, y la mayoría de las importaciones, no los
tienen.

### La finalización muestra **—**

**Causa.** Se desconoce la duración del título (aún no sincronizado), o la reproducción sigue en curso (plugin).

**Solución.** Lanza una **Full Jellyfin Sync**; espera a que termine la reproducción.

## Plugin y Mis estadísticas

### La tarjeta del plugin indica **No detectado**

**Causa.** El plugin no está instalado, Jellyfin no se reinició tras instalarlo, o Jellystics no llega a Jellyfin con
su clave API.

**Solución.** Sigue [instalar el plugin](/docs/plugin/install), reinicia Jellyfin y espera 30 segundos. El registro
indica `[plugin-sync] Jellystics plugin … detected`.

### La tarjeta del plugin indica **Sin sincronizar**

**Causa.** Ninguna sincronización correcta desde hace más de 2 minutos. Mientras tanto, el seguimiento registra las
reproducciones.

**Solución.** Lee las líneas `[plugin-sync]` del registro y el **Último error** de la tarjeta. *incompatible plugin
schema version* significa que Jellystics y el plugin están demasiado desfasados: actualiza los dos. Consulta
[sincronización](/docs/plugin/sync).

### *Jellystics inaccesible desde Jellyfin* (Mis estadísticas)

**Causa.** El plugin no llega a la dirección que le envió Jellystics (**Dirección enviada al plugin** en la tarjeta),
normalmente una IP de una red Docker detectada automáticamente.

**Solución.** Define `JELLYSTICS_PUBLIC_URL` con una dirección que el servidor Jellyfin pueda alcanzar, por ejemplo
`http://192.168.1.20:3000`, y vuelve a crear el contenedor. Consulta [Mis estadísticas](/docs/plugin/my-statistics).

### Un usuario ve *Tus estadísticas están en camino*

**Causa.** Jellystics aún no conoce esta cuenta de Jellyfin (un usuario nuevo).

**Solución.** Espera a la siguiente **Full Jellyfin Sync**, o ejecútala ahora.

## Página En directo

### En directo se queda vacía o congelada, el resto funciona

**Causa.** El WebSocket (`/socket.io/`) no pasa por el proxy inverso.

**Solución.** Reenvía las cabeceras `Upgrade` y `Connection`. Consulta
[proxy inverso](/docs/administration/reverse-proxy).

## Copias de seguridad e importaciones

### *Error al subir* o `413 Request Entity Too Large`

**Causa.** El proxy inverso limita el tamaño de la petición (1 MB por defecto en nginx).

**Solución.** Aumenta `client_max_body_size`. Consulta [proxy inverso](/docs/administration/reverse-proxy).

### Una copia subida no aparece en la lista

**Causa.** En esta versión, **Subir una copia** guarda el archivo fuera de la lista.

**Solución.** Cópialo en la carpeta de copias: `docker cp "my-backup.json" "jellystics:/app/data/backups/"`, recarga
y después **Restaurar**. Consulta [copia de seguridad y restauración](/docs/administration/backup-restore).

### Han desaparecido copias antiguas

**Causa.** Tras cada copia nueva, solo se conservan los 5 archivos más recientes de `/app/data/backups`.

**Solución.** Copia las copias de seguridad fuera del servidor con regularidad.

## Prometheus

### `/metrics` responde 401

**Causa.** Falta la cabecera `Authorization: Bearer <key>`, la clave es incorrecta o aún no se ha creado ninguna clave
API.

**Solución.** Crea una clave en **Ajustes → Claves API** (o define `METRICS_API_KEY`). Consulta
[claves API](/docs/administration/api-keys).

### `/metrics` responde 503

**Causa.** La base de datos es inaccesible. **Solución.** Revisa el contenedor de la base de datos.

## ¿Sigues bloqueado?

Abre una incidencia en GitHub con la versión, los pasos y las líneas de registro relevantes. Consulta qué incluir en
[registros](/docs/administration/logs).
