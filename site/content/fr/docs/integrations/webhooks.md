---
title: Webhooks
description: Envoyer des notifications Discord quand une tâche démarre, se termine ou échoue, quand une sauvegarde est faite, ou quand une clé d'API est créée ou supprimée.
---

Les webhooks publient un message dans un salon **Discord** quand quelque chose se passe dans Jellystics : une
synchronisation nocturne a échoué, une sauvegarde est terminée, quelqu'un a créé une clé d'API. C'est le moyen le plus
simple de savoir que vos tâches planifiées fonctionnent toujours.

![Réglages des webhooks](shot:settings-webhooks "Réglages → Webhooks : chaque webhook avec ses événements, un bouton de test et son dernier déclenchement.")

::: note Notifications de lecture
Les webhooks concernent les tâches, les sauvegardes et les clés d'API. Pour être prévenu quand quelqu'un lance un film,
utilisez les [notifications push](/docs/integrations/push-notifications).
:::

## Événements

| Événement | Envoyé quand | Champs du message |
|---|---|---|
| **Tâche démarrée** | Une tâche démarre : Full Jellyfin Sync, Recently Added Sync, Backup, import Playback Reporting. | Tâche |
| **Tâche terminée** | La tâche s'est terminée sans erreur. | Tâche, durée |
| **Tâche en échec** | La tâche s'est arrêtée sur une erreur. | Tâche, durée |
| **Sauvegarde terminée** | Une sauvegarde a été écrite, par la tâche planifiée ou avec **Créer une sauvegarde**. | Fichier, quand il est connu |
| **Clé API créée** | Une clé a été créée dans **Réglages → Clés API**. | Nom de la clé |
| **Clé API supprimée** | Une clé a été supprimée. | Nom de la clé |

Les tâches lancées à la main comme les tâches planifiées envoient des événements. Les traitements de fond (suivi,
synchronisation du plugin), non.

## Ajouter un webhook Discord

::: steps
### Créer le webhook dans Discord

Dans Discord, ouvrez les paramètres du salon qui recevra les messages : **Modifier le salon → Intégrations →
Webhooks → Nouveau webhook**. Donnez-lui un nom, puis cliquez sur **Copier l'URL du webhook**. Elle ressemble à :

```txt
https://discord.com/api/webhooks/123456789012345678/AbCdEf…
```

::: danger L'URL est un mot de passe
Toute personne qui a cette URL peut publier dans votre salon. Ne la partagez pas et ne la versionnez pas dans un dépôt.
:::

### L'ajouter dans Jellystics

Ouvrez **Réglages → Webhooks** et cliquez sur **Ajouter un webhook**.

| Champ | Quoi saisir |
|---|---|
| **Nom** | Texte libre, pour vous : `Salon ops`. |
| **URL du webhook Discord** | L'URL copiée depuis Discord. Seules les URL `discord.com/api/webhooks/…` sont acceptées. |
| **Nom du bot** | Le nom affiché dans Discord. Par défaut : `jellystics_bot`. |
| **URL de l'avatar du bot** | Facultatif : l'URL d'une image pour le bot. |
| **Notifications** | Cochez au moins un événement. |

Cliquez sur **Créer**. Le webhook apparaît dans la liste, **Activé**.

### Envoyer un test

Cliquez sur le bouton en forme d'avion en papier (**Envoyer un test à …**) du webhook. Jellystics publie un exemple de
message *Task Completed*. Vous devez voir *Notification de test envoyée*, et le message dans Discord une seconde plus
tard. *Échec du test* signifie que Jellystics n'a pas pu joindre Discord, ou que Discord a répondu par une erreur : un
webhook supprimé dans Discord répond `404 Unknown Webhook`.

### Le voir fonctionner

La prochaine fois qu'un événement sélectionné se produit, le webhook publie dans Discord et affiche
**Dernier déclenchement** avec la date.
:::

## L'avatar du bot

Si **URL de l'avatar du bot** est vide, Jellystics utilise `<URL publique de Jellystics>/logo.png`, d'après
**Réglages → Configuration → Serveur Jellyfin → URL publique de Jellystics**. Discord télécharge l'image depuis ses
propres serveurs : elle ne s'affiche donc que si cette adresse est joignable depuis Internet. Sinon, laissez les deux
vides (Discord affiche son avatar par défaut) ou faites pointer l'avatar vers n'importe quelle image publique.

## Gérer les webhooks

- **Activé** désactive un webhook sans le supprimer.
- Le bouton crayon le modifie, sans l'activer ni le désactiver ; la corbeille le supprime.
- Plusieurs webhooks peuvent écouter le même événement, par exemple les échecs dans un salon d'alertes et tout le reste
  dans un salon de journaux.

## D'autres destinations que Discord

Le tableau de bord ne crée que des webhooks Discord. Pour une autre destination, comme Home Assistant ou ntfy, créez le
webhook par l'[API](/docs/reference/http-api) avec `POST /webhooks/` :

```json title="POST /webhooks/"
{
  "name": "ntfy",
  "url": "http://192.168.1.30/jellystics",
  "method": "POST",
  "trigger_type": "discord",
  "discord_events": ["task_failed"],
  "headers": { "Title": "Jellystics" },
  "payload": { "message": "A Jellystics task failed" },
  "enabled": true
}
```

`method` et `headers` sont utilisés tels quels. `payload`, quand il est défini, est envoyé à la place du message
Discord : c'est un objet JSON fixe, sans les détails de l'événement. Les adresses de votre réseau sont autorisées ; les
adresses link-local et de métadonnées cloud sont refusées.

## Quand rien n'arrive

| Vérification | Comment |
|---|---|
| Jellystics joint Discord | `docker exec jellystics wget -qO- https://discord.com/api/v10/gateway` doit afficher un petit JSON. |
| Le webhook existe toujours dans Discord | Envoyez un test : un webhook supprimé dans Discord affiche *Échec du test*. |
| L'événement est sélectionné et le webhook est **Activé** | Regardez les badges sous le nom du webhook. |

Chaque message est envoyé une seule fois, avec un délai maximal de 10 secondes et sans nouvelle tentative : si Discord
ou votre connexion est indisponible à ce moment-là, le message est perdu. Le journal du conteneur indique alors
`[webhook] … not delivered`, et le résultat de la tâche reste visible dans **Réglages → Journaux**.

## Et ensuite

::: cards
- [Notifications push](/docs/integrations/push-notifications) Des alertes de lecture sur votre téléphone.
- [Tâches](/docs/administration/tasks) Ce que fait chaque tâche et quand elle tourne.
:::
