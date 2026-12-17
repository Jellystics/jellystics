---
title: Développement
description: Lancer Jellystics depuis les sources, exécuter les tests, construire l'image, travailler sur le plugin et sur ce site.
---

Jellystics est un serveur Go avec un tableau de bord React embarqué, dans un seul dépôt :
[Jellystics/Jellystics](https://github.com/Jellystics/Jellystics). Le plugin a son propre dépôt.

| Dossier | Contenu |
|---|---|
| `backend/` | API Go (Gin, GORM, PostgreSQL), le suivi, la synchronisation du plugin, le planificateur, le hub Socket.IO, les migrations SQL. |
| `frontend/` | Tableau de bord React 19 + TypeScript (Vite, React Router, TanStack Query), et l'application « Mes statistiques » servie au plugin. |
| `site/` | Ce site. |
| `design/` | La référence de design visuel (`jellystics-design.html`, à ouvrir dans un navigateur). |

## Prérequis

- **Go** (la version de `backend/go.mod`),
- **Node** avec **pnpm**,
- **Docker**, pour PostgreSQL,
- **[Task](https://taskfile.dev)**, l'outil de tâches utilisé par le dépôt.

Un flake Nix (`flake.nix`) fournit Node, pnpm et Task : `nix develop`.

## Lancer en local

::: steps
### Créer le fichier d'environnement
```bash
task setup
```
Il copie `backend/.env.example` vers `backend/.env`. Modifiez-le : `JWT_SECRET`, la base de données, `TZ`, et
éventuellement `JF_HOST` / `JF_API_KEY` pour pointer vers un serveur Jellyfin.

### Installer les dépendances du frontend
```bash
task install
```

### Démarrer PostgreSQL
```bash
task db
```
Il démarre le conteneur `jellystics-db` de `docker-compose.yml` et attend qu'il soit prêt. La base peut tourner sur
n'importe quel port : définissez `POSTGRES_PORT` dans `backend/.env`.

### Démarrer le backend
```bash
task backend
```
L'API Go écoute sur `:3000`. Les migrations s'exécutent au démarrage. La version affichée dans
**Réglages → À propos** est le dernier tag git.

### Démarrer le frontend
Dans un autre terminal :

```bash
task frontend
```
Vite sert le tableau de bord sur `http://localhost:3001` avec rechargement à chaud, et relaie `/api`, `/auth`,
`/sync`, `/backup`, `/logs`, `/webhooks`, `/proxy`, `/push`, `/sessions` et le WebSocket `/socket.io` vers le backend
sur `:3000`.
:::

`task --list` affiche toutes les tâches (`db:stop`, `db:logs`, `backend:build`, `backend:tidy`, `clean`, …).

## Tests et vérifications

```bash
cd frontend
pnpm test        # tests unitaires (Vitest)
pnpm test:e2e    # tests de bout en bout (Playwright), sur des réponses d'API simulées
pnpm lint        # ESLint, aucun avertissement toléré
pnpm build       # vérification des types + build de production du tableau de bord et de l'app « Mes statistiques »

cd ../backend
go test ./...    # nécessite un PostgreSQL démarré
```

Les tests d'intégration du backend créent une base jetable sur le PostgreSQL de `POSTGRES_IP` / `POSTGRES_PORT` /
`POSTGRES_USER` / `POSTGRES_PASSWORD`, y exécutent toutes les migrations et la suppriment à la fin. Sans PostgreSQL
joignable, ils sont ignorés.

## Build

```bash
task build                   # frontend + binaire Go avec le tableau de bord embarqué, dans dist/jellystics
docker build -t jellystics .  # l'image Docker
```

Le build Docker comporte trois étapes : le frontend (Node), le binaire Go avec le frontend embarqué
(`CGO_ENABLED=0`), et un petit runtime Debian. Passez `--build-arg APP_VERSION=1.7.0` pour définir la version affichée
dans **Réglages → À propos**.

## Migrations de la base

Les migrations sont de simples fichiers SQL dans `backend/internal/migrations/sql/`, numérotés (`020_….up.sql` et
`020_….down.sql`). Elles sont embarquées dans le binaire et appliquées au démarrage. Ajoutez une nouvelle paire avec le
numéro suivant ; ne modifiez jamais une migration déjà publiée.

## Versions

Les versions sont construites par GitHub Actions à partir des tags :

| Tag | Workflow | Étiquettes d'image |
|---|---|---|
| `v1.7.0` | `release.yml` | `ghcr.io/jellystics/jellystics:v1.7.0` et `:latest` |
| `v1.8.0-beta.1`, `v1.8.0-rc.1` | `beta-release.yml` | le tag exact et `:beta` |

Les images sont construites pour `linux/amd64` et `linux/arm64`.

## Le plugin

Dépôt : [Jellystics/jellystics-plugin-playbackreporting](https://github.com/Jellystics/jellystics-plugin-playbackreporting).
C'est un plugin .NET pour Jellyfin 10.11. Son dépôt a son propre environnement de développement, son Taskfile et un
Jellyfin de développement dans Docker ; voir son README. La façon dont le plugin parle à Jellystics est décrite dans
[API du plugin](/docs/plugin/api).

## Ce site

Le site se trouve dans `site/` : un petit générateur de site statique (`build.mjs`), sans framework de documentation.

```bash
cd site
pnpm install
pnpm dev      # build, surveillance et service sur http://localhost:4173/jellystics/
pnpm build    # écrit le site dans dist/
```

| Chemin | Contenu |
|---|---|
| `content/<lang>/nav.json` | Sections et ordre des pages de la documentation. |
| `content/<lang>/docs/<section>/<page>.md` | Une page. L'anglais fait référence ; une page absente en français ou en espagnol retombe sur l'anglais. |
| `content/<lang>/strings.json` | Textes de l'interface et de la page d'accueil. |
| `src/` | Gabarits, styles et scripts du navigateur. |
| `public/` | Fichiers statiques : logo, captures d'écran, images. |
| `tools/screenshots/` | Les données de démonstration et le script qui prend les captures d'écran. |

`site/README.md` documente le format des pages : frontmatter, encadrés, étapes, onglets, cartes, captures d'écran et
liens. Chaque page existe aussi en Markdown (`<page>.md`), et le build écrit `llms.txt` et `llms-full.txt` pour les
LLM.

## Contribuer

- Le tableau de bord est traduit en anglais, français et espagnol : un nouveau libellé va dans les trois fichiers
  `frontend/public/locales/<lang>/translation.json`.
- Lancez les vérifications ci-dessus avant d'ouvrir une pull request.

## Et ensuite

::: cards
- [API HTTP](/docs/reference/http-api) Les routes du serveur.
- [Fonctionnement](/docs/getting-started/how-it-works) L'architecture en une page.
:::
