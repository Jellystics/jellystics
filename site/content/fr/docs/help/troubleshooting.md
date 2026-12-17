---
title: Dépannage
description: Symptômes, causes et solutions des problèmes rencontrés avec Jellystics, des erreurs au démarrage aux lectures manquantes en passant par la page En direct.
---

Chaque entrée donne le **symptôme** que vous voyez, sa **cause** et la **solution**. La plupart des réponses commencent
par le journal du conteneur :

```bash
docker logs jellystics --tail 100
```

Voir [les journaux](/docs/administration/logs) pour savoir le lire.

## Démarrage

### Le conteneur s'arrête aussitôt avec `config: JWT_SECRET is required`

**Cause.** `JWT_SECRET` n'est pas défini, ou est vide.

**Solution.** Ajoutez-le dans l'`environment:` du service `jellystics`, avec une longue valeur aléatoire
(`openssl rand -hex 32`), puis `docker compose up -d`.

### `database: open db: … connection refused` ou `no such host`

**Cause.** Jellystics ne joint pas PostgreSQL : le conteneur de la base n'est pas encore démarré, `POSTGRES_IP` est
faux, ou les deux conteneurs ne sont pas sur le même réseau Docker.

**Solution.**

1. `docker compose ps` : `jellystics-db` doit être **healthy**. Gardez `depends_on: … condition: service_healthy`
   dans le fichier compose pour que Jellystics l'attende.
2. `POSTGRES_IP` doit être le nom du service de la base (`jellystics-db` dans le fichier par défaut), pas
   `localhost` : dans un conteneur, `localhost` désigne le conteneur lui-même.
3. Redémarrez : `docker compose up -d`.

### `password authentication failed for user "postgres"`

**Cause.** `POSTGRES_PASSWORD` diffère entre les deux conteneurs. PostgreSQL ne lit son mot de passe que la **première
fois**, quand il crée son volume : le changer ensuite dans le fichier compose n'a aucun effet sur la base.

**Solution.** Remettez le mot de passe d'origine dans le service `jellystics`, ou changez-le dans PostgreSQL :

```bash
docker exec -it jellystics-db psql -U postgres -c "ALTER USER postgres PASSWORD 'new-password';"
```

### `Error: Secret file '/run/secrets/…' does not exist`

**Cause.** Une variable `FILE__` pointe vers un fichier qui n'est pas monté dans le conteneur.

**Solution.** Vérifiez le bloc `secrets:` du service et le chemin. Voir les
[variables d'environnement](/docs/administration/environment-variables).

### `migrate: …` et le conteneur redémarre

**Cause.** Une migration de la base a échoué au démarrage, généralement sur une base restaurée à la main ou modifiée
en dehors de Jellystics.

**Solution.** Laissez la base telle quelle, notez la ligne d'erreur complète et ouvrez un ticket
(**Réglages → À propos → Ouvrir un ticket** sur une instance qui fonctionne, ou sur GitHub). Restaurez votre dernier
[dump](/docs/administration/backup-restore) pour revenir à un état fonctionnel.

### Le conteneur est **unhealthy**

**Cause.** Le health check appelle `/auth/isConfigured` chaque minute. Il répond `503` quand la base est injoignable.

**Solution.** Comme pour les erreurs de base ci-dessus. Consultez aussi `docker logs jellystics-db`.

## Configuration et connexion

### *Échec de la connexion à Jellyfin* sur la page de configuration

**Cause.** L'URL est celle qu'utilise *votre navigateur*, mais Jellystics se connecte depuis son conteneur.

**Solution.** Saisissez une adresse que le conteneur peut joindre :

| Où tourne Jellyfin | URL à saisir |
|---|---|
| Même fichier compose ou même réseau Docker | `http://jellyfin:8096` (le nom du service ou du conteneur) |
| Même machine, hors Docker ou sur un autre réseau | `http://192.168.1.10:8096` (l'IP locale de la machine) |
| Une autre machine | Son IP locale ou son adresse HTTPS |

`http://localhost:8096` ne fonctionne jamais depuis le conteneur. Vérifiez depuis le conteneur lui-même :

```bash
docker exec jellystics wget -qO- http://jellyfin:8096/System/Info/Public
```

### *Nom d'utilisateur ou mot de passe invalide*

**Cause.** Jellyfin a refusé les identifiants. **Solution.** Connectez-vous à l'application web de Jellyfin avec les
mêmes pour vérifier.

### *Accès administrateur requis*

**Cause.** Seuls les administrateurs Jellyfin peuvent utiliser le tableau de bord. **Solution.** Utilisez un compte
administrateur. Les autres utilisateurs ont la page [Mes statistiques](/docs/plugin/my-statistics) dans Jellyfin.

### *Serveur Jellyfin injoignable* à la connexion

**Cause.** Jellystics ne joint pas l'URL de Jellyfin enregistrée dans ses réglages (Jellyfin arrêté, adresse changée).

**Solution.** Démarrez Jellyfin, ou corrigez l'adresse dans **Réglages → Configuration** depuis une session qui
fonctionne encore. Si vous ne pouvez plus vous connecter du tout, voir l'entrée suivante.

### J'ai changé l'adresse de Jellyfin et je ne peux plus me connecter

**Cause.** La connexion passe par l'URL de Jellyfin enregistrée, qui est désormais fausse.

**Solution.** Mettez-la à jour dans la base, puis redémarrez :

```bash
docker exec -it jellystics-db psql -U postgres -d jellystics \
  -c "UPDATE app_config SET \"JF_HOST\" = 'http://192.168.1.10:8096';"
docker compose restart jellystics
```

### Je suis déconnecté à chaque redémarrage du conteneur

**Cause.** `JWT_SECRET` change à chaque démarrage (par exemple une valeur générée par un script).

**Solution.** Utilisez une valeur fixe dans le fichier compose ou un secret Docker.

### Je suis déconnecté au bout de quelques minutes

**Cause.** Jellyfin a révoqué le jeton de la session : l'appareil *Jellystics (…)* a été supprimé dans
**Jellyfin → Tableau de bord → Appareils**, ou l'utilisateur a perdu le rôle d'administrateur ou a été désactivé.
Jellystics vérifie toutes les 5 minutes.

**Solution.** Reconnectez-vous. Voir [Connexion et sessions](/docs/administration/sign-in-and-sessions).

### Des erreurs avec **Réessayer** partout, *session check unavailable, retry later*

**Cause.** La base est injoignable. La session est volontairement conservée : vous n'êtes pas déconnecté.

**Solution.** Vérifiez le conteneur de la base. Le tableau de bord revient tout seul une fois la base disponible.

## Lectures et statistiques

### Aucune lecture n'est enregistrée

Faites ces vérifications dans l'ordre :

1. **Jellystics voit-il la lecture ?** Lancez une vidéo et ouvrez **En direct**. Rien : Jellystics n'arrive pas à lire
   les sessions Jellyfin. Vérifiez l'URL de Jellyfin et la **clé d'API** dans **Réglages → Configuration** avec
   **Tester la connexion**.
2. **L'utilisateur est-il exclu du suivi ?** **Réglages → Configuration → Suivi** : l'interrupteur de l'utilisateur
   doit être activé.
3. **Est-ce un film, un épisode ou une piste ?** Les bandes-annonces, bonus, musiques de thème, la TV en direct et les
   vidéos personnelles ne sont pas enregistrés.
4. **Le plugin est-il « Ne synchronise plus » ?** Le suivi intégré enregistre en attendant : les lectures devraient
   donc tout de même apparaître. Consultez les lignes `[plugin-sync]` du journal.
5. **La lecture a-t-elle duré 30 secondes ?** Une lecture plus courte est enregistrée comme un **clic**, pas comme une
   vue : elle n'apparaît pas avec **Vues seulement** activé, et ne compte pas dans les vues.

### Les chiffres diffèrent de ceux de Playback Reporting

**Cause.** Les définitions diffèrent. Jellystics compte le temps réellement regardé (pauses exclues), sépare les clics
des vues (30 s) et compte la complétion une fois par personne, titre et jour. Voir le [glossaire](/docs/help/glossary).

### Les jours et les heures sont décalés d'une ou deux heures

**Cause.** `TZ` n'est pas défini : Jellystics calcule donc en UTC. Le journal indique `TZ is not set: …`.

**Solution.** Définissez `TZ`, par exemple `TZ: Europe/Paris`, et recréez le conteneur. Tout l'historique s'affiche
immédiatement dans le nouveau fuseau.

### Les bibliothèques sont vides, ou une nouvelle bibliothèque manque

**Cause.** Le catalogue vient de la **Full Jellyfin Sync**, qui tourne à minuit. Seules les bibliothèques de type
films, séries et musique sont synchronisées.

**Solution.** Lancez-la maintenant : **Réglages → Tâches → Full Jellyfin Sync → Exécuter**, ou
<kbd>Ctrl</kbd> <kbd>K</kbd> → **Synchroniser**. La sortie de la tâche indique
*Skipping library … (type "…" not tracked)* pour les autres types.

### La synchronisation nocturne ne tourne jamais

**Cause.** Sur une nouvelle installation, les planifications ne sont actives qu'une fois qu'un réglage de tâche a été
enregistré.

**Solution.** **Réglages → Tâches → Full Jellyfin Sync → Enregistrer**. Le journal indique alors
`[scheduler] scheduled "Full Jellyfin Sync" with expression "0 0 * * *"`.

### Une tâche ne fait rien quand je clique sur Exécuter

**Cause.** Une autre tâche tourne : Jellystics les exécute une à la fois et ignore les autres.

**Solution.** Attendez que le badge **En cours** disparaisse, puis relancez-la.

### Les affiches manquent

**Cause.** Les affiches sont récupérées depuis Jellyfin, via Jellystics, avec la clé d'API du serveur. Une clé
incorrecte ou supprimée, ou un Jellyfin injoignable, laisse des affiches vides.

**Solution.** **Réglages → Configuration → Tester la connexion** avec la clé, puis **Enregistrer**.

### Toutes les lectures apparaissent en local (ou à distance)

**Cause.** L'adresse vient de Jellyfin. Si Jellyfin est derrière un reverse proxy auquel il ne fait pas confiance, il
voit chaque client avec l'adresse du proxy.

**Solution.** Dans Jellyfin, **Tableau de bord → Réseau**, ajoutez le proxy aux proxys connus. Notez que Tailscale et
les autres adresses CGNAT (100.64.0.0/10) comptent comme à distance.

### *Données collectées à partir du…* sur une carte

**Ce n'est pas un bug.** La carte utilise des informations enregistrées uniquement pour les lectures récentes (débit,
réseau, raisons du transcodage). Les lectures antérieures à cette date, et la plupart des imports, ne les ont pas.

### La complétion affiche **—**

**Cause.** La durée du titre est inconnue (pas encore synchronisée), ou la lecture est encore en cours (plugin).

**Solution.** Lancez une **Full Jellyfin Sync** ; attendez la fin de la lecture.

## Plugin et Mes statistiques

### La carte du plugin indique **Non détecté**

**Cause.** Le plugin n'est pas installé, Jellyfin n'a pas été redémarré après l'installation, ou Jellystics ne joint
pas Jellyfin avec sa clé d'API.

**Solution.** Suivez [installer le plugin](/docs/plugin/install), redémarrez Jellyfin, attendez 30 secondes. Le
journal indique `[plugin-sync] Jellystics plugin … detected`.

### La carte du plugin indique **Ne synchronise plus**

**Cause.** Aucune synchronisation réussie depuis plus de 2 minutes. Le suivi enregistre les lectures en attendant.

**Solution.** Lisez les lignes `[plugin-sync]` du journal et la **Dernière erreur** de la carte.
*incompatible plugin schema version* signifie que Jellystics et le plugin sont trop éloignés : mettez les deux à jour.
Voir la [synchronisation](/docs/plugin/sync).

### *Jellystics injoignable depuis Jellyfin* (Mes statistiques)

**Cause.** Le plugin ne joint pas l'adresse que Jellystics lui a transmise (**Adresse transmise au plugin** sur la
carte), généralement une IP d'un réseau Docker détectée automatiquement.

**Solution.** Donnez à `JELLYSTICS_PUBLIC_URL` une adresse que le serveur Jellyfin peut joindre, par exemple
`http://192.168.1.20:3000`, et recréez le conteneur. Voir [Mes statistiques](/docs/plugin/my-statistics).

### Un utilisateur voit *Tes statistiques arrivent*

**Cause.** Jellystics ne connaît pas encore ce compte Jellyfin (un nouvel utilisateur).

**Solution.** Attendez la prochaine **Full Jellyfin Sync**, ou lancez-la maintenant.

## Page En direct

### En direct reste vide ou figée, le reste fonctionne

**Cause.** Le WebSocket (`/socket.io/`) ne passe pas par le reverse proxy.

**Solution.** Transmettez les en-têtes `Upgrade` et `Connection`. Voir [reverse proxy](/docs/administration/reverse-proxy).

## Sauvegardes et imports

### *Échec du téléversement* ou `413 Request Entity Too Large`

**Cause.** Le reverse proxy limite la taille des requêtes (1 Mo par défaut dans nginx).

**Solution.** Augmentez `client_max_body_size`. Voir [reverse proxy](/docs/administration/reverse-proxy).

### Une sauvegarde téléversée n'apparaît pas dans la liste

**Cause.** Dans cette version, **Téléverser une sauvegarde** range le fichier en dehors de la liste.

**Solution.** Copiez-le dans le dossier des sauvegardes : `docker cp "my-backup.json" "jellystics:/app/data/backups/"`,
actualisez, puis **Restaurer**. Voir [sauvegarde et restauration](/docs/administration/backup-restore).

### D'anciennes sauvegardes ont disparu

**Cause.** Seuls les 5 fichiers les plus récents de `/app/data/backups` sont conservés après chaque nouvelle
sauvegarde.

**Solution.** Copiez régulièrement les sauvegardes hors du serveur.

## Prometheus

### `/metrics` répond 401

**Cause.** Pas d'en-tête `Authorization: Bearer <key>`, une clé incorrecte, ou aucune clé d'API créée.

**Solution.** Créez une clé dans **Réglages → Clés API** (ou définissez `METRICS_API_KEY`). Voir
[les clés d'API](/docs/administration/api-keys).

### `/metrics` répond 503

**Cause.** La base est injoignable. **Solution.** Vérifiez le conteneur de la base.

## Toujours bloqué ?

Ouvrez un ticket sur GitHub avec la version, les étapes et les lignes de journal utiles. Voir quoi joindre dans
[les journaux](/docs/administration/logs).
