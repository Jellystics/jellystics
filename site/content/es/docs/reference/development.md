---
title: Desarrollo
description: Ejecuta Jellystics desde el código fuente, lanza las pruebas, construye la imagen y trabaja en el plugin y en este sitio web.
---

Jellystics es un servidor Go con un panel React integrado, en un único repositorio:
[Jellystics/Jellystics](https://github.com/Jellystics/Jellystics). El plugin tiene su propio repositorio.

| Carpeta | Contenido |
|---|---|
| `backend/` | API en Go (Gin, GORM, PostgreSQL), el seguimiento, la sincronización del plugin, el programador, el hub de Socket.IO y las migraciones SQL. |
| `frontend/` | Panel en React 19 + TypeScript (Vite, React Router, TanStack Query), y la aplicación «Mis estadísticas» que se sirve al plugin. |
| `site/` | Este sitio web. |
| `design/` | La referencia de diseño visual (`jellystics-design.html`, ábrela en un navegador). |

## Requisitos

- **Go** (la versión de `backend/go.mod`),
- **Node** con **pnpm**,
- **Docker**, para PostgreSQL,
- **[Task](https://taskfile.dev)**, el ejecutor de tareas que usa el repositorio.

Un flake de Nix (`flake.nix`) proporciona Node, pnpm y Task: `nix develop`.

## Ejecutarlo en local

::: steps
### Crea el archivo de entorno
```bash
task setup
```
Copia `backend/.env.example` en `backend/.env`. Edítalo: `JWT_SECRET`, la base de datos, `TZ` y, opcionalmente,
`JF_HOST` / `JF_API_KEY` para apuntar a un servidor Jellyfin.

### Instala las dependencias del frontend
```bash
task install
```

### Arranca PostgreSQL
```bash
task db
```
Arranca el contenedor `jellystics-db` de `docker-compose.yml` y espera a que esté listo. La base de datos puede usar
cualquier puerto: define `POSTGRES_PORT` en `backend/.env`.

### Arranca el backend
```bash
task backend
```
La API en Go escucha en `:3000`. Las migraciones se ejecutan al arrancar. La versión que aparece en **Ajustes → Acerca
de** es la última etiqueta de git.

### Arranca el frontend
En otra terminal:

```bash
task frontend
```
Vite sirve el panel en `http://localhost:3001` con recarga en caliente, y redirige `/api`, `/auth`, `/sync`,
`/backup`, `/logs`, `/webhooks`, `/proxy`, `/push`, `/sessions` y el WebSocket `/socket.io` al backend en `:3000`.
:::

`task --list` muestra todas las tareas (`db:stop`, `db:logs`, `backend:build`, `backend:tidy`, `clean`, …).

## Pruebas y comprobaciones

```bash
cd frontend
pnpm test        # pruebas unitarias (Vitest)
pnpm test:e2e    # pruebas de extremo a extremo (Playwright), con respuestas de API simuladas
pnpm lint        # ESLint, sin ningún aviso permitido
pnpm build       # comprobación de tipos + compilación de producción del panel y de la aplicación «Mis estadísticas»

cd ../backend
go test ./...    # necesita un PostgreSQL en marcha
```

Las pruebas de integración del backend crean una base de datos desechable en el PostgreSQL de `POSTGRES_IP` /
`POSTGRES_PORT` / `POSTGRES_USER` / `POSTGRES_PASSWORD`, ejecutan todas las migraciones en ella y la eliminan al
final. Sin un PostgreSQL accesible, se omiten.

## Compilación

```bash
task build                   # frontend + binario Go con el panel integrado, en dist/jellystics
docker build -t jellystics .  # la imagen Docker
```

La compilación Docker tiene tres etapas: el frontend (Node), el binario Go con el frontend integrado
(`CGO_ENABLED=0`) y un pequeño runtime Debian. Pasa `--build-arg APP_VERSION=1.7.0` para definir la versión que se
muestra en **Ajustes → Acerca de**.

## Migraciones de la base de datos

Las migraciones son archivos SQL simples en `backend/internal/migrations/sql/`, numerados (`020_….up.sql` y
`020_….down.sql`). Se integran en el binario y se aplican al arrancar. Añade un nuevo par con el número siguiente;
nunca modifiques una migración ya publicada.

## Versiones

Las versiones las construye GitHub Actions a partir de las etiquetas:

| Etiqueta | Workflow | Etiquetas de imagen |
|---|---|---|
| `v1.7.0` | `release.yml` | `ghcr.io/jellystics/jellystics:v1.7.0` y `:latest` |
| `v1.8.0-beta.1`, `v1.8.0-rc.1` | `beta-release.yml` | la etiqueta exacta y `:beta` |

Las imágenes se construyen para `linux/amd64` y `linux/arm64`.

## El plugin

Repositorio: [Jellystics/jellystics-plugin-playbackreporting](https://github.com/Jellystics/jellystics-plugin-playbackreporting).
Es un plugin .NET para Jellyfin 10.11. Su repositorio tiene su propio entorno de desarrollo, su Taskfile y un Jellyfin
de desarrollo en Docker; consulta su README. Cómo se comunica el plugin con Jellystics se describe en la
[API del plugin](/docs/plugin/api).

## Este sitio web

El sitio web está en `site/`: un pequeño generador de sitios estáticos (`build.mjs`), sin framework de documentación.

```bash
cd site
pnpm install
pnpm dev      # compila, vigila y sirve en http://localhost:4173/jellystics/
pnpm build    # escribe el sitio en dist/
```

| Ruta | Contenido |
|---|---|
| `content/<lang>/nav.json` | Secciones y orden de las páginas de la documentación. |
| `content/<lang>/docs/<section>/<page>.md` | Una página. El inglés es la referencia; una página que falta en francés o en español recurre a la versión inglesa. |
| `content/<lang>/strings.json` | Textos de la interfaz y de la página de inicio. |
| `src/` | Plantillas, estilos y scripts del navegador. |
| `public/` | Archivos estáticos: logotipo, capturas de pantalla, imágenes. |
| `tools/screenshots/` | Los datos de demostración y el script que toma las capturas de pantalla. |

`site/README.md` documenta el formato de las páginas: frontmatter, avisos, pasos, pestañas, tarjetas, capturas de
pantalla y enlaces. Cada página existe también en Markdown (`<page>.md`), y la compilación escribe `llms.txt` y
`llms-full.txt` para los LLM.

## Contribuir

- El panel está traducido al inglés, al francés y al español: una etiqueta nueva va en los tres archivos
  `frontend/public/locales/<lang>/translation.json`.
- Ejecuta las comprobaciones anteriores antes de abrir una pull request.

## Siguientes pasos

::: cards
- [API HTTP](/docs/reference/http-api) Las rutas del servidor.
- [Cómo funciona](/docs/getting-started/how-it-works) La arquitectura en una página.
:::
