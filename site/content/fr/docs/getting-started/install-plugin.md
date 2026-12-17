---
title: Installer le plugin
description: Ajouter le plugin Jellystics à Jellyfin en cinq minutes, pour des statistiques exactes et une page Mes statistiques pour chaque utilisateur.
---

Le plugin est facultatif, mais recommandé. Il enregistre les lectures depuis l'intérieur de Jellyfin : les chiffres
sont exacts et rien n'est perdu pendant un redémarrage de Jellystics. Il offre aussi à chaque utilisateur Jellyfin une
page **Mes statistiques**. Lisez [pourquoi le plugin existe](/docs/plugin/overview) pour la comparaison complète.

Cette page est le chemin court. Le [guide d'installation complet](/docs/plugin/install) couvre l'installation manuelle,
les mises à jour et la désinstallation.

::: note Prérequis
Jellyfin **10.11** et un compte administrateur Jellyfin. Jellystics doit déjà être relié à Jellyfin.
:::

::: steps
### Copier l'URL du dépôt

Jellyfin installe les plugins depuis des dépôts. Ajoutez celui de Jellystics :

```txt
https://raw.githubusercontent.com/Jellystics/jellystics-plugin-playbackreporting/master/manifest.json
```

La même URL est affichée, avec un bouton de copie, dans Jellystics : **Réglages → Configuration → Plugin Jellystics**,
tant que le plugin n'est pas détecté.

### Ajouter le dépôt dans Jellyfin

Dans Jellyfin, ouvrez **Tableau de bord → Extensions → Dépôts**, cliquez sur **+**, donnez-lui un nom (`Jellystics`) et
collez l'URL. Enregistrez.

### Installer le plugin

Ouvrez l'onglet **Catalogue**, trouvez **Jellystics** et cliquez sur **Installer**.

### Redémarrer Jellyfin

Jellyfin ne charge les nouveaux plugins qu'au démarrage. Redémarrez-le depuis **Tableau de bord → Redémarrer**, ou
redémarrez son conteneur :

```bash
docker restart jellyfin
```

Après le redémarrage, **Jellystics** apparaît dans **Tableau de bord → Extensions**.

### Vérifier dans Jellystics

Attendez jusqu'à 30 secondes, puis ouvrez **Réglages → Configuration** dans Jellystics. La carte **Plugin Jellystics**
passe à **Actif** et affiche la version du plugin et la dernière synchronisation.

![Carte du plugin](shot:settings-plugin "La carte du plugin quand tout fonctionne : Actif, dernière synchro il y a quelques secondes, et la page Mes statistiques Active.")

### Vérifier Mes statistiques

Dans la même carte, la ligne **Page « Mes statistiques »** doit indiquer **Active**. Dans Jellyfin, ouvrez le menu de
votre avatar : **Mes statistiques** est la deuxième entrée.

Si elle indique **Jellystics injoignable depuis Jellyfin**, Jellyfin ne joint pas l'adresse affichée sous
**Adresse transmise au plugin**. Donnez à `JELLYSTICS_PUBLIC_URL` une adresse que Jellyfin peut joindre et recréez le
conteneur, comme expliqué dans [la configuration du plugin](/docs/plugin/configuration#ladresse-de-jellystics).
:::

Désormais, c'est le plugin qui enregistre les lectures. S'il ne répond plus, Jellystics les enregistre lui-même jusqu'à
son retour.

## Facultatif : apporter votre historique au plugin

- Si vous utilisiez le plugin officiel **Playback Reporting**, le plugin Jellystics peut importer son historique :
  [importer l'historique](/docs/plugin/configuration#importer-lhistorique).
- Jellystics peut copier dans la base du plugin les lectures qu'il a enregistrées avant le plugin, pour que celui-ci
  détienne l'historique complet :
  [sauvegarder l'historique dans le plugin](/docs/plugin/sync#sauvegarder-lhistorique-dans-le-plugin).

## Et ensuite

::: cards
- [Premiers pas](/docs/getting-started/first-steps) Synchronisez, planifiez les tâches et vérifiez les données.
- [Comment le plugin mesure les lectures](/docs/plugin/tracking) Les règles exactes.
- [Mes statistiques](/docs/plugin/my-statistics) Ce que voient vos utilisateurs.
:::
