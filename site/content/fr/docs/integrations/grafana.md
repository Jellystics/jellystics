---
title: Grafana
description: Importer le tableau de bord Jellystics prêt à l'emploi dans Grafana et l'adapter, pas à pas.
---

Le dépôt [Jellystics-Grafana](https://github.com/Jellystics/Jellystics-Grafana) contient un tableau de bord prêt à
l'emploi, construit sur les [métriques Prometheus](/docs/integrations/metrics). Il est utile si vous utilisez déjà
Grafana, voulez Jellystics à côté de vos autres serveurs, ou avez besoin de tendances et d'alertes à long terme.

::: note Avant de commencer
Prometheus doit déjà collecter Jellystics : suivez d'abord [Prometheus](/docs/integrations/prometheus), et vérifiez que
la requête `jellyfin_total_plays` renvoie une valeur.
:::

::: steps
### Ajouter Prometheus comme source de données

Passez cette étape si Grafana connaît déjà votre Prometheus. Sinon : **Connections → Data sources → Add data source →
Prometheus**, saisissez son URL (par exemple `http://prometheus:9090`) et cliquez sur **Save & test**.

### Télécharger le tableau de bord

Téléchargez `dashboards/jellystics.json` depuis le
[dépôt Jellystics-Grafana](https://github.com/Jellystics/Jellystics-Grafana) :

```bash
curl -LO https://raw.githubusercontent.com/Jellystics/Jellystics-Grafana/main/dashboards/jellystics.json
```

### L'importer

Dans Grafana : **Dashboards → New → Import**, cliquez sur **Upload dashboard JSON file** et choisissez
`jellystics.json`. Sélectionnez votre source de données Prometheus et cliquez sur **Import**.

### Vérifier les panneaux

Le tableau de bord s'ouvre sur les 30 derniers jours et s'actualise toutes les 5 minutes. La rangée du haut (sessions
actives, lectures, heures de visionnage, utilisateurs, bibliothèques, taux de complétion) doit afficher des valeurs
immédiatement.
:::

Les libellés de Grafana sont donnés en anglais ; ils peuvent différer si votre Grafana est en français.

## Ce que contient le tableau de bord

| Section | Panneaux |
|---|---|
| Haut du tableau de bord | Sessions actives, lectures, heures de visionnage, utilisateurs, bibliothèques, taux de complétion, lectures dans le temps, répartition par type de média. |
| Users | Top des utilisateurs par lectures et par heures de visionnage. |
| Libraries & Content | Top des bibliothèques, top 20 des contenus les plus lus. |
| Clients & Playback | Clients, méthode de lecture. |
| Time Patterns (All Time) | Lectures par heure de la journée et par jour de la semaine. |
| Library Inventory | Contenus par type, contenus jamais vus par type, sessions de binge, terminés vs abandonnés, % de complétion. |
| Trends over Time | Lectures par bibliothèque, par type de média et par méthode de lecture, heures de visionnage par utilisateur. |

## Pourquoi certains panneaux démarrent vides

La plupart des métriques sont des **totaux depuis le début**. Les panneaux qui affichent un total (top utilisateurs,
rythmes, inventaire) sont complets dès la première collecte. Les panneaux qui montrent une **évolution dans le temps**
(*Plays over Time*, *Trends over Time*) utilisent `increase()` entre deux collectes : ils commencent au moment où
Prometheus a commencé à collecter Jellystics, et se remplissent avec le temps. Votre historique plus ancien est dans les
totaux, pas dans ces courbes.

::: tip L'historique est dans Jellystics
Pour les périodes passées, utilisez le tableau de bord de Jellystics : il calcule n'importe quelle période à partir de
l'historique complet. Grafana est idéal pour ce qui se passe à partir de maintenant, à côté de vos autres métriques.
:::

## L'adapter

- **Plusieurs instances de Jellystics** : ajoutez un label par instance dans la configuration de collecte et filtrez
  les requêtes dessus.
- **Vos propres panneaux** : chaque requête est du PromQL simple sur les métriques `jellyfin_*`. Voir les
  [exemples PromQL](/docs/integrations/metrics#exemples-promql).
- **Alertes** : les alertes Grafana fonctionnent sur les mêmes requêtes, par exemple `jellyfin_active_sessions > 5`.

## Et ensuite

::: cards
- [Référence des métriques](/docs/integrations/metrics) Chaque métrique et ses labels.
- [Prometheus](/docs/integrations/prometheus) Configuration de la collecte et mode sans interface.
:::
