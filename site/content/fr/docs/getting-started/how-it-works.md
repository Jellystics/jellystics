---
title: Fonctionnement
description: Le parcours d'une lecture, du moment où quelqu'un appuie sur Lecture jusqu'à son apparition dans un graphique, dans Prometheus et sur la page de l'utilisateur.
---

Cette page n'est pas nécessaire pour installer Jellystics, mais elle explique l'essentiel de ce que vous verrez
ensuite : pourquoi une lecture apparaît quelques secondes après son début, pourquoi le plugin compte, et pourquoi le
réglage du fuseau horaire est important.

## Vue d'ensemble

```txt title="Flux de données"
                 ┌─────────────────────── Serveur Jellyfin ────────────────────────┐
  Apps Jellyfin  │  événements de lecture ──► plugin Jellystics ──► jellystics.db  │
  (TV, mobile, ──┤                                                    (SQLite)     │
   navigateur…)  │  /Sessions (lectures en cours)                                  │
                 └───────────┬───────────────────────────────┬─────────────────────┘
                             │ toutes les 5 s (suivi)        │ toutes les 30 s (synchro plugin)
                             ▼                               ▼
                 ┌──────────────────────────── Jellystics ─────────────────────────┐
                 │   une table de lectures (PostgreSQL)  ──►  statistiques en SQL  │
                 └───────┬──────────────┬──────────────┬──────────────┬────────────┘
                         ▼              ▼              ▼              ▼
                  Tableau de bord   /metrics      Webhooks, push   Mes statistiques
                     (admins)     (Prometheus)    notifications    (via le plugin)
```

## 1. Enregistrer une lecture

Jellystics a deux enregistreurs. Un seul écrit les lectures à un instant donné.

| | Suivi intégré | Plugin Jellystics |
|---|---|---|
| Tourne dans | Jellystics | Jellyfin |
| Comment | Interroge `/Sessions` de Jellyfin toutes les **5 secondes** | Reçoit les événements de lecture de Jellyfin (début, progression, arrêt) en temps réel |
| Temps de lecture | Précis à quelques secondes près | Exact |
| Pauses, déplacements, temps sauté | Pauses exclues | Comptés, avec le temps sauté |
| « Lu jusqu'au bout » | Estimé (arrêt à ≥ 90 % de la durée) | Indiqué par Jellyfin |
| Si Jellystics est arrêté | Rien n'est enregistré pendant ce temps | Rien n'est perdu : le plugin continue d'enregistrer |
| Événements de bibliothèque, connexions, marquages « vu » | – | Enregistrés |

Les deux appliquent la même comptabilité : le temps regardé ne dépasse jamais le temps réellement écoulé, et les
pauses, la mise en mémoire tampon et les retours en arrière n'ajoutent rien. Seuls les films, les épisodes et les
pistes de musique sont suivis ; bandes-annonces, bonus et musiques de thème sont ignorés.

Quand le plugin est **actif** (il a répondu il y a moins de 2 minutes), c'est lui qui enregistre les lectures et le
suivi intégré ne surveille plus les sessions que pour la page En direct et les notifications. Quand le plugin ne
répond plus, le suivi prend le relais automatiquement, et les doublons sont supprimés au retour du plugin. Détails :
[Suivi des lectures](/docs/plugin/tracking) et [Synchronisation avec Jellystics](/docs/plugin/sync).

## 2. Bibliothèques, contenus et utilisateurs

Jellystics copie aussi votre catalogue et vos utilisateurs depuis l'API Jellyfin, pour pouvoir afficher les affiches,
les durées, les séries et les saisons, ainsi que les contenus jamais regardés :

- **Full Jellyfin Sync** : toutes les bibliothèques, tous les contenus, saisons, épisodes, pistes et utilisateurs.
  Elle est prévue pour tourner chaque nuit (voir [Tâches](/docs/administration/tasks)).
- **Recently Added Sync** : seulement les contenus les plus récents de chaque type dans chaque bibliothèque. Désactivée
  par défaut ; activez-la pour voir les nouveautés dans l'heure.

::: note
Un utilisateur n'existe dans Jellystics qu'après une synchronisation complète. Lancez-la une fois juste après
l'installation, puis après la création de nouveaux utilisateurs Jellyfin si vous ne voulez pas attendre la nuit :
[premiers pas](/docs/getting-started/first-steps).
:::

## 3. Des lectures aux statistiques

Toutes les lectures, quel que soit leur enregistreur, arrivent dans une seule table. Chaque statistique en est
calculée en SQL à l'ouverture d'une page, si bien que le tableau de bord, l'API et `/metrics` sont toujours d'accord.

| Notion | Règle |
|---|---|
| Clic | Toute lecture enregistrée. |
| Vue | Une lecture d'au moins **30 secondes** réellement regardées. |
| Temps de lecture | Somme du temps regardé de toutes les lectures. |
| Complétion | Jusqu'où la lecture est allée, par rapport à la durée, par utilisateur, titre et jour. |
| Terminé | Complétion d'au moins **90 %**, ou « lu jusqu'au bout » selon Jellyfin pour les lectures mesurées par le plugin. |
| Binge | Au moins **3 épisodes différents** d'une même série par un même utilisateur le même jour. |

Les jours, heures et jours de la semaine sont calculés dans le fuseau horaire défini par la variable `TZ`. Sans elle,
tout est en UTC. La liste complète des définitions se trouve dans le [glossaire](/docs/help/glossary).

## 4. Où vont les données

- Le **tableau de bord** est réservé aux administrateurs Jellyfin. Il lit l'API HTTP `/api/v2` et reçoit les sessions
  en direct par WebSocket.
- **Prometheus** lit [`/metrics`](/docs/integrations/metrics) avec une clé d'API.
- Les **webhooks Discord** et les **notifications push** vous informent des tâches, des sauvegardes et des lectures :
  [webhooks](/docs/integrations/webhooks), [notifications push](/docs/integrations/push-notifications).
- **Chaque utilisateur Jellyfin** ouvre **Mes statistiques** depuis le menu de Jellyfin. Le navigateur ne parle qu'à
  Jellyfin ; le plugin relaie la requête vers Jellystics avec un secret partagé :
  [Mes statistiques](/docs/plugin/my-statistics).

## Et ensuite

::: cards
- [Prérequis](/docs/getting-started/requirements) Vérifiez ce qu'il vous faut.
- [Installer Jellystics](/docs/getting-started/install) Lancez-le avec Docker Compose.
:::
