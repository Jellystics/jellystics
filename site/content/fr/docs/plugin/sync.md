---
title: Synchronisation avec Jellystics
description: Comment Jellystics détecte le plugin, lit ses données toutes les 30 secondes, évite les doublons avec son propre suivi et lui renvoie son historique.
---

Jellystics **tire** les données du plugin ; le plugin n'envoie jamais de données à Jellystics de lui-même. Les seuls
appels du plugin vers Jellystics sont la vérification de santé du lien **Mes statistiques** et le relais de cette
page.

## Détection

Toutes les **30 secondes**, Jellystics appelle `GET /Jellystics/Info` sur le serveur Jellyfin, avec la clé d'API
Jellyfin qu'il utilise déjà.

| Réponse | Ce que fait Jellystics |
|---|---|
| `404` | Le plugin n'est pas installé. La carte indique **Non détecté** ; le suivi enregistre les lectures. |
| Un `schemaVersion` que Jellystics ne prend pas en charge | Le plugin est ignoré ; la carte signale le schéma comme non pris en charge. |
| Un `schemaVersion` pris en charge | Le plugin est détecté et la synchronisation tourne. |

## Lecture des changements

Le plugin expose quatre flux : les lectures, les événements de bibliothèque, les événements de données utilisateur et
les connexions. Pour chacun, Jellystics garde un **curseur**, la dernière version lue, et demande ce qui a changé
depuis :

```http
GET /Jellystics/Plays?since=58231&limit=500
```

```json
{ "items": [ … ], "next": 58731, "hasMore": true }
```

Jellystics enregistre `next` après chaque page et continue tant que `hasMore` vaut true, jusqu'à 1 000 pages par
passage ; la suite vient au passage suivant. Les lectures en cours reçoivent une nouvelle version à chaque point de
contrôle du plugin : elles sont donc relues à mesure qu'elles avancent. Un long film est enregistré pendant sa
lecture, mis à jour toutes les 30 secondes et finalisé à l'arrêt.

## Qui enregistre les lectures

Le plugin est **actif** quand sa dernière synchronisation réussie date de moins de **2 minutes**.

| État du plugin | Qui écrit les lectures |
|---|---|
| **Actif** | Le plugin. Le suivi surveille toujours les sessions pour la page En direct et les notifications, mais n'écrit aucune lecture. |
| **Ne synchronise plus** | Le suivi. Ses lectures sont conservées, sauf si une lecture terminée du plugin les couvre déjà. |
| **De nouveau actif** | Le plugin. Ses lectures terminées remplacent les lectures du suivi qu'elles couvrent. |

Comment les doublons sont supprimés :

- après chaque page, une lecture du suivi couverte par une lecture du plugin (même utilisateur, contenu et appareil,
  comprise dans la lecture du plugin avec 10 secondes de marge) est supprimée ;
- après chaque passage, la même vérification est refaite sur les dernières 24 heures ;
- quand le plugin est inactif depuis plus d'une heure, ses lectures encore ouvertes depuis plus d'une heure sont
  fermées.

::: warning Gardez les horloges synchronisées
Le rapprochement compare les heures de début enregistrées par Jellyfin à celles enregistrées par Jellystics. Si les
horloges des deux machines dérivent, des doublons peuvent subsister. Utilisez NTP sur les deux.
:::

## Réinitialisation et resynchronisation

Jellystics relit tout depuis le début quand :

- l'**identifiant de base** du plugin a changé, ou son curseur a reculé : la base du plugin a été supprimée, remplacée
  ou restaurée ;
- vous cliquez sur **Resynchroniser depuis le plugin** ;
- vous restaurez une sauvegarde de Jellystics.

Les écritures sont idempotentes : lire deux fois une lecture la met à jour, sans jamais la dupliquer.

### Resynchroniser depuis le plugin

**Réglages → Configuration → Plugin Jellystics → Resynchroniser depuis le plugin** relit toutes les lectures et tous
les événements enregistrés par le plugin. Utilisez-le après la restauration d'une sauvegarde, ou si vous soupçonnez des
lectures manquantes. Rien n'est perdu : les lectures déjà synchronisées sont mises à jour, et une lecture enregistrée
deux fois (par le suivi ou un import, et par le plugin) est remplacée par la version du plugin.

## Sauvegarder l'historique dans le plugin

Si vous utilisiez Jellystics avant d'installer le plugin, ses lectures plus anciennes n'existent que dans Jellystics.
**Sauvegarder l'historique dans le plugin** les copie dans la base du plugin, pour que celui-ci détienne tout votre
historique.

::: steps
### Lancer la sauvegarde

Dans Jellystics, ouvrez **Réglages → Configuration → Plugin Jellystics** et cliquez sur
**Sauvegarder l'historique dans le plugin**.

### Suivre l'avancement

La carte affiche `envoyées / total lectures envoyées`. Jellystics envoie les films, épisodes et pistes qui ont un
utilisateur, un contenu et une date de début, dans l'ordre, par lots de 500.

### Lire le résultat

Une fois terminé, la carte indique combien de lectures ont été **ajoutées**, étaient **déjà présentes** et ont été
**rejetées**.
:::

- Le plugin les enregistre avec la source `import-jellystics` et ignore les identifiants qu'il possède déjà : la
  relancer est sans risque.
- L'avancement est enregistré après chaque lot. Après une erreur ou un redémarrage de Jellystics,
  **Reprendre la sauvegarde** continue là où elle s'était arrêtée.
- Les lectures reviennent dans Jellystics par la synchronisation normale et sont rapprochées des lignes existantes :
  aucun doublon.

## Le lien Mes statistiques

Après chaque synchronisation réussie, Jellystics vérifie que le plugin connaît son adresse et son secret, et les lui
envoie (`POST /Jellystics/Link`) quand :

- le plugin n'est pas relié ;
- le plugin détient une autre adresse, ou un secret avec une autre empreinte ;
- le plugin signale que son secret a été refusé (au plus toutes les 5 minutes).

L'adresse est `JELLYSTICS_PUBLIC_URL`, ou le `http://<IP>:<PORT>` détecté automatiquement. Un lien qui échoue est
réessayé au bout de 30 secondes, puis après des délais de plus en plus longs, jusqu'à 30 minutes ; un lien en échec
n'arrête jamais la synchronisation des données.

Voir [configurer le plugin](/docs/plugin/configuration#ladresse-de-jellystics) pour choisir l'adresse, et
[Mes statistiques](/docs/plugin/my-statistics) pour le relais.

## Qualité des données

**Réglages → Configuration → Qualité des données** montre d'où viennent les lectures d'une période, et ce que chaque
source a capturé.

| Source | Précision |
|---|---|
| Plugin Jellystics | Exact : événements de lecture de Jellyfin (début, pauses, sauts, arrêt). |
| Suivi Jellystics | Sessions relevées toutes les 5 s : temps de visionnage précis à quelques secondes près. |
| Imports Playback Reporting | Heure de début approximative, pas de pauses ; durées impossibles réparées. |
| Autres imports | Par exemple l'historique Jellystics revenant du plugin : au mieux la précision du suivi. |
| Sauvegarde restaurée | Lignes restaurées sans leur origine : précision inconnue. |

La carte indique aussi depuis quand les données du plugin existent, combien de durées importées ont été réparées, et
combien de lectures n'ont pas de date exploitable (elles sont exclues de toutes les statistiques).

## Et ensuite

::: cards
- [Mes statistiques](/docs/plugin/my-statistics) La page que reçoit chaque utilisateur.
- [API du plugin](/docs/plugin/api) Les routes utilisées par la synchronisation.
:::
