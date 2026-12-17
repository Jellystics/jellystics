---
title: Comment les lectures sont mesurées
description: Les règles exactes qu'utilise le plugin pour transformer les événements de lecture de Jellyfin en lectures, temps de lecture, pauses, déplacements et temps sauté.
---

Le plugin transforme les événements de lecture de Jellyfin en un enregistrement par lecture. Cette page donne les
règles exactes, pour savoir ce que signifie un chiffre et pourquoi deux lectures du même film peuvent afficher des temps
de lecture différents.

## Les événements pris en compte

Le plugin écoute les événements `PlaybackStart`, `PlaybackProgress` et `PlaybackStopped` de Jellyfin. Les clients
signalent régulièrement leur progression pendant la lecture.

Un événement est ignoré quand :

- il n'a pas de contenu ou pas d'utilisateur ;
- il est **automatique** : une progression générée par le serveur lui-même, et non signalée par un client ;
- le contenu est un **bonus** (bande-annonce, making-of…) ou un **média de thème** (musiques et vidéos de thème).

## Une lecture, une clé

Une lecture est identifiée par le `PlaySessionId` que Jellyfin attribue à la lecture, ou par
`device | user | item` quand le client n'en envoie pas. Un *arrêt* sans identifiant de session est rattaché à la
lecture ouverte du même appareil, utilisateur et contenu.

| Situation | Résultat |
|---|---|
| *Début* pour une nouvelle clé | Une nouvelle lecture s'ouvre immédiatement. |
| *Début* sur un appareil où le même utilisateur a déjà une lecture ouverte | La lecture précédente est fermée à cet instant (lecture automatique de l'épisode suivant, par exemple). |
| Nouveau *début* pour la même clé et le même contenu | Traité comme une progression : la lecture n'est pas coupée en deux. |
| Événement pour une lecture fermée il y a moins de 2 minutes | Ignoré (événements tardifs). |
| Aucun événement pendant **5 minutes** en lecture | La lecture est fermée à son dernier événement. |
| Aucun événement pendant **60 minutes** en pause | La lecture est fermée à son dernier événement. |

## Temps de lecture, pauses et déplacements

Chaque événement est appliqué dans son ordre d'arrivée. Avec `dt` le temps réel écoulé depuis l'événement précédent et
`dp` la variation de position dans le média :

```txt title="Règles de comptabilité"
if the player was playing:
    WatchedMs += (dp unknown) ? dt : min(dt, max(dp, 0) + 2 s)
if the player was paused:
    PausedMs  += dt

expected = real time since the last known position while playing, 0 while paused
if dp > expected + 5 s:   SeekCount += 1, SkippedMs += dp - expected   # déplacement en avant
if dp < -5 s:             SeekCount += 1                               # retour en arrière

playing → paused (not on stop): PauseCount += 1
WatchedMs is always capped at the real time since the start.
```

Ce que cela signifie en pratique :

- **Le temps de lecture ne dépasse jamais le temps réel**, ni la distance parcourue par la position, plus 2 secondes de
  marge.
- Une pause, la mise en mémoire tampon ou un retour en arrière n'ajoutent rien au temps de lecture.
- Un déplacement en avant compte comme un déplacement **et** enregistre le temps sauté. C'est ainsi que les génériques
  passés sont détectés.
- Un client qui se met en pause juste avant de s'arrêter n'ajoute pas de pause.

### Un exemple

Quelqu'un lance un épisode, passe le générique de 90 secondes au bout de 5 secondes, fait une pause de 10 minutes pour
dîner, puis regarde jusqu'au générique de fin et s'arrête.

| Valeur | Résultat |
|---|---|
| Temps de lecture | Le temps réellement passé à regarder, sans la pause de 10 minutes ni les 90 secondes sautées. |
| Temps en pause / pauses | 10 minutes / 1 pause. |
| Déplacements / temps sauté | 1 déplacement / environ 90 secondes sautées. |
| Lu jusqu'au bout | Selon ce qu'indique Jellyfin à l'arrêt. |

## Pistes et transcodage

- Les **pistes audio et de sous-titres** sont lues au début et à chaque événement de progression. Chaque changement est
  consigné avec son heure, son type, son index et sa langue. Le temps de lecture est compté par piste audio : à la fin,
  la piste regardée le plus longtemps devient la piste et la langue audio de la lecture.
- Le **transcodage**, d'après les informations de transcodage de Jellyfin, actualisées à chaque progression : méthode
  de lecture, codecs vidéo et audio source et cible, vidéo et audio directs ou non, résolution de sortie, débit et
  fréquence d'images, accélération matérielle, raisons du transcodage, plage vidéo (SDR, HDR10, Dolby Vision…) et
  résolution source.
- **Local ou à distance**, d'après l'IP du client. Le loopback, les plages IPv4 privées (10/8, 172.16/12,
  192.168/16), le link-local et les adresses IPv6 unique-local et site-local sont locaux ; tout le reste est à
  distance ; inconnu sans adresse.

## Fin d'une lecture

- À l'*arrêt* : l'heure de fin, la position finale et l'indicateur **lu jusqu'au bout** de Jellyfin sont enregistrés.
- Quand la lecture est fermée par l'un des délais ci-dessus, ou au démarrage après un plantage, **lu jusqu'au bout**
  reste inconnu et la fin correspond au dernier événement.

Jellystics compte une vue comme *terminée* quand l'indicateur de Jellyfin le dit (pour les films et épisodes de 5
minutes ou plus), et sinon quand la lecture a atteint 90 % de la durée. Le seuil propre à Jellyfin est de 90 % par
défaut.

## Enregistrement et plantages

- Les lectures ouvertes sont enregistrées toutes les **15 secondes** (point de contrôle) ; les lectures fermées,
  immédiatement.
- Lors d'un arrêt propre, les lectures en cours sont enregistrées comme ouvertes.
- Au démarrage, chaque lecture encore ouverte est fermée à son dernier point de contrôle : **environ 15 secondes au plus
  sont perdues** après un plantage.
- Toutes les écritures passent par une file unique en arrière-plan, réessayée une fois en cas d'échec. La lecture dans
  Jellyfin n'attend jamais la base de données.

## Comparaison avec le suivi de Jellystics

Le suivi intégré à Jellystics, utilisé quand le plugin est absent ou ne répond plus, applique la même idée à des
instantanés pris toutes les 5 secondes : chaque relevé ajoute la progression en avant de la position, plafonnée au temps
écoulé plus 2 secondes, et un client qui se tait plus de 45 secondes cesse d'être compté. Il ne voit ni les
déplacements, ni l'arrêt exact, ni ce qui se passe pendant que Jellystics est arrêté. Les lectures enregistrées par
chaque source sont comptées dans **Réglages → Configuration → Qualité des données**.

## Et ensuite

::: cards
- [Données collectées](/docs/plugin/collected-data) Tous les champs que stocke le plugin.
- [Synchronisation avec Jellystics](/docs/plugin/sync) Comment ces lectures arrivent dans le tableau de bord.
:::
