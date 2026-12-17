---
title: Clés d'API
description: Créer, utiliser, renouveler et supprimer les clés d'API qui permettent à Prometheus et à d'autres outils de lire les métriques de Jellystics.
---

Une clé d'API permet à un outil de lire Jellystics sans se connecter. Aujourd'hui, les clés d'API n'ouvrent qu'une
porte : le point de collecte Prometheus `/metrics`. L'API de statistiques utilisée par le tableau de bord exige plutôt
un administrateur connecté (voir l'[API HTTP](/docs/reference/http-api)).

![Réglages, clés d'API](shot:settings-apikeys "Les clés d'API avec leur nom et leur date de création.")

## Créer une clé

::: steps
### Ouvrir les clés d'API
**Réglages → Clés API**.

### Cliquer sur Créer une clé d'API
Donnez-lui un **Nom** qui indique qui l'utilise, par exemple `prometheus` ou `grafana-cloud`. Cliquez sur **Créer**.

### Copier la clé tout de suite
La fenêtre **Clé d'API créée** affiche la clé complète, une chaîne hexadécimale de 64 caractères. Cliquez sur
**Copier la clé** et rangez-la dans votre gestionnaire de mots de passe ou dans le secret de Prometheus.
*Copiez cette clé maintenant et conservez-la en lieu sûr.*

### Vérifier qu'elle fonctionne
Depuis une machine qui joint Jellystics :

```bash
curl -s -o /dev/null -w "%{http_code}\n" \
  -H "Authorization: Bearer 3f9a…your-key…c21e" \
  http://jellystics:3000/metrics
```

`200` signifie que la clé fonctionne. `401` signifie que la clé est incorrecte ou absente.
:::

La création d'une clé écrit une entrée *Create API Key* dans [les journaux](/docs/administration/logs) et peut
notifier un [webhook](/docs/integrations/webhooks) Discord (**Clé API créée**).

## Utiliser une clé

Envoyez-la comme jeton bearer :

```http
GET /metrics HTTP/1.1
Host: jellystics:3000
Authorization: Bearer <key>
```

Pour Prometheus :

```yaml title="prometheus.yml"
scrape_configs:
  - job_name: jellystics
    scrape_interval: 60s
    static_configs:
      - targets: ['jellystics:3000']
    authorization:
      credentials: <key>
```

La configuration complète, avec Grafana, se trouve dans [Prometheus](/docs/integrations/prometheus).

::: warning Pas de clé, pas de métriques
`/metrics` exige toujours une clé. Tant qu'aucune clé n'a été créée, chaque requête reçoit `401`.
:::

## Créer une clé sans le tableau de bord

Avec `DISABLE_DASHBOARD=true`, il n'y a pas de page de réglages. Définissez plutôt `METRICS_API_KEY` : à chaque
démarrage, Jellystics ajoute cette valeur comme clé nommée `metrics` si elle n'existe pas encore. Générez une valeur
robuste :

```bash
openssl rand -hex 32
```

```yaml title="docker-compose.yml"
    environment:
      METRICS_API_KEY: "9c1e…64 hex characters…7b0d"
```

Retirer la variable plus tard ne supprime pas la clé : supprimez-la depuis **Réglages → Clés API** si le tableau de
bord est activé.

## Renouveler une clé

::: steps
### Créer la nouvelle clé
Créez une clé nommée par exemple `prometheus-2027`.

### Mettre à jour l'outil
Placez la nouvelle clé dans Prometheus et rechargez-le. Vérifiez que la cible est **UP**.

### Supprimer l'ancienne clé
De retour dans **Réglages → Clés API**, ouvrez le menu **⋮** de l'ancienne clé → **Supprimer**.
*Elle cessera de fonctionner immédiatement.*
:::

## Supprimer une clé

**⋮** → **Supprimer** → confirmez. Tout outil qui l'utilise encore reçoit `401` dès la requête suivante. Un webhook
Discord peut être notifié (**Clé API supprimée**).

## Bonnes pratiques

- Une clé par outil : vous pouvez en révoquer une sans casser les autres.
- Gardez `/metrics` sur votre réseau local, ou derrière votre reverse proxy avec TLS. La clé voyage dans un en-tête : ne
  l'envoyez jamais en HTTP simple à travers Internet.
- Les clés sont stockées dans la base de Jellystics et sont incluses dans un dump de la base, pas dans une sauvegarde
  JSON de Jellystics.

## Et ensuite

::: cards
- [Prometheus](/docs/integrations/prometheus) Collectez les métriques.
- [Grafana](/docs/integrations/grafana) Importez le tableau de bord prêt à l'emploi.
:::
