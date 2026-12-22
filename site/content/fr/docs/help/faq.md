---
title: FAQ
description: Des réponses courtes aux questions fréquentes sur Jellystics : le plugin, la vie privée, la précision, la migration, le matériel et plus encore.
---

## Généralités

### Ai-je besoin du plugin Jellystics ?

Non. Jellystics fonctionne seul : il lit les sessions Jellyfin toutes les 5 secondes et enregistre les lectures. Le
[plugin](/docs/plugin/overview) rend les chiffres exacts (il utilise les événements de lecture de Jellyfin lui-même),
enregistre les lectures même quand Jellystics est arrêté, ajoute les sauts en avant, les connexions, les vrais ajouts
aux bibliothèques et les marquages « vu », garde une copie de l'historique dans Jellyfin, et offre à chaque utilisateur
une page [Mes statistiques](/docs/plugin/my-statistics).

### Est-ce que ça fonctionne avec Emby ou Plex ?

Non. Jellystics est conçu uniquement pour Jellyfin.

### De quelle version de Jellyfin ai-je besoin ?

Jellystics n'a besoin que de l'API HTTP de Jellyfin. Le plugin nécessite Jellyfin **10.11**. Voir les
[prérequis](/docs/getting-started/requirements).

### Est-ce que ça tourne sur un Raspberry Pi ou un NAS ARM ?

L'image est publiée pour `linux/amd64` et `linux/arm64`. Un Raspberry Pi OS 64 bits fonctionne.

### Un seul Jellystics peut-il suivre plusieurs serveurs Jellyfin ?

Non : un Jellystics suit un seul serveur Jellyfin. Faites tourner un Jellystics (avec sa propre base) par serveur.

### Mes utilisateurs peuvent-ils voir le tableau de bord ?

Seuls les administrateurs Jellyfin peuvent se connecter. Tous les autres utilisateurs peuvent voir leurs propres
chiffres sur la page [Mes statistiques](/docs/plugin/my-statistics) dans Jellyfin, avec le plugin.

## Vie privée

### Mes données sont-elles envoyées quelque part ?

Jellystics garde tout dans votre base PostgreSQL. Il ne se connecte qu'à :

- votre serveur Jellyfin ;
- `api.github.com`, quand **Réglages → À propos** recherche une nouvelle version ;
- le service MaxMind GeoLite, uniquement si vous définissez les identifiants GeoLite ;
- l'adresse de chaque [webhook](/docs/integrations/webhooks) que vous créez (Discord) ;
- le service push du navigateur de votre téléphone, uniquement si vous activez les
  [notifications push](/docs/integrations/push-notifications).

Il n'y a aucune télémétrie.

### Puis-je arrêter de suivre une personne ?

Oui : désactivez-la dans **Réglages → Configuration → Suivi**. Ses lectures ne sont plus enregistrées, qu'elles viennent
du suivi, du plugin ou d'un import. Ses lectures passées restent dans l'historique.

## Chiffres

### Pourquoi Jellystics compte-t-il moins de vues que Playback Reporting ?

Parce qu'une lecture de moins de 30 secondes est un **clic**, pas une vue, et que les pauses ne comptent pas dans le
temps de lecture. Les lectures de moins de 30 s restent dans l'historique (comme clics). Voir le
[glossaire](/docs/help/glossary).

### Que signifie « terminé » ?

Une vue qui a atteint 90 % de la durée. Avec le plugin, pour les films et épisodes de 5 minutes ou plus, c'est le « lu
jusqu'au bout » de Jellyfin lui-même qui décide.

### Quelle est la précision du temps de lecture ?

Avec le plugin : exact, d'après les événements de lecture. Sans lui : à quelques secondes près, puisque Jellystics lit
les sessions toutes les 5 secondes. **Réglages → Configuration → Qualité des données** montre quelle source a
enregistré les lectures d'une période.

### Pourquoi mes jours ou mes heures sont-ils faux ?

Réglez la variable `TZ` sur votre fuseau horaire, par exemple `TZ: Europe/Paris`. Sans elle, tout est calculé en UTC.

### Il manque une lecture faite pendant que Jellystics était arrêté

Sans le plugin, Jellystics ne voit que ce qui est lu pendant qu'il tourne. Avec le plugin, les lectures sont
enregistrées dans Jellyfin et reviennent dès que Jellystics redémarre.

## Migration et données

### Puis-je importer mon historique depuis Jellystat ?

Oui. Faites une sauvegarde dans Jellystat, copiez le fichier JSON dans `/app/data/backups/` du conteneur Jellystics, et
restaurez-le depuis **Réglages → Sauvegardes**. Voir [sauvegarde et restauration](/docs/administration/backup-restore).

### Puis-je importer l'historique du plugin Playback Reporting ?

Oui, de plusieurs façons : via le plugin Jellystics, avec la tâche **Jellyfin Playback Reporting Plugin Sync**, ou avec
un export TSV. Voir [importer Playback Reporting](/docs/integrations/import-playback-reporting).

### Un import va-t-il créer des doublons ?

Non. Une lecture déjà enregistrée par une autre source (même personne, même titre, début à environ 2 minutes près,
durée similaire) est ignorée.

### Comment déplacer Jellystics vers un nouveau serveur ?

Faites un dump de la base, restaurez-le sur le nouveau serveur et gardez le même `JWT_SECRET`. Pas à pas dans
[sauvegarde et restauration](/docs/administration/backup-restore).

### Puis-je supprimer une lecture ?

Pas depuis le tableau de bord. L'[API HTTP](/docs/reference/http-api) a un point d'accès pour supprimer des lectures
par identifiant, pour un usage avancé.

## Exploitation

### Où changer le port ?

Changez la partie gauche du mappage `ports:` dans le fichier compose (`"8080:3000"`). Laissez `PORT` à 3000 : le
health check de l'image appelle le port 3000.

### Puis-je le placer derrière HTTPS ou un nom de domaine ?

Oui, à la racine d'un nom d'hôte (`https://stats.example.com/`, pas un sous-chemin). Voir
[reverse proxy](/docs/administration/reverse-proxy).

### Comment mettre à jour ?

```bash
docker compose pull
docker compose up -d
```

Les migrations de la base s'exécutent seules au démarrage. Faites d'abord une sauvegarde. Voir
[mettre à jour Jellystics](/docs/getting-started/update).

### Comment utiliser les versions bêta ?

Utilisez l'étiquette `beta` au lieu de `latest` : `ghcr.io/jellystics/jellystics:beta`. Les bêtas peuvent contenir des
bugs : sauvegardez d'abord.

### Puis-je écrire des scripts pour Jellystics ?

Oui. `/metrics` accepte une [clé d'API](/docs/administration/api-keys) ; l'API de statistiques accepte un jeton de
session obtenu en se connectant. Voir l'[API HTTP](/docs/reference/http-api).

## Et ensuite

::: cards
- [Dépannage](/docs/help/troubleshooting) Quand quelque chose ne fonctionne pas.
- [Glossaire](/docs/help/glossary) Toutes les définitions utilisées dans les chiffres.
:::
