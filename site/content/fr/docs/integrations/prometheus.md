---
title: Prometheus
description: Exposer les statistiques de Jellystics à Prometheus sur /metrics avec une clé d'API, pas à pas, y compris un mode exportateur sans interface.
---

Jellystics expose un point de collecte Prometheus sur `/metrics`. Les valeurs sont calculées depuis la base de données
à chaque collecte, avec les mêmes définitions que le tableau de bord : Grafana et Jellystics sont donc toujours
d'accord. La liste des métriques se trouve dans la [référence des métriques](/docs/integrations/metrics).

::: steps
### Créer une clé d'API

Dans Jellystics, ouvrez **Réglages → Clés API** et cliquez sur **Créer une clé d'API**. Nommez-la `prometheus` et
cliquez sur **Créer**.

![Réglages des clés d'API](shot:settings-apikeys "Réglages → Clés API : la clé n'est affichée en entier qu'une fois, juste après sa création.")

Copiez la clé avec **Copier la clé** : elle n'est affichée qu'une fois. Si vous la perdez, supprimez-la et créez-en une
autre.

### Tester le point de collecte

Depuis la machine qui fait tourner Prometheus :

```bash
curl -s -H "Authorization: Bearer <key>" http://192.168.1.20:3000/metrics | head
```

Vous devez voir des lignes comme :

```txt
# HELP jellyfin_total_plays Total number of plays all time
# TYPE jellyfin_total_plays counter
jellyfin_total_plays 4507
```

| Réponse | Signification |
|---|---|
| Des métriques | Tout fonctionne. |
| `401` | Pas d'en-tête `Authorization: Bearer`, ou une clé inconnue. |
| `503` | Jellystics ne peut pas lire sa base de données. |

::: warning Une clé d'API est toujours requise
`/metrics` répond `401` sans clé valide, même quand aucune clé n'existe encore. Il n'y a pas de mode anonyme.
:::

### Ajouter une tâche de collecte

Ajoutez une tâche (job) à `prometheus.yml` :

```yaml title="prometheus.yml"
scrape_configs:
  - job_name: jellystics
    scrape_interval: 60s
    static_configs:
      - targets: ["192.168.1.20:3000"]
    authorization:
      type: Bearer
      credentials: "<key>"
```

Pour garder la clé hors du fichier, placez-la dans un fichier lisible par Prometheus et utilisez `credentials_file` :

```yaml title="prometheus.yml"
    authorization:
      type: Bearer
      credentials_file: /etc/prometheus/jellystics.key
```

Si Prometheus tourne dans Docker sur le même réseau que Jellystics, la cible est `jellystics:3000`.

### Recharger Prometheus et vérifier la cible

Rechargez ou redémarrez Prometheus, puis ouvrez **Status → Targets** dans son interface. La cible `jellystics` doit
être **UP**. Lancez la requête `jellyfin_total_plays` : elle renvoie le nombre de lectures.
:::

::: tip Collectez toutes les 60 secondes
La plupart des métriques sont des totaux depuis le début qui évoluent lentement, et chaque collecte lance des requêtes
SQL sur la base (avec une limite de 30 secondes). 60 secondes suffisent largement ; il n'y a rien à gagner en dessous de
30.
:::

## Mode sans interface

Pour faire tourner Jellystics uniquement comme exportateur Prometheus, sans le tableau de bord, définissez
`DISABLE_DASHBOARD=true`. Il n'y a alors pas d'interface pour créer une clé : fournissez-en une avec
`METRICS_API_KEY`. À chaque démarrage, Jellystics ajoute cette valeur comme clé d'API nommée `metrics`.

```yaml title="docker-compose.yml (service jellystics)"
    environment:
      # …
      DISABLE_DASHBOARD: "true"
      METRICS_API_KEY: "a-long-random-key"
      JF_HOST: http://jellyfin:8096
      JF_API_KEY: "your-jellyfin-api-key"
```

`JF_HOST` et `JF_API_KEY` remplacent l'écran de configuration. Dans ce mode, Jellystics continue d'enregistrer les
lectures et de synchroniser le plugin, mais ne sert que l'API et `/metrics` : ni tableau de bord, ni page
**Mes statistiques**.

::: warning Faites la première configuration avec le tableau de bord
La **Full Jellyfin Sync** remplit le catalogue et les utilisateurs, et sa planification nocturne doit être enregistrée
une fois ([premiers pas](/docs/getting-started/first-steps)). Démarrez une première fois avec le tableau de bord
activé, lancez la synchronisation et enregistrez sa planification dans **Réglages → Tâches**, puis définissez
`DISABLE_DASHBOARD=true`. Les réglages sont conservés dans la base.
:::

## Exemples d'alertes

```yaml title="jellystics-rules.yml"
groups:
  - name: jellystics
    rules:
      - alert: JellysticsDown
        expr: up{job="jellystics"} == 0
        for: 5m
        annotations:
          summary: "Jellystics does not answer to Prometheus"
      - alert: ManyStreams
        expr: jellyfin_active_sessions > 5
        for: 10m
        annotations:
          summary: "More than 5 streams for 10 minutes"
```

## Et ensuite

::: cards
- [Grafana](/docs/integrations/grafana) Importez le tableau de bord prêt à l'emploi.
- [Référence des métriques](/docs/integrations/metrics) Chaque métrique, ses labels et des exemples PromQL.
:::
