---
title: Configurer le plugin
description: La page de réglages du plugin dans Jellyfin, l'adresse que Jellyfin utilise pour joindre Jellystics, le secret partagé, l'import d'historique et la purge.
---

Le plugin fonctionne sans aucun réglage : installez-le, redémarrez Jellyfin, et Jellystics se relie tout seul. Cette
page explique ce que vous pouvez changer, et le seul réglage qui demande souvent de l'attention : **l'adresse à
laquelle Jellyfin joint Jellystics**.

Il y a deux endroits à regarder :

| Où | Ce que vous y trouvez |
|---|---|
| **Jellyfin → Tableau de bord → Extensions → Jellystics** (ou **Jellystics** dans la section serveur du menu du tableau de bord) | La page du plugin lui-même : état, lien avec Jellystics, surcharge d'URL, import d'historique, purge. |
| **Jellystics → Réglages → Configuration → Plugin Jellystics** | Ce que voit Jellystics : état de la synchronisation, version, état du lien, adresse transmise au plugin, envoi de l'historique et resynchronisation. |

## La page de réglages du plugin

La page dans Jellyfin comporte quatre blocs. Ses libellés sont ceux du plugin, en anglais.

### Status (état)

Ce que le plugin contient en ce moment :

```txt
Version 0.2.1.0
1 840 plays, 3 512 library events, 412 marks, 96 logins
First play 2024-03-02
Sync cursor 58 231
```

Le **sync cursor** (curseur de synchronisation) est un numéro de version qui augmente à chaque écriture. Jellystics
s'en sert pour demander « tout ce qui a changé depuis la dernière fois » (voir la
[synchronisation](/docs/plugin/sync)).

### My statistics page (page Mes statistiques)

Indique si Jellystics s'est relié au plugin, et si Jellyfin arrive à le joindre.

| Message | Signification | Que faire |
|---|---|---|
| Not linked | Jellystics n'a pas encore envoyé son adresse. | Attendez 30 s. Vérifiez que la carte du plugin dans Jellystics est **Actif**. |
| Linked to `<url>` · reachable | Tout fonctionne. | – |
| UNREACHABLE from Jellyfin | Jellyfin n'arrive pas à ouvrir cette adresse. | Corrigez l'adresse : voir [plus bas](#ladresse-de-jellystics). |
| Jellystics rejected the shared secret | Le secret enregistré dans le plugin n'est pas celui qu'attend Jellystics. | Jellystics se relie de nouveau en quelques minutes. Si cela persiste, vérifiez qu'un seul Jellystics cible ce Jellyfin. |

Le champ **Jellystics URL override** (surcharge de l'URL de Jellystics) se trouve dans ce bloc ; voir
[plus bas](#option-2-la-surcharge-durl-dans-le-plugin).

### Importer l'historique

Importe l'historique du plugin officiel **Playback Reporting** dans le plugin Jellystics.

| Champ | Valeur |
|---|---|
| Path of playback_reporting.db | Laissez vide pour utiliser `<jellyfin data>/playback_reporting.db`, ou indiquez une copie. |

**Import history** enregistre le chemin et lance l'import en arrière-plan. La ligne d'état affiche
`read / imported / skipped / repaired` (lues / importées / ignorées / réparées).

Ce que fait l'import :

- il ouvre le fichier en **lecture seule**, 500 lignes à la fois : Playback Reporting n'est jamais modifié ;
- il donne à chaque ligne un identifiant stable (`pbr-<rowid>`) : relancer l'import ne crée jamais de doublon ;
- il fixe le début à l'heure enregistrée moins 20 secondes (Playback Reporting enregistre une lecture après ses 20
  premières secondes), dans le fuseau horaire du serveur ;
- il répare les durées impossibles : négative → 0, plus de 1,5 × la durée du titre → la durée du titre, plus de 12 h
  quand la durée est inconnue → 12 h. Les lignes réparées sont marquées et comptées dans **Qualité des données** ;
- il ignore les lignes qui chevauchent une lecture que le plugin a lui-même enregistrée ;
- il complète la série, la saison, l'album, la durée et la bibliothèque à partir de la bibliothèque Jellyfin actuelle
  quand le contenu existe encore.

Les lectures importées arrivent dans Jellystics par la synchronisation normale. Comparez avec les autres méthodes
d'import dans [Importer Playback Reporting](/docs/integrations/import-playback-reporting).

### Purger les lectures avant une date

Supprime définitivement les lectures **fermées** qui ont commencé avant la date choisie (minuit dans le fuseau horaire
de votre navigateur). Le bloc s'intitule **Purge plays before** dans le plugin.

::: danger La purge ne concerne que le plugin
Les lectures déjà synchronisées vers Jellystics n'y sont **pas** supprimées. Relancer l'import Playback Reporting
restaure les lignes purgées qui en venaient. Servez-vous-en pour alléger la base du plugin, pas pour nettoyer vos
statistiques.
:::

## L'adresse de Jellystics

Jellystics envoie au plugin son adresse et un secret, pour que le plugin puisse relayer la page **Mes statistiques**.
Le plugin appelle cette adresse **depuis le serveur Jellyfin**. Elle doit donc être joignable depuis Jellyfin, ce qui
n'est pas toujours l'adresse que vous tapez dans votre navigateur.

Par défaut, Jellystics la devine : `http://<IP de Jellystics sur la connexion vers Jellyfin>:<PORT>`. Le résultat est
visible dans Jellystics, **Réglages → Configuration → Plugin Jellystics → Adresse transmise au plugin**, suivi de
*détectée automatiquement* ou de *JELLYSTICS_PUBLIC_URL*.

| Votre installation | La devinette fonctionne-t-elle ? | Adresse à utiliser |
|---|---|---|
| Les deux conteneurs sur le même réseau Docker | En général, mais l'IP du conteneur change quand il est recréé | `http://jellystics:3000` (nom du conteneur) |
| Jellyfin installé directement sur l'hôte Docker | Souvent | `http://<IP locale de l'hôte>:3000` |
| Jellyfin sur une autre machine | **Non** : la devinette est une IP interne à Docker | `http://<IP locale de l'hôte Jellystics>:<port publié>` |
| Jellystics uniquement derrière un reverse proxy | Ça dépend | Son URL `https://`, si Jellyfin peut la résoudre et la joindre |

### Option 1 : JELLYSTICS_PUBLIC_URL (recommandé)

Définissez l'adresse dans le fichier compose de Jellystics : elle est la même pour chaque plugin et survit à une
réinstallation.

```yaml title="docker-compose.yml (service jellystics)"
    environment:
      # …
      JELLYSTICS_PUBLIC_URL: http://jellystics:3000
```

```bash
docker compose up -d
```

En moins d'une minute, **Adresse transmise au plugin** affiche la nouvelle valeur avec *JELLYSTICS_PUBLIC_URL*, et la
page du plugin dans Jellyfin indique *Linked to … · reachable*.

### Option 2 : la surcharge d'URL dans le plugin

Dans la page du plugin dans Jellyfin, remplissez **Jellystics URL override** et enregistrez. Elle l'emporte sur
l'adresse transmise par Jellystics. Laissez-la vide pour revenir à l'adresse transmise.

La valeur doit être une URL absolue en `http://` ou `https://`, sans paramètres, fragment ni identifiants, par exemple
`http://192.168.1.20:3000`.

### Vérifier que Jellyfin joint Jellystics

Depuis le conteneur Jellyfin (si `curl` est disponible dans son image) :

```bash
docker exec jellyfin curl -s http://jellystics:3000/api/me/health
```

| Réponse | Signification |
|---|---|
| `{"error":"invalid secret"}` | **Bon signe** : Jellystics a répondu ; il refuse seulement parce que le test n'envoie pas de secret. |
| `Could not resolve host` | Le nom est inconnu : les conteneurs ne partagent pas de réseau Docker. |
| `Connection refused` ou un délai dépassé | Mauvaise IP ou mauvais port, ou un pare-feu entre les deux. |

::: warning Deux Jellystics, un seul Jellyfin
Chaque instance de Jellystics génère son propre secret. Si deux instances (par exemple une de test) sont reliées au
même Jellyfin, elles remplacent sans cesse le secret l'une de l'autre, et **Mes statistiques** n'arrête pas de se
reconnecter. Ne reliez qu'une seule instance à un serveur Jellyfin donné.
:::

## Le secret partagé

- Jellystics le génère une fois (32 octets aléatoires) et le garde dans sa base de données.
- Il l'envoie au plugin avec son adresse (`POST /Jellystics/Link`), puis de nouveau chaque fois que le plugin signale un
  autre secret, une autre adresse ou l'absence de lien.
- Le plugin ne le stocke que dans sa configuration XML et ne le renvoie jamais : son API n'en montre qu'une empreinte
  (les 16 premiers caractères hexadécimaux de son SHA-256), que Jellystics compare à la sienne.
- Le plugin l'ajoute à chaque requête **Mes statistiques** qu'il relaie ; Jellystics refuse toute requête qui ne l'a
  pas.

Vous ne le saisissez jamais nulle part.

## La carte du plugin dans Jellystics

**Réglages → Configuration → Plugin Jellystics** :

| Élément | Signification |
|---|---|
| **Actif** / **Ne synchronise plus** / **Non détecté** | Actif (a répondu il y a moins de 2 minutes) / aucune synchronisation réussie depuis 2 minutes, le suivi enregistre les lectures / le plugin n'est pas installé. |
| Version, Schéma d'API | La version du plugin et l'API qu'il parle, avec celle que Jellystics prend en charge. |
| Dernière synchro, Lectures synchronisées | Quand Jellystics a lu le plugin pour la dernière fois, et combien de lectures du plugin il détient. |
| Dernière erreur | La dernière erreur de synchronisation, s'il y en a une. |
| Page « Mes statistiques » | **Active**, **Jellystics injoignable depuis Jellyfin**, **Reconnexion en cours** ou **Pas encore reliée**, avec l'**Adresse transmise au plugin**. |
| **Sauvegarder l'historique dans le plugin** | Copie dans le plugin les lectures que Jellystics a enregistrées lui-même : [détails](/docs/plugin/sync#sauvegarder-lhistorique-dans-le-plugin). |
| **Resynchroniser depuis le plugin** | Relit tout ce que le plugin a enregistré : [détails](/docs/plugin/sync#resynchroniser-depuis-le-plugin). |

![Carte du plugin](shot:settings-plugin "La carte du plugin dans Jellystics, avec le lien Mes statistiques et les actions sur l'historique.")

## Et ensuite

::: cards
- [Comment les lectures sont mesurées](/docs/plugin/tracking) Les règles du plugin.
- [Mes statistiques](/docs/plugin/my-statistics) Ce que voient les utilisateurs et comment fonctionne le relais.
:::
