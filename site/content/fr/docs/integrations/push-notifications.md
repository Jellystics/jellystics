---
title: Notifications push
description: Recevoir une notification sur votre téléphone quand quelqu'un démarre ou arrête un film ou un épisode, avec Jellystics installé comme application.
---

Jellystics peut prévenir votre téléphone quand quelqu'un démarre ou arrête un film ou un épisode sur votre serveur
Jellyfin. Il utilise le Web Push standard : ni application supplémentaire, ni compte chez un service tiers. La
notification vient de Jellystics installé sur votre écran d'accueil.

![Réglages des notifications](shot:settings-notifications "Réglages → Notifications dans l'application installée : activez les notifications pour cet appareil, puis envoyez un test.")

## Ce que vous recevez

| Quand | Titre | Texte |
|---|---|---|
| Un film démarre | *Alice regarde* | *Inception (2010)* |
| Un épisode démarre | *Alice regarde* | *Severance · S02E05 – Trojan's Horse* |
| Une lecture s'arrête | *Alice a arrêté* | Le titre, puis le temps de lecture et jusqu'où elle est allée : *1 h 52 (94 %)* |

- L'arrêt **remplace** la notification de début de la même lecture : vous n'accumulez pas deux messages par lecture.
- Toucher une notification ouvre la page **En direct**.
- Seulement les **films et épisodes** : pas de musique, pas de bandes-annonces.
- Vous n'êtes **jamais notifié de vos propres lectures**, et les utilisateurs et bibliothèques non suivis n'envoient rien.
- Les notifications sont rédigées dans la langue qu'avait l'application quand vous les avez activées (anglais,
  français ou espagnol).

## Prérequis

| Prérequis | Pourquoi |
|---|---|
| Jellystics servi en **HTTPS** | Les navigateurs n'autorisent les applications installées et le push que sur des origines sécurisées. Utilisez un [reverse proxy](/docs/administration/reverse-proxy) avec un certificat. |
| Jellystics **installé** sur l'écran d'accueil et ouvert depuis son icône | Les réglages ne proposent les notifications que dans l'application installée. |
| Un téléphone compatible Web Push | Sur iPhone et iPad, iOS ou iPadOS **16.4** ou plus récent. Android avec Chrome, Firefox ou Edge. |
| Un accès sortant à Internet depuis le conteneur Jellystics | Les notifications passent par le service push du navigateur du téléphone (Apple, Google ou Mozilla). |
| Un compte administrateur Jellyfin | Comme pour le reste du tableau de bord. |

## Les activer

::: steps
### Ouvrir Jellystics sur votre téléphone

Ouvrez l'adresse HTTPS de Jellystics dans **Safari** sur iPhone, ou dans **Chrome** sur Android, et connectez-vous.

### L'installer sur l'écran d'accueil

::: tabs
@tab iPhone et iPad
Touchez **Partager**, puis **Sur l'écran d'accueil**, puis **Ajouter**.
@tab Android
Ouvrez le menu du navigateur (⋮) et choisissez **Installer l'application** ou **Ajouter à l'écran d'accueil**.
:::

### L'ouvrir depuis son icône

Fermez le navigateur et ouvrez **Jellystics** depuis la nouvelle icône. Elle s'ouvre sans la barre d'adresse du
navigateur : c'est l'application installée. Reconnectez-vous si on vous le demande.

### Activer les notifications

Allez dans **Réglages → Notifications** et activez **Activer les notifications sur cet appareil**. Votre téléphone
demande l'autorisation : touchez **Autoriser**.

### Envoyer un test

Touchez **Envoyer une notification de test**. En quelques secondes, le téléphone affiche *Les notifications de lecture
sont activées sur cet appareil.* et l'application indique *Notification de test envoyée.*
:::

Recommencez sur chaque appareil à notifier. Chaque administrateur peut activer les notifications sur ses propres
appareils.

## Messages possibles

| Message dans Réglages → Notifications | Cause | Solution |
|---|---|---|
| *Les notifications ne fonctionnent que dans l'application installée…* | Jellystics est ouvert dans un onglet du navigateur. | Installez-le sur l'écran d'accueil et ouvrez-le depuis son icône. |
| *Cet appareil ne prend pas en charge les notifications push…* | iOS trop ancien, ou navigateur sans Web Push. | Mettez iOS à jour en 16.4 ou plus récent, ou utilisez un navigateur compatible. |
| *Les notifications sont bloquées pour Jellystics…* | L'autorisation a été refusée une fois. | Autorisez les notifications pour Jellystics dans les réglages du téléphone, puis basculez de nouveau l'interrupteur. |
| *Aucun appareil abonné n'a reçu la notification.* | Le test n'a atteint aucun appareil. | Désactivez puis réactivez l'interrupteur ; vérifiez l'accès sortant à Internet depuis le conteneur. |

## Bon à savoir

- **Se déconnecter** de Jellystics supprime l'abonnement aux notifications de cet appareil. Se reconnecter dans
  l'application installée le réabonne si l'autorisation est toujours accordée.
- Les notifications sont envoyées par la surveillance des sessions de Jellystics, toutes les 5 secondes, que le plugin
  soit installé ou non. Un démarrage est notifié en 5 secondes environ.
- Une notification de plus de 10 minutes est abandonnée par le service push : si le téléphone était hors ligne un
  moment, vous ne recevez pas une rafale de vieux messages.
- Les clés de signature (VAPID) sont générées par Jellystics à la première utilisation et stockées dans sa base. Si vous
  réinitialisez la base, désactivez puis réactivez les notifications sur chaque appareil.

## Et ensuite

::: cards
- [Reverse proxy](/docs/administration/reverse-proxy) Servez Jellystics en HTTPS.
- [La page En direct](/docs/dashboard/live) Ce qui s'ouvre quand vous touchez une notification.
- [Webhooks](/docs/integrations/webhooks) Des alertes de tâches et de sauvegardes sur Discord.
:::
