---
title: Installer le plugin
description: Installer le plugin Jellystics depuis son dépôt Jellyfin, vérifier que Jellystics le détecte, puis le mettre à jour ou le désinstaller.
---

Le plugin s'installe dans **Jellyfin**, pas dans Jellystics. Rien n'est à configurer côté Jellystics : il détecte le
plugin de lui-même en moins de 30 secondes et relie la page **Mes statistiques**.

::: note Avant de commencer
- Jellyfin **10.11**. Le plugin n'apparaît pas dans le catalogue des versions plus anciennes.
- Un compte administrateur Jellyfin.
- Jellystics déjà [installé et relié](/docs/getting-started/first-login) à ce serveur Jellyfin.
:::

## Installer depuis le dépôt

::: steps
### Ajouter le dépôt Jellystics

Un dépôt est une liste de plugins que Jellyfin peut installer et mettre à jour. Dans Jellyfin, ouvrez
**Tableau de bord → Extensions → Dépôts** et cliquez sur **+**.

| Champ | Valeur |
|---|---|
| Nom du dépôt | `Jellystics` |
| URL du dépôt | `https://raw.githubusercontent.com/Jellystics/jellystics-plugin-playbackreporting/master/manifest.json` |

Enregistrez. Le dépôt apparaît dans la liste.

::: tip Copiez-la depuis Jellystics
Tant que le plugin n'est pas installé, **Réglages → Configuration → Plugin Jellystics** dans Jellystics affiche cette
URL sous **URL du dépôt du plugin**, avec un bouton **Copier l'URL**.
:::

### Installer Jellystics depuis le catalogue

Ouvrez l'onglet **Catalogue**. Trouvez **Jellystics** (utilisez le champ de recherche si la liste est longue),
ouvrez-le et cliquez sur **Installer**. Jellyfin télécharge le plugin et vérifie sa somme de contrôle.

### Redémarrer Jellyfin

Le plugin n'est chargé qu'au démarrage. Redémarrez Jellyfin : **Tableau de bord → Redémarrer**, ou le conteneur :

```bash
docker restart jellyfin
```

### Vérifier le plugin dans Jellyfin

Après le redémarrage :

- **Tableau de bord → Extensions** liste **Jellystics** comme actif ;
- le menu du tableau de bord a une entrée **Jellystics** dans sa section serveur : les
  [réglages du plugin](/docs/plugin/configuration).

Le plugin commence à enregistrer immédiatement. À son premier démarrage, il prend aussi un instantané de votre
catalogue, pour que les ajouts et retraits ultérieurs puissent y être comparés.

### Vérifier le plugin dans Jellystics

En moins de 30 secondes, **Réglages → Configuration → Plugin Jellystics** dans Jellystics passe à **Actif** :

![Carte du plugin](shot:settings-plugin "La carte Plugin Jellystics : état, version, schéma d'API, dernière synchro, lectures synchronisées et le lien Mes statistiques.")

| Ligne | Valeur attendue |
|---|---|
| État | **Actif** |
| Version | La version du plugin, par exemple `0.2.1.0` |
| Schéma d'API | `1 (pris en charge : 1)` |
| Dernière synchro | Il y a quelques secondes |
| Page « Mes statistiques » | **Active** |

Si la ligne **Page « Mes statistiques »** n'est pas **Active**, voir
[l'adresse de Jellystics](/docs/plugin/configuration#ladresse-de-jellystics).

### Vérifier Mes statistiques

Ouvrez Jellyfin dans un navigateur, cliquez sur votre avatar : **Mes statistiques** est la deuxième entrée, après
**Profil**. Ouvrez-la. Vos propres chiffres apparaissent dès que vous avez regardé quelque chose.
:::

## Vérifier en ligne de commande

Le plugin répond sur le serveur Jellyfin sous `/Jellystics`, avec une clé d'API Jellyfin. Voici l'appel que Jellystics
fait toutes les 30 secondes :

```bash
curl -H 'Authorization: MediaBrowser Token="<your Jellyfin API key>"' \
  http://192.168.1.10:8096/Jellystics/Info
```

```json title="Réponse (abrégée)"
{
  "pluginVersion": "0.2.1.0",
  "schemaVersion": 1,
  "cursor": 58231,
  "counts": { "plays": 1840, "libraryEvents": 3512, "userDataEvents": 412, "logins": 96 },
  "meLinked": true,
  "meReachable": true
}
```

| Réponse | Signification |
|---|---|
| Du JSON comme ci-dessus | Le plugin est installé et tourne. |
| `404` | Le plugin n'est pas chargé : pas installé, ou Jellyfin n'a pas été redémarré. |
| `401` | La clé d'API est incorrecte. |

L'API complète est décrite dans [API du plugin](/docs/plugin/api).

## Installation manuelle

À utiliser quand le serveur Jellyfin ne peut pas joindre les fichiers bruts de GitHub, ou pour installer une version
précise.

::: steps
### Télécharger la version

Sur les [versions du plugin](https://github.com/Jellystics/jellystics-plugin-playbackreporting/releases), téléchargez
`Jellyfin.Plugin.Jellystics-v<version>.zip`.

### Copier la DLL

Décompressez l'archive et copiez `Jellyfin.Plugin.Jellystics.dll` dans le dossier des plugins de la configuration de
Jellyfin :

```txt
<jellyfin config>/plugins/Jellystics/Jellyfin.Plugin.Jellystics.dll
```

Avec l'image Docker officielle, `<jellyfin config>` est le dossier monté sur `/config`.

### Redémarrer Jellyfin

Puis effectuez les vérifications ci-dessus.
:::

Un plugin installé à la main n'est pas mis à jour par Jellyfin. Ajoutez le dépôt plus tard si vous voulez les mises à
jour.

## Mettre à jour le plugin

Quand une nouvelle version est publiée, elle apparaît dans le dépôt et Jellyfin la propose dans
**Tableau de bord → Extensions**. Installez-la, puis redémarrez Jellyfin.

- Pendant le redémarrage, Jellystics enregistre lui-même les lectures ; il rebascule sur le plugin dès que celui-ci
  répond.
- La base du plugin est conservée et migrée automatiquement.
- Vérifiez ensuite que la carte dans Jellystics est de nouveau **Actif**.

## Désinstaller le plugin

Supprimez **Jellystics** dans **Tableau de bord → Extensions**, puis redémarrez Jellyfin.

- Jellystics remarque que le plugin a disparu et enregistre les lectures avec son propre suivi. Les lectures déjà
  synchronisées restent dans Jellystics.
- **Mes statistiques** disparaît du menu de Jellyfin.
- La base du plugin reste sur le disque :
  `<jellyfin config>/plugins/Jellyfin.Plugin.Jellystics/jellystics.db`. Supprimez-la à la main si vous ne comptez pas
  le réinstaller.

## Dépannage

| Symptôme | Cause | Solution |
|---|---|---|
| **Jellystics** n'est pas dans le catalogue | URL du dépôt mal saisie, ou Jellyfin antérieur à 10.11. | Vérifiez l'URL caractère par caractère, et la version de Jellyfin dans le **Tableau de bord**. |
| L'installation échoue avec une erreur de somme de contrôle | Le téléchargement a été altéré ou coupé. | Réessayez ; vérifiez un éventuel proxy entre Jellyfin et GitHub. |
| La carte indique **Non détecté** | Jellyfin répond `404` sur `/Jellystics/Info`. | Redémarrez Jellyfin après l'installation. Vérifiez que Jellystics utilise bien le serveur Jellyfin sur lequel vous avez installé le plugin. |
| La carte indique **Ne synchronise plus** | Aucune synchronisation réussie depuis plus de 2 minutes. | Lisez **Dernière erreur** dans la carte. Causes fréquentes : Jellyfin qui redémarre, clé d'API révoquée. Le suivi enregistre les lectures en attendant. |
| **Schéma d'API** marqué non pris en charge | Le plugin et Jellystics parlent des versions différentes de l'API. | Mettez à jour le plus ancien des deux. |
| **Mes statistiques** absent du menu | Le navigateur a gardé en cache l'ancienne page de Jellyfin. | Rechargez sans cache (<kbd>Ctrl</kbd> <kbd>Maj</kbd> <kbd>R</kbd>). |

D'autres cas sur la [page Mes statistiques](/docs/plugin/my-statistics#depannage).

## Et ensuite

::: cards
- [Configurer le plugin](/docs/plugin/configuration) Le lien avec Jellystics, l'import d'historique, la purge.
- [Synchronisation avec Jellystics](/docs/plugin/sync) Ce qui se passe toutes les 30 secondes.
:::
