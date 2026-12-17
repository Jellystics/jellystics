---
title: Primer inicio de sesión
description: Conecta Jellystics a tu servidor Jellyfin con una clave API e inicia sesión con una cuenta de administrador de Jellyfin.
---

La primera vez que abres Jellystics, una configuración en dos pasos pregunta cómo llegar a Jellyfin y después quién
eres. Solo ocurre una vez: la dirección del servidor y la clave se guardan en la base de datos.

::: steps
### Crea una clave API en Jellyfin

Jellystics lee tus bibliotecas, usuarios y sesiones con una clave API de Jellyfin, un token que no depende de ninguna
cuenta de usuario.

1. Abre Jellyfin con una cuenta de administrador.
2. Ve a **Panel de control → Claves API** y haz clic en **+**.
3. Llámala `Jellystics` y confirma.
4. Copia la clave que aparece en la lista.

::: tip Una clave por aplicación
Una clave dedicada se puede revocar sin tocar nada más. No reutilices la clave de otra herramienta.
:::

### Introduce la URL de Jellyfin y la clave

Abre Jellystics (`http://<host>:3000`). La pantalla **Conectar Jellyfin** pide:

| Campo | Qué introducir |
|---|---|
| **URL de Jellyfin** | La dirección de Jellyfin **vista desde el contenedor de Jellystics**, con `http://` o `https://`: `http://192.168.1.10:8096`, o `http://jellyfin:8096` en una red Docker compartida. |
| **Clave de API** | La clave que acabas de crear. |

Haz clic en **Conectar**.

![Pantalla de configuración](shot:setup "El paso Conectar Jellyfin: la URL de Jellyfin tal como la alcanza Jellystics, y la clave API.")

::: warning La URL la usa el servidor, no tu navegador
Es Jellystics, dentro de su contenedor, quien llama a esta dirección. `http://localhost:8096` solo funciona si
Jellyfin se ejecuta en el mismo contenedor, lo que nunca ocurre. Una dirección pública como
`https://jellyfin.example.com` también funciona, pero una dirección de red local o de Docker es más rápida y no depende
de tu conexión a Internet.
:::

### Inicia sesión con un administrador de Jellyfin

La pantalla **Iniciar sesión** muestra *Conectado a* y el nombre de tu servidor. Introduce el usuario y la contraseña
de un **administrador de Jellyfin**: Jellystics los comprueba con Jellyfin, no tiene contraseñas propias.

![Pantalla de inicio de sesión](shot:login "Inicia sesión con tu cuenta de Jellyfin. Solo los administradores de Jellyfin pueden abrir el panel.")

| Mensaje | Causa | Solución |
|---|---|---|
| Se requiere acceso de administrador | La cuenta no es administradora en Jellyfin. | Usa una cuenta de administrador. Los usuarios normales tienen [Mis estadísticas](/docs/plugin/my-statistics) dentro de Jellyfin. |
| Usuario o contraseña no válidos | Jellyfin rechazó las credenciales. | Pruébalas primero en Jellyfin. |
| Servidor Jellyfin inaccesible | Jellystics no llega a la URL. | Comprueba la URL desde dentro del contenedor (más abajo). |
| No se pudo conectar con Jellyfin | La URL se guardó, pero Jellystics no llega a ella. | La misma comprobación. |

::: warning ¿Guardaste una URL incorrecta?
Una vez guardada una URL, la pantalla de configuración no vuelve a aparecer y no puedes iniciar sesión para corregirla
en los ajustes. Borra la URL guardada en la base de datos y recarga la página para volver a ver la pantalla **Conectar
Jellyfin**:

```bash
docker exec jellystics-db psql -U postgres -d jellystics -c 'UPDATE app_config SET "JF_HOST" = NULL;'
```
:::

### Comprueba la conexión

La configuración comprueba que Jellyfin responde, pero no que la clave API sea válida. Abre **Ajustes →
Configuración**, vuelve a escribir la clave API en la tarjeta **Servidor Jellyfin** y haz clic en **Probar la
conexión**. Deberías leer *Conectado a* seguido del nombre de tu servidor.

![Ajustes de configuración](shot:settings-config "Ajustes → Configuración: la tarjeta Servidor Jellyfin con Probar la conexión y, debajo, las tarjetas del plugin y de calidad de los datos.")

Si Jellyfin es inaccesible, prueba la URL desde dentro del contenedor de Jellystics (la imagen incluye `wget`):

```bash
docker exec jellystics wget -qO- http://192.168.1.10:8096/System/Info/Public
```

Una respuesta JSON con `ServerName` significa que la conexión de red funciona.
:::

El panel se abre en el resumen. Permanece casi vacío hasta que se ejecuta la primera sincronización completa y alguien
reproduce algo: sigue con los [primeros pasos](/docs/getting-started/first-steps).

## Saltar la configuración con variables de entorno

En una instalación nueva puedes rellenar de antemano el servidor con `JF_HOST` y `JF_API_KEY`:

```yaml title="docker-compose.yml (servicio jellystics)"
    environment:
      # …
      JF_HOST: http://jellyfin:8096
      JF_API_KEY: "your-jellyfin-api-key"
```

Solo se usan mientras no haya ningún servidor guardado: un servidor guardado en la configuración inicial o en los
ajustes siempre tiene prioridad. Con ellas, Jellystics va directamente a **Iniciar sesión**.

## Cómo funciona el inicio de sesión

- Jellystics te autentica contra Jellyfin y mantiene una sesión vinculada a tu token de Jellyfin. Como en Jellyfin,
  sigues conectado hasta que cierras la sesión.
- Cada 5 minutos se comprueba la sesión con Jellyfin: si el token se revoca, o la cuenta deja de ser administradora, la
  sesión termina.
- **Cerrar sesión** (menú de usuario) también revoca el token de Jellyfin.

Más información en [inicio de sesión y sesiones](/docs/administration/sign-in-and-sessions).

## Cambiar el servidor más adelante

**Ajustes → Configuración → Servidor Jellyfin** permite cambiar la URL o la clave en cualquier momento. Deja **Clave
API** vacía para conservar la guardada.

## Siguientes pasos

::: cards
- [Primeros pasos](/docs/getting-started/first-steps) Lanza la primera sincronización y comprueba que se registran las reproducciones.
- [Instalar el plugin](/docs/getting-started/install-plugin) Estadísticas exactas y Mis estadísticas para cada usuario.
:::
