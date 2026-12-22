---
title: Inicio de sesión y sesiones
description: Quién puede iniciar sesión en el panel, cuánto dura una sesión, cuándo termina y cómo la protege Jellystics.
---

Jellystics no tiene cuentas propias. Inicias sesión con tu usuario y contraseña de **Jellyfin**, y Jellystics mantiene
una sesión vinculada a un token de Jellyfin, como hace la aplicación web de Jellyfin.

![Página de inicio de sesión](shot:login "La página de inicio de sesión, conectada a un servidor Jellyfin.")

## Quién puede iniciar sesión

Solo los **administradores de Jellyfin**. Cualquier otra cuenta recibe *Se requiere acceso de administrador*, y
Jellystics revoca el token de Jellyfin que acaba de recibir.

Tus demás usuarios no se quedan fuera: con el plugin, cada usuario de Jellyfin tiene su propia página
[Mis estadísticas](/docs/plugin/my-statistics) dentro de Jellyfin, sin iniciar sesión en Jellystics.

## Iniciar sesión

::: steps
### Abre Jellystics
Abre su dirección, por ejemplo `http://192.168.1.20:3000` o `https://stats.example.com`. La página indica
*Conectado a <tu servidor>*.

### Introduce tus credenciales de Jellyfin
**Usuario** y **Contraseña** de un administrador de Jellyfin, y después **Iniciar sesión**.

### Ya estás dentro
Se abre el resumen. En Jellyfin, **Panel de control → Dispositivos** muestra ahora un dispositivo con el nombre de tu
navegador, por ejemplo *Jellystics (Firefox)*: es tu sesión de Jellystics.
:::

La primera vez, antes de configurar ningún servidor, la página pide primero la URL de Jellyfin y una clave API.
Consulta el [primer inicio de sesión](/docs/getting-started/first-login).

### Errores al iniciar sesión

| Mensaje | Causa | Solución |
|---|---|---|
| **Usuario o contraseña no válidos** | Jellyfin rechazó las credenciales. | Compruébalas en la aplicación web de Jellyfin. |
| **Demasiados intentos fallidos** | Demasiadas contraseñas erróneas en 5 minutos; la contraseña ni se comprueba. | Espera 5 minutos. Detrás de un proxy inverso, [decláralo](/docs/administration/reverse-proxy#indica-tu-proxy-a-jellystics). |
| **Se requiere acceso de administrador** | La cuenta no es administradora en Jellyfin. | Usa una cuenta de administrador, o haz administradora a esta en **Jellyfin → Panel de control → Usuarios**. |
| **Servidor Jellyfin inaccesible** | Jellystics no llega a la URL de Jellyfin que tiene. | Revisa **Ajustes → Configuración**, la red Docker o el propio Jellyfin. Consulta la [solución de problemas](/docs/help/troubleshooting). |

## Cuánto dura una sesión

**Hasta que cierras la sesión**, como en Jellyfin. No hay fecha de caducidad.

- El token de sesión se guarda en el navegador. Se guarda una copia en una **cookie HttpOnly**, de modo que un
  navegador que borra su almacenamiento (Safari lo hace tras 7 días sin visitas) recupera la sesión en la siguiente
  visita.
- La cookie solo funciona en los endpoints de inicio de sesión de Jellystics; cualquier otra petición necesita el token
  en su cabecera `Authorization`. Por tanto, otro sitio no puede abusar de la cookie.
- La cookie se marca como `Secure` cuando se accede a Jellystics por HTTPS (directamente, o a través de un proxy que
  envía `X-Forwarded-Proto: https`).

## Cuándo termina una sesión

| Evento | Qué ocurre |
|---|---|
| Haces clic en **Cerrar sesión** | La sesión se borra y su token de Jellyfin se revoca. |
| El token de Jellyfin se revoca (eliminas el dispositivo *Jellystics (…)* en **Jellyfin → Panel de control → Dispositivos**, o se borra el usuario) | La sesión termina en menos de 5 minutos. |
| El usuario deja de ser administrador, o se desactiva | La sesión termina en menos de 5 minutos. |
| La sesión no se usa durante **400 días** | Se borra y su token se revoca (limpieza diaria). |

Jellystics comprueba cada sesión con Jellyfin **cada 5 minutos**. Entre dos comprobaciones, las peticiones se
responden de inmediato.

## Lo que *no* cierra tu sesión

Jellystics tiene cuidado de no desconectar a todo el mundo por una caída:

- **Jellyfin está caído o reiniciándose**: la sesión se conserva y se vuelve a comprobar en la siguiente petición.
- **Jellyfin responde 403** (un proxy inverso o un cortafuegos delante de Jellyfin puede hacerlo): Jellystics vuelve a
  preguntar a Jellyfin, con la clave API del servidor, si el usuario sigue siendo un administrador activo, y conserva
  la sesión si es así.
- **La base de datos está caída**: las peticiones fallan con `503` (*session check unavailable, retry later*), pero la
  sesión se conserva. El panel muestra errores con un botón **Reintentar**, no la página de inicio de sesión.
- **Un proxy inverso o un portal SSO responde 401**: el panel solo cierra tu sesión ante un 401 que viene del propio
  Jellystics (lleva una cabecera `X-Jellystics-Auth`).

## Una sesión por navegador

Cada navegador recibe su propio id de dispositivo y, por tanto, su propio token de Jellyfin. Iniciar sesión en tu
portátil no cierra la sesión de tu teléfono. Volver a iniciar sesión desde el mismo navegador le da un nuevo token de
Jellyfin; Jellyfin revoca el anterior.

## El secreto JWT

El token de sesión se firma con `JWT_SECRET`. Mantenlo estable:

- cambiarlo cierra la sesión de todo el mundo (los tokens antiguos dejan de verificarse);
- debe ser largo y aleatorio: `openssl rand -hex 32`;
- puede venir de un secreto de Docker con `FILE__JWT_SECRET`. Consulta las
  [variables de entorno](/docs/administration/environment-variables).

::: danger Protege la configuración inicial
Antes de configurar un servidor Jellyfin, el formulario de configuración está abierto a cualquiera que llegue a
Jellystics. Configúralo justo después del primer arranque, o define de antemano `JF_HOST` y `JF_API_KEY` en el
entorno. Una vez configurado un servidor, solo un administrador con la sesión iniciada puede cambiarlo.
:::

## Siguientes pasos

::: cards
- [Proxy inverso](/docs/administration/reverse-proxy) Pon Jellystics detrás de HTTPS.
- [Solución de problemas](/docs/help/troubleshooting) Problemas de inicio de sesión y sus soluciones.
:::
