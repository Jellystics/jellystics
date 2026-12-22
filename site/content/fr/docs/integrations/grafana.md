---
title: Grafana
description: Importer le tableau de bord Jellystics prêt à l'emploi dans Grafana et l'adapter, pas à pas.
---

Le dépôt [Jellystics-Grafana](https://github.com/Jellystics/Jellystics-Grafana) contient un tableau de bord prêt à
l'emploi de 51 panneaux, construit sur les [métriques Prometheus](/docs/integrations/metrics). Il est utile si vous
utilisez déjà Grafana, voulez Jellystics à côté de vos autres serveurs, ou avez besoin de tendances et d'alertes à long
terme.

::: note Avant de commencer
Il faut Grafana 11.5 ou plus récent et Prometheus 2.33 ou plus récent, et Prometheus doit déjà collecter Jellystics :
suivez d'abord [Prometheus](/docs/integrations/prometheus), et vérifiez que la requête `jellystics_views` renvoie une
valeur.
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

Le tableau de bord s'ouvre sur les 30 derniers jours et s'actualise toutes les minutes. La rangée **Overview** (vues,
temps de lecture, utilisateurs, bibliothèques, sessions en direct, taux de complétion) doit afficher des valeurs
immédiatement.
:::

Les libellés de Grafana sont donnés en anglais ; ils peuvent différer si votre Grafana est en français.

L'uid du tableau de bord est `jellystics-main-v2` : le réimporter remplace la version précédente. L'ancien tableau de
bord (`jellystics-main-v1`) n'est pas touché ; supprimez-le une fois la bascule faite.

## Ce que contient le tableau de bord

| Rangée | Panneaux |
|---|---|
| Overview | Vues, temps de lecture, utilisateurs, bibliothèques, sessions en direct, taux de complétion, sessions de binge ; vues, temps de lecture et sessions dans le temps ; les sessions en cours. |
| Users | Top des utilisateurs par vues et par temps de lecture, vues par utilisateur dans le temps, tableau des utilisateurs. |
| Content & libraries | Top des bibliothèques, types de média, clients, les 20 contenus les plus lus, vues terminées et abandonnées. |
| Playback quality & transcoding | Méthode de lecture, origine locale ou distante, plage vidéo, accélération matérielle, raisons de transcodage, langues audio et des sous-titres, débit, transcodages dans le temps. |
| Activity (all time) | Carte de chaleur jour × heure, vues par heure de la journée et par jour de la semaine. |
| Library inventory | Contenus et contenus jamais vus, par type. |
| Exporter health | Dernière lecture, âge et durée du calcul, erreurs de requêtes, taille de la base, sources des données. |

Les variables en haut du tableau de bord choisissent la source de données, filtrent par **utilisateur** ou
**bibliothèque**, et définissent `jellystics_url`, l'adresse ouverte par le lien **Open Jellystics**.

## Comment fonctionnent les courbes dans le temps

Les métriques `jellystics_*` sont des jauges calculées à partir de tout l'historique : elles peuvent donc **baisser**
après une purge, une restauration ou un réimport. Les panneaux temporels tracent la différence entre deux points
(`valeur - valeur un intervalle plus tôt`), et non `increase()` ou `rate()`, qui prendraient une baisse pour une remise
à zéro du compteur et dessineraient un faux pic.

- Elles commencent au moment où Prometheus a commencé à collecter Jellystics et se remplissent avec le temps. Votre
  historique plus ancien est dans les totaux, pas dans ces courbes.
- Les contenus les plus lus, la carte de chaleur et les graphiques par heure et par jour couvrent tout l'historique et
  ignorent la période du tableau de bord.

::: tip L'historique est dans Jellystics
Pour les périodes passées, utilisez le tableau de bord de Jellystics : il calcule n'importe quelle période à partir de
l'historique complet. Grafana est idéal pour ce qui se passe à partir de maintenant, à côté de vos autres métriques.
:::

## L'adapter

- **Plusieurs instances de Jellystics** : ajoutez un label par instance dans la configuration de collecte et filtrez
  les requêtes dessus.
- **Vos propres panneaux** : chaque requête est du PromQL simple. Voir les
  [exemples PromQL](/docs/integrations/metrics#exemples-promql).
- **Alertes** : les alertes Grafana fonctionnent sur les mêmes requêtes, par exemple
  `sum(jellystics_live_sessions{state="playing"}) > 5`.

## Et ensuite

::: cards
- [Référence des métriques](/docs/integrations/metrics) Chaque métrique et ses labels.
- [Prometheus](/docs/integrations/prometheus) Configuration de la collecte et mode sans interface.
:::
