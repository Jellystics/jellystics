---
title: Pourquoi le plugin
description: Ce que le plugin Jellystics pour Jellyfin enregistre, pourquoi il est plus précis que l'interrogation périodique, et comment il travaille avec Jellystics.
---

Le plugin Jellystics tourne dans Jellyfin. Il enregistre chaque lecture à partir des événements du serveur lui-même,
garde l'historique complet dans sa propre base de données et offre à chaque utilisateur Jellyfin une page
**Mes statistiques** dans le menu de Jellyfin.

Jellystics fonctionne sans lui. Le plugin est ce qui transforme de bonnes statistiques en statistiques exactes.

## Interrogation contre événements

Sans le plugin, Jellystics **interroge** : toutes les 5 secondes, il demande à Jellyfin quelles sessions sont en
lecture et où elles en sont. C'est précis, mais il ne voit que des instantanés :

- ce qui se passe entre deux instantanés est déduit (un déplacement, une courte pause, le moment de l'arrêt) ;
- quand Jellystics est arrêté ou redémarre, personne ne regarde : les lectures de cette fenêtre sont manquées ;
- ce qui n'est pas une session de lecture est invisible : un fichier ajouté à une bibliothèque, une connexion, un
  épisode marqué comme vu à la main.

Avec le plugin, Jellyfin lui **pousse** chaque événement au moment où il se produit : début de lecture, chaque rapport
de progression, arrêt, modifications des bibliothèques, connexions, marquages « vu » et favoris. Le plugin est dans
Jellyfin : il n'en manque jamais un, même quand Jellystics est arrêté.

## Ce que le plugin ajoute

| | Sans le plugin | Avec le plugin |
|---|---|---|
| Source | `/Sessions` interrogé toutes les 5 s | Événements Jellyfin, en temps réel |
| Temps de lecture | Précis à quelques secondes près | Exact, d'après les événements de lecture |
| Pauses | Exclues du temps de lecture | Exclues, comptées et chronométrées |
| Déplacements et temps sauté | – | Comptés, avec le temps sauté en avant (génériques passés) |
| Changements d'audio et de sous-titres | Piste au moment du relevé | Chaque changement, avec la piste regardée le plus longtemps |
| « Lu jusqu'au bout » | Estimé (≥ 90 % de la durée) | Indiqué par Jellyfin |
| Jellystics arrêté ou en mise à jour | Lectures manquées | Rien de manqué |
| Plantage de Jellyfin | Lecture fermée quand elle disparaît | Environ 15 s perdues au plus |
| Ajouts et retraits dans les bibliothèques | Dates du catalogue (approximatives) | Événements réels |
| Connexions, y compris échouées | – | Enregistrées |
| Marqué vu à la main | – | Enregistré, avec la raison |
| Copie de l'historique dans Jellyfin | – | Historique complet dans `jellystics.db` |
| Mes statistiques pour les utilisateurs | – | Oui |

Où cela se voit dans le tableau de bord :

- **Analyses** : les génériques les plus passés.
- **Pages des films** : le « lu jusqu'au bout » tel que Jellyfin le mesure, et qui a marqué le film comme vu à la main.
- **Pages des épisodes** : la même chose, plus les sauts en avant.
- **Pages des séries** : les sauts en avant sur l'ensemble des épisodes.
- **Pages des utilisateurs** : les connexions, échecs compris.
- **Statistiques des bibliothèques** : ajouts et retraits réels, délai entre l'ajout et le premier visionnage.
- **Réglages → Configuration → Qualité des données** : quelle part de la période vient du plugin.

## Comment les deux travaillent ensemble

```txt title="Qui enregistre quoi"
Événements Jellyfin ──► plugin ──► jellystics.db ──(lu par Jellystics toutes les 30 s)──► Jellystics
Jellyfin /Sessions ─────────────(interrogé par Jellystics toutes les 5 s)───────────────► Jellystics
```

- Jellystics **tire** les données du plugin toutes les 30 secondes, avec la clé d'API Jellyfin qu'il possède déjà. Le
  plugin n'envoie jamais de données à Jellystics de lui-même.
- Tant que le plugin répond (**actif**), ses lectures font foi et le suivi de Jellystics n'alimente plus que la page
  En direct et les notifications.
- Si le plugin ne répond plus pendant 2 minutes, le suivi enregistre de nouveau les lectures. Au retour du plugin, sa
  version de chaque lecture remplace celle du suivi : ni trou, ni doublon.

Détails : [Synchronisation avec Jellystics](/docs/plugin/sync).

## Le plugin et Playback Reporting

Le plugin est basé sur le plugin officiel **Playback Reporting** (GPL-3), avec sa propre identité :

- les deux peuvent être installés côte à côte ;
- le plugin Jellystics peut **importer** l'historique de Playback Reporting, en réparant les durées impossibles ;
- dès que le plugin Jellystics est détecté, Jellystics cesse d'importer lui-même Playback Reporting, pour éviter les
  doublons.

Voir [Importer Playback Reporting](/docs/integrations/import-playback-reporting) pour choisir le bon import.

## Léger pour votre serveur

Les événements sont traités en mémoire et écrits par un unique processus d'écriture en arrière-plan : la lecture n'est
jamais ralentie. Les lectures ouvertes sont enregistrées toutes les 15 secondes. Une lecture occupe environ 1 Ko dans la
base ; rien n'est supprimé automatiquement.

## Prérequis

- Jellyfin **10.11**.
- Jellystics relié à ce serveur Jellyfin.
- Pour **Mes statistiques** uniquement : Jellyfin doit joindre Jellystics en HTTP.

## Et ensuite

::: cards
- [Installer le plugin](/docs/plugin/install) Depuis le dépôt du plugin, pas à pas.
- [Comment les lectures sont mesurées](/docs/plugin/tracking) Les règles exactes.
- [Mes statistiques](/docs/plugin/my-statistics) La page que reçoit chaque utilisateur.
:::
