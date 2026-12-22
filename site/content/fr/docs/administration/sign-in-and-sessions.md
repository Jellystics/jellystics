---
title: Connexion et sessions
description: Qui peut se connecter au tableau de bord, combien de temps dure une session, quand elle prend fin, et comment Jellystics la protège.
---

Jellystics n'a pas de comptes à lui. Vous vous connectez avec votre nom d'utilisateur et votre mot de passe
**Jellyfin**, et Jellystics garde une session liée à un jeton Jellyfin, comme le fait l'application web de Jellyfin.

![Page de connexion](shot:login "La page de connexion, reliée à un serveur Jellyfin.")

## Qui peut se connecter

Seuls les **administrateurs Jellyfin**. Tout autre compte reçoit *Accès administrateur requis*, et Jellystics révoque le
jeton Jellyfin qu'il vient de recevoir.

Vos autres utilisateurs ne sont pas oubliés : avec le plugin, chaque utilisateur Jellyfin dispose de sa propre page
[Mes statistiques](/docs/plugin/my-statistics) dans Jellyfin, sans se connecter à Jellystics.

## Se connecter

::: steps
### Ouvrir Jellystics
Ouvrez son adresse, par exemple `http://192.168.1.20:3000` ou `https://stats.example.com`. La page indique
*Connecté à <votre serveur>*.

### Saisir vos identifiants Jellyfin
**Nom d'utilisateur** et **Mot de passe** d'un administrateur Jellyfin, puis **Se connecter**.

### Vous y êtes
La vue d'ensemble s'ouvre. Dans Jellyfin, **Tableau de bord → Appareils** liste désormais un appareil portant le nom de
votre navigateur, par exemple *Jellystics (Firefox)* : c'est votre session Jellystics.
:::

La première fois, avant qu'un serveur soit configuré, la page demande d'abord l'URL de Jellyfin et une clé d'API. Voir
la [première connexion](/docs/getting-started/first-login).

### Erreurs de connexion

| Message | Cause | Solution |
|---|---|---|
| **Nom d'utilisateur ou mot de passe invalide** | Jellyfin a refusé les identifiants. | Vérifiez-les dans l'application web de Jellyfin. |
| **Trop de tentatives échouées** | Trop de mauvais mots de passe en 5 minutes ; le mot de passe n'est même pas vérifié. | Attendez 5 minutes. Derrière un reverse proxy, [déclarez-le](/docs/administration/reverse-proxy#declarer-votre-proxy-a-jellystics). |
| **Accès administrateur requis** | Le compte n'est pas administrateur Jellyfin. | Utilisez un compte administrateur, ou faites de celui-ci un administrateur dans **Jellyfin → Tableau de bord → Utilisateurs**. |
| **Serveur Jellyfin injoignable** | Jellystics ne joint pas l'URL de Jellyfin qu'il connaît. | Vérifiez **Réglages → Configuration**, le réseau Docker, ou Jellyfin lui-même. Voir le [dépannage](/docs/help/troubleshooting). |

## Durée d'une session

**Jusqu'à ce que vous vous déconnectiez**, comme dans Jellyfin. Il n'y a pas de date d'expiration.

- Le jeton de session est gardé dans le navigateur. Une copie est conservée dans un **cookie HttpOnly** : un
  navigateur qui vide son stockage (Safari le fait après 7 jours sans visite) récupère la session à la visite suivante.
- Le cookie ne fonctionne que sur les points d'accès de connexion de Jellystics ; toute autre requête exige le jeton
  dans son en-tête `Authorization`. Le cookie ne peut donc pas être détourné par un autre site.
- Le cookie est marqué `Secure` quand Jellystics est joint en HTTPS (directement, ou via un proxy qui envoie
  `X-Forwarded-Proto: https`).

## Quand une session prend fin

| Événement | Ce qui se passe |
|---|---|
| Vous cliquez sur **Se déconnecter** | La session est supprimée et son jeton Jellyfin révoqué. |
| Le jeton Jellyfin est révoqué (vous supprimez l'appareil *Jellystics (…)* dans **Jellyfin → Tableau de bord → Appareils**, ou l'utilisateur est supprimé) | La session prend fin dans les 5 minutes. |
| L'utilisateur n'est plus administrateur, ou il est désactivé | La session prend fin dans les 5 minutes. |
| La session n'est pas utilisée pendant **400 jours** | Elle est supprimée et son jeton révoqué (nettoyage quotidien). |

Jellystics vérifie chaque session auprès de Jellyfin **toutes les 5 minutes**. Entre deux vérifications, les requêtes
sont servies immédiatement.

## Ce qui ne vous déconnecte *pas*

Jellystics prend soin de ne pas déconnecter tout le monde à cause d'une panne :

- **Jellyfin est arrêté ou redémarre** : la session est conservée, et revérifiée à la requête suivante.
- **Jellyfin répond 403** (un reverse proxy ou un pare-feu devant Jellyfin peut le faire) : Jellystics redemande à
  Jellyfin, avec la clé d'API du serveur, si l'utilisateur est toujours un administrateur actif, et garde la session si
  c'est le cas.
- **La base de données est indisponible** : les requêtes échouent avec `503` (*session check unavailable, retry
  later*) mais la session est conservée. Le tableau de bord affiche des erreurs avec un bouton **Réessayer**, pas la
  page de connexion.
- **Un reverse proxy ou un portail SSO répond 401** : le tableau de bord ne vous déconnecte que sur un 401 venant de
  Jellystics lui-même (il porte un en-tête `X-Jellystics-Auth`).

## Une session par navigateur

Chaque navigateur reçoit son propre identifiant d'appareil, et donc son propre jeton Jellyfin. Vous connecter sur votre
ordinateur portable ne déconnecte pas votre téléphone. Vous reconnecter depuis le même navigateur lui donne un nouveau
jeton Jellyfin ; Jellyfin révoque le précédent.

## Le secret JWT

Le jeton de session est signé avec `JWT_SECRET`. Gardez-le stable :

- le changer déconnecte tout le monde (les anciens jetons ne sont plus vérifiables) ;
- il doit être long et aléatoire : `openssl rand -hex 32` ;
- il peut venir d'un secret Docker avec `FILE__JWT_SECRET`. Voir les
  [variables d'environnement](/docs/administration/environment-variables).

::: danger Protégez la configuration initiale
Tant qu'aucun serveur Jellyfin n'est configuré, le formulaire de configuration est ouvert à quiconque joint Jellystics.
Configurez-le juste après le premier démarrage, ou préremplissez `JF_HOST` et `JF_API_KEY` dans l'environnement. Une
fois un serveur configuré, seul un administrateur connecté peut le changer.
:::

## Et ensuite

::: cards
- [Reverse proxy](/docs/administration/reverse-proxy) Placez Jellystics derrière HTTPS.
- [Dépannage](/docs/help/troubleshooting) Les problèmes de connexion et leurs solutions.
:::
