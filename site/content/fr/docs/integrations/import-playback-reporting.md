---
title: Importer Playback Reporting
description: Récupérer dans Jellystics l'historique du plugin officiel Jellyfin Playback Reporting, avec la méthode adaptée à votre installation.
---

Si vous utilisiez le plugin officiel **Playback Reporting** avant Jellystics, vos lectures passées sont dans sa base de
données. Vous pouvez les importer, pour que vos statistiques remontent à plusieurs années au lieu de commencer
aujourd'hui. Les imports ne créent jamais de doublons : une lecture déjà enregistrée par une autre source est ignorée.

## Choisir une méthode

| Méthode | À utiliser quand | Où |
|---|---|---|
| **1. Via le plugin Jellystics** (recommandé) | Le plugin Jellystics est installé. | Jellyfin : réglages du plugin → **Import history** |
| **2. Tâche planifiée** | Playback Reporting est toujours installé et vous n'utilisez **pas** le plugin Jellystics. | Jellystics : **Réglages → Tâches** |
| **3. Envoi de fichier** | Vous n'avez qu'un fichier d'export (TSV ou TXT), par exemple d'un ancien serveur. | Jellystics : **Réglages → Tâches → Importer des données Playback Reporting** |

Utilisez **une seule** méthode. Dès que le plugin Jellystics est détecté, la tâche planifiée (méthode 2) ne fait plus
rien, pour éviter d'importer deux fois le même historique.

## 1. Via le plugin Jellystics

Le plugin lit directement le fichier de base de Playback Reporting, répare ce qui doit l'être, et garde le résultat dans
sa propre base. Jellystics le reçoit ensuite par la synchronisation normale.

::: steps
### Ouvrir les réglages du plugin

Dans Jellyfin, ouvrez **Tableau de bord → Extensions → Jellystics** (ou **Jellystics** dans le menu du tableau de bord).

### Vérifier le chemin

Dans le bloc d'import d'historique, laissez **Path of playback_reporting.db** vide pour utiliser le fichier du serveur
actuel (`<jellyfin data>/playback_reporting.db`), ou saisissez le chemin d'une copie, par exemple d'un ancien serveur.

### Lancer l'import

Cliquez sur **Import history**. L'import tourne en arrière-plan ; la ligne d'état affiche
`read / imported / skipped / repaired` (lues / importées / ignorées / réparées).

### Vérifier le résultat dans Jellystics

En moins d'une minute, les lectures arrivent dans Jellystics. **Réglages → Configuration → Qualité des données** les
compte sous **Imports Playback Reporting**, avec le nombre de durées réparées.
:::

Ce que fait l'import :

- il ouvre le fichier en **lecture seule** : Playback Reporting n'est pas modifié et peut rester installé ;
- il donne à chaque ligne un identifiant stable : relancer l'import ne crée jamais de doublon ;
- il fixe le début à l'heure enregistrée moins 20 secondes (Playback Reporting enregistre une lecture après ses 20
  premières secondes) ;
- il répare les durées impossibles : négative → 0, plus de 1,5 × la durée du titre → la durée du titre, plus de 12 h
  quand la durée est inconnue → 12 h ;
- il ignore les lignes qui chevauchent une lecture que le plugin a lui-même enregistrée ;
- il complète la série, la saison, l'album, la durée et la bibliothèque à partir de la bibliothèque actuelle quand le
  contenu existe encore.

## 2. Tâche planifiée

Jellystics demande ses lignes au plugin Playback Reporting via l'API Jellyfin, avec la clé qu'il utilise déjà.

::: steps
### Vérifier que Playback Reporting est installé

Il doit être installé et actif sur le serveur Jellyfin auquel Jellystics est relié.

### Lancer la tâche

Dans Jellystics, ouvrez **Réglages → Tâches** et cliquez sur **Exécuter** sur **Jellyfin Playback Reporting Plugin
Sync**. Suivez la **Sortie des tâches** : elle indique *PlaybackReporting plugin detected*, le nombre de lignes
renvoyées, puis *PlaybackReporting plugin sync complete*.

### La planifier (facultatif)

Pour continuer à importer tant que vous utilisez Playback Reporting, activez **Planifier** (par défaut `0 4 * * *`,
chaque nuit à 4 h) et cliquez sur **Enregistrer**.
:::

Bon à savoir :

- Chaque passage ne lit que les nouvelles lignes, plus les 2 derniers jours (Playback Reporting continue de mettre à
  jour la durée des lignes récentes).
- Les lectures de moins d'un jour sont importées par un passage ultérieur, une fois leur durée définitive.
- Les lignes déjà enregistrées par le suivi de Jellystics, ou en cours de lecture, sont ignorées. Un décalage d'un
  fuseau horaire entier (`TZ` absent ou erroné) est aussi reconnu.
- Seuls les films, épisodes et pistes de musique sont importés.

| La sortie des tâches indique | Signification |
|---|---|
| *Jellystics plugin detected: skipping…* | Utilisez plutôt la méthode 1. |
| *PlaybackReporting plugin not detected. Skipping.* | Playback Reporting n'est pas installé sur ce serveur. |

## 3. Envoi de fichier

À utiliser pour un fichier d'export de Playback Reporting : du texte séparé par des tabulations, une lecture par ligne.

::: steps
### Récupérer le fichier

Exportez les données depuis Playback Reporting, ou prenez un fichier enregistré auparavant. Jellystics attend au moins
9 colonnes séparées par des tabulations par ligne, dans l'ordre de Playback Reporting : date, identifiant utilisateur,
identifiant du contenu, type de contenu, nom du contenu, méthode de lecture, client, appareil, durée en secondes. Une
première ligne contenant `DateCreated` est considérée comme un en-tête et ignorée.

### L'envoyer

Dans Jellystics, ouvrez **Réglages → Tâches**. Dans **Importer des données Playback Reporting**, cliquez sur
**Choisir un fichier**, sélectionnez le fichier `.tsv` ou `.txt`, puis cliquez sur **Importer**.

### Lire le résultat

Un message indique *N entrées importées*. Les lectures déjà enregistrées par une autre source (suivi, plugin, autres
imports) ne sont pas comptées.
:::

- Les durées négatives deviennent 0, et les durées excessives sont plafonnées par rapport à la durée du média.
- Les lignes de moins de 9 colonnes sont ignorées.
- Envoyer de nouveau le même fichier ne crée aucun doublon.

## Après l'import

- **Qualité des données**, dans **Réglages → Configuration**, montre la part de l'historique qui vient de Playback
  Reporting. Ces lectures n'ont ni pauses, ni déplacements, ni position d'arrêt : leur complétion et leur statut
  « terminé » sont estimés.
- Les lectures importées comptent dans toutes les statistiques, comme les autres.
- Avec le plugin Jellystics installé, vous pouvez copier dans le plugin tout ce que détient Jellystics, imports compris :
  [sauvegarder l'historique dans le plugin](/docs/plugin/sync#sauvegarder-lhistorique-dans-le-plugin).

## Et ensuite

::: cards
- [Installer le plugin](/docs/plugin/install) La façon recommandée d'importer et d'enregistrer.
- [Tâches](/docs/administration/tasks) Planifications et sortie des tâches.
:::
