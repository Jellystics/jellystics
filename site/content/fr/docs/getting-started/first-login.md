---
title: Première connexion
description: Relier Jellystics à votre serveur Jellyfin avec une clé d'API, puis se connecter avec un compte administrateur Jellyfin.
---

À la première ouverture de Jellystics, une configuration en deux étapes demande comment joindre Jellyfin, puis qui vous
êtes. Elle n'a lieu qu'une fois : l'adresse du serveur et la clé sont enregistrées dans la base de données.

::: steps
### Créer une clé d'API Jellyfin

Jellystics lit vos bibliothèques, vos utilisateurs et vos sessions avec une clé d'API Jellyfin, un jeton qui ne dépend
d'aucun compte utilisateur.

1. Ouvrez Jellyfin avec un compte administrateur.
2. Allez dans **Tableau de bord → Clés API** et cliquez sur **+**.
3. Nommez-la `Jellystics` et validez.
4. Copiez la clé qui apparaît dans la liste.

::: tip Une clé par application
Une clé dédiée peut être révoquée sans rien toucher d'autre. Ne réutilisez pas la clé d'un autre outil.
:::

### Saisir l'URL de Jellyfin et la clé

Ouvrez Jellystics (`http://<hôte>:3000`). L'écran **Connecter Jellyfin** demande :

| Champ | Quoi saisir |
|---|---|
| **URL Jellyfin** | L'adresse de Jellyfin **vue depuis le conteneur Jellystics**, avec `http://` ou `https://` : `http://192.168.1.10:8096`, ou `http://jellyfin:8096` sur un réseau Docker commun. |
| **Clé d'API** | La clé que vous venez de créer. |

Cliquez sur **Connecter**.

![Écran de configuration](shot:setup "L'étape Connecter Jellyfin : l'URL de Jellyfin telle que Jellystics la joint, et la clé d'API.")

::: warning L'URL est utilisée par le serveur, pas par votre navigateur
C'est Jellystics, dans son conteneur, qui appelle cette adresse. `http://localhost:8096` ne fonctionne que si Jellyfin
tourne dans le même conteneur, ce qui n'est jamais le cas. Une adresse publique comme `https://jellyfin.example.com`
fonctionne aussi, mais une adresse locale ou Docker est plus rapide et ne dépend pas de votre connexion Internet.
:::

### Se connecter avec un administrateur Jellyfin

L'écran **Se connecter** affiche *Connecté à* suivi du nom de votre serveur. Saisissez le nom d'utilisateur et le mot
de passe d'un **administrateur Jellyfin** : Jellystics les vérifie auprès de Jellyfin, il n'a pas de mots de passe à
lui.

![Écran de connexion](shot:login "Connectez-vous avec votre compte Jellyfin. Seuls les administrateurs Jellyfin peuvent ouvrir le tableau de bord.")

| Message | Cause | Solution |
|---|---|---|
| Accès administrateur requis | Le compte n'est pas administrateur dans Jellyfin. | Utilisez un compte administrateur. Les utilisateurs ordinaires ont [Mes statistiques](/docs/plugin/my-statistics) dans Jellyfin à la place. |
| Nom d'utilisateur ou mot de passe invalide | Jellyfin a refusé les identifiants. | Essayez-les d'abord dans Jellyfin. |
| Serveur Jellyfin injoignable | Jellystics ne joint pas l'URL. | Testez l'URL depuis le conteneur (ci-dessous). |
| Échec de la connexion à Jellyfin | L'URL est enregistrée mais Jellystics ne la joint pas. | Même vérification. |

::: warning Vous avez enregistré une mauvaise URL ?
Une fois une URL enregistrée, l'écran de configuration ne revient plus, et vous ne pouvez pas vous connecter pour la
corriger dans les réglages. Effacez l'URL enregistrée dans la base, puis rechargez la page pour retrouver l'écran
**Connecter Jellyfin** :

```bash
docker exec jellystics-db psql -U postgres -d jellystics -c 'UPDATE app_config SET "JF_HOST" = NULL;'
```
:::

### Vérifier la connexion

La configuration vérifie que Jellyfin répond, mais pas que la clé d'API est valide. Ouvrez
**Réglages → Configuration**, ressaisissez la clé d'API dans la carte **Serveur Jellyfin** et cliquez sur
**Tester la connexion**. Vous devez lire *Connecté à* suivi du nom de votre serveur.

![Réglages de configuration](shot:settings-config "Réglages → Configuration : la carte Serveur Jellyfin avec Tester la connexion, puis les cartes du plugin et de la qualité des données.")

Si Jellyfin est injoignable, testez l'URL depuis le conteneur Jellystics (l'image contient `wget`) :

```bash
docker exec jellystics wget -qO- http://192.168.1.10:8096/System/Info/Public
```

Une réponse JSON contenant `ServerName` signifie que le chemin réseau fonctionne.
:::

Le tableau de bord s'ouvre sur la vue d'ensemble. Il reste presque vide tant que la première synchronisation complète
n'a pas tourné et que personne n'a rien lu : poursuivez avec les [premiers pas](/docs/getting-started/first-steps).

## Sauter la configuration avec des variables d'environnement

Sur une nouvelle installation, vous pouvez préremplir le serveur avec `JF_HOST` et `JF_API_KEY` :

```yaml title="docker-compose.yml (service jellystics)"
    environment:
      # …
      JF_HOST: http://jellyfin:8096
      JF_API_KEY: "your-jellyfin-api-key"
```

Elles ne servent que tant qu'aucun serveur n'est enregistré : un serveur enregistré dans la configuration ou dans les
réglages l'emporte toujours. Avec elles, Jellystics passe directement à **Se connecter**.

## Fonctionnement de la connexion

- Jellystics vous authentifie auprès de Jellyfin et garde une session liée à votre jeton Jellyfin. Comme dans
  Jellyfin, vous restez connecté jusqu'à ce que vous vous déconnectiez.
- Toutes les 5 minutes, la session est vérifiée auprès de Jellyfin : si le jeton est révoqué, ou si le compte n'est
  plus administrateur, la session prend fin.
- **Se déconnecter** (menu utilisateur) révoque aussi le jeton Jellyfin.

Plus de détails dans [Connexion et sessions](/docs/administration/sign-in-and-sessions).

## Changer de serveur plus tard

**Réglages → Configuration → Serveur Jellyfin** permet de changer l'URL ou la clé à tout moment. Laissez
**Clé d'API** vide pour conserver la clé enregistrée.

## Et ensuite

::: cards
- [Premiers pas](/docs/getting-started/first-steps) Lancez la première synchronisation et vérifiez que les lectures sont enregistrées.
- [Installer le plugin](/docs/getting-started/install-plugin) Des statistiques exactes et Mes statistiques pour chaque utilisateur.
:::
