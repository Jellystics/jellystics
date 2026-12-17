---
title: Mes statistiques
description: La page de statistiques personnelles que chaque utilisateur Jellyfin trouve dans le menu de Jellyfin, comment elle est relayée en toute sécurité, et que faire quand elle ne se charge pas.
---

Avec le plugin, chaque utilisateur Jellyfin dispose d'une entrée **Mes statistiques** dans le menu de son avatar, en
deuxième position après **Profil**. Elle ouvre une page sur le serveur Jellyfin qui n'affiche que ses propres chiffres.
Les utilisateurs n'ont pas besoin de compte Jellystics, et Jellystics n'a pas besoin d'être exposé sur Internet.

![Mes statistiques](shot:me "Mes statistiques, ouverte depuis le menu de l'avatar dans Jellyfin : les chiffres clés, graphiques et historique de l'utilisateur.")

## Ce que voient les utilisateurs

| Section | Contenu |
|---|---|
| En-tête | *Spectateur depuis* la première lecture enregistrée, un sélecteur de période et **Retour à Jellyfin**. |
| **Chiffres clés** | Temps de visionnage, vues, clics, vues terminées, complétion moyenne et série de jours en cours (avec le record), comparés à la période précédente. |
| Par jour | Temps de visionnage, vues ou clics par jour (par semaine sur les longues périodes). |
| **Contenus préférés** | Les titres les plus vus, filtrés par films, séries ou musique. |
| **Par type de média** | Temps de visionnage, vues et vues terminées par type, et le mode de lecture. |
| **Quand tu regardes** | Les vues par jour de la semaine et par heure, avec le créneau le plus chargé. |
| **Toutes tes lectures** | Un point par lecture : son début et la durée regardée. |
| **Appareils** et **Applications** | Où l'on regarde ; clics, vues, transcodage et faux départs par application. |
| **Historique** | Toutes les lectures de la période. |

Périodes : **7 jours**, **30 jours**, **90 jours**, **1 an**, **Depuis le début**. La page suit la langue de Jellyfin de
l'utilisateur (anglais, français ou espagnol) et son thème, et fonctionne sur téléphone. Elle tutoie l'utilisateur.

![Mes statistiques sur un téléphone](shot:me-mobile "La même page sur un téléphone.")

## L'activer

Il n'y a rien à activer : elle fonctionne dès que ces trois conditions sont réunies.

::: steps
### Le plugin est installé et actif

**Réglages → Configuration → Plugin Jellystics** dans Jellystics indique **Actif**. Voir
[installer le plugin](/docs/plugin/install).

### Jellyfin joint Jellystics

La ligne **Page « Mes statistiques »** de la même carte indique **Active**, et la page du plugin dans Jellyfin indique
*Linked to … · reachable*. Sinon, réglez [l'adresse de Jellystics](/docs/plugin/configuration#ladresse-de-jellystics).

### Jellystics connaît l'utilisateur

Les utilisateurs sont copiés par la **Full Jellyfin Sync**. Un nouvel utilisateur Jellyfin voit
*Tes statistiques arrivent* jusqu'à la prochaine synchronisation complète. Lancez-la à la main dans
**Réglages → Tâches** si vous ne voulez pas attendre la nuit.
:::

Le tableau de bord doit aussi être activé : avec `DISABLE_DASHBOARD=true`, Jellystics ne sert pas la page.

## Fonctionnement

```txt title="Le relais"
Navigateur ──► Jellyfin /Jellystics/Me/…      ──► Jellystics /me/…        page et ressources
Navigateur ──► Jellyfin /Jellystics/Me/api/…  ──► Jellystics /api/me/…    statistiques, avec le secret
```

1. Le plugin ajoute un petit script (`/Jellystics/Me/client.js`) à l'interface web de Jellyfin. Celui-ci ajoute
   l'entrée de menu, libellée dans la langue de la page.
2. Le navigateur **ne parle qu'à Jellyfin**. Les requêtes de statistiques exigent que l'utilisateur soit connecté à
   Jellyfin.
3. Le plugin les transmet à Jellystics avec deux en-têtes : `X-Jellystics-Secret`, le
   [secret partagé](/docs/plugin/configuration#le-secret-partage), et `X-Jellystics-User`, l'identifiant de
   l'utilisateur tiré de la connexion Jellyfin, jamais du navigateur.
4. Jellystics ne répond qu'avec le bon secret et pour un utilisateur qu'il connaît. Un utilisateur ne peut donc lire
   que ses propres données.

C'est pourquoi seul Jellyfin doit joindre Jellystics : les navigateurs de vos utilisateurs, jamais.

## Dépannage

| La page indique | Cause | Solution |
|---|---|---|
| Statistiques indisponibles : *pas encore relié à ce serveur Jellyfin* | Jellystics ne s'est pas encore relié. | Vérifiez que la carte du plugin dans Jellystics est **Actif** ; attendez 30 secondes. |
| Statistiques indisponibles : *Jellyfin n'arrive pas à joindre Jellystics* | L'adresse transmise au plugin n'est pas joignable depuis Jellyfin. | Définissez `JELLYSTICS_PUBLIC_URL` ou la surcharge d'URL : [l'adresse de Jellystics](/docs/plugin/configuration#ladresse-de-jellystics). |
| Statistiques indisponibles : *Jellystics se reconnecte* | Le secret a été refusé ; Jellystics se relie de nouveau. | Attendez une minute. Si cela se répète, vérifiez qu'une seule instance de Jellystics cible ce Jellyfin. |
| Tes statistiques arrivent | Jellystics ne connaît pas encore cet utilisateur. | Lancez **Full Jellyfin Sync** dans **Réglages → Tâches**. |
| Connecte-toi à Jellyfin | Pas de session Jellyfin dans ce navigateur, ou elle a expiré. | Connectez-vous à Jellyfin, puis rouvrez la page. |
| L'entrée de menu manque | Le navigateur a gardé en cache la page de Jellyfin d'avant le plugin. | Rechargez sans cache (<kbd>Ctrl</kbd> <kbd>Maj</kbd> <kbd>R</kbd>) ; vérifiez que le plugin est activé. |
| Rien regardé sur cette période | L'utilisateur n'a aucune lecture sur la période. | Choisissez **Depuis le début**. |

::: note Applications Jellyfin
L'entrée est ajoutée à l'interface web de Jellyfin. Les applications qui l'utilisent (dans un navigateur, ou les
applications construites sur l'interface web) l'affichent ; les applications natives avec leur propre interface
peuvent ne pas l'afficher.
:::

## Sécurité

La page et ses scripts viennent de Jellystics mais s'exécutent sur l'origine de Jellyfin, où ils pourraient utiliser la
session Jellyfin de l'utilisateur connecté. Jellyfin fait donc autant confiance à l'instance Jellystics à laquelle il
est relié qu'à son propre client web. Faites tourner Jellystics sur un réseau de confiance (réseau local ou réseau
Docker), ou donnez-lui une adresse `https://`.

Ce que fait le plugin pour limiter le risque :

- il ne relaie que la page, ses ressources, ses fichiers de traduction et les images à la racine, chacun avec un type de
  contenu autorisé ;
- il applique une Content-Security-Policy stricte à la page (`script-src 'self'`, `connect-src 'self'`,
  `frame-ancestors 'self'`), ainsi que `X-Content-Type-Options: nosniff` et `Referrer-Policy: same-origin` ;
- il ne suit aucune redirection, et applique un délai maximal de 15 secondes et une limite de taille de 10 Mo ;
- les statistiques ne sont jamais mises en cache (`Cache-Control: private, no-store`) ;
- les paramètres de requête comme `userId` ou `api_key` sont retirés avant la transmission ;
- le secret ne vit que dans la configuration du plugin et n'est jamais renvoyé par son API.

## Et ensuite

::: cards
- [Configurer le plugin](/docs/plugin/configuration) Adresse, secret, surcharge d'URL.
- [API du plugin](/docs/plugin/api) Les routes du relais et leurs erreurs.
:::
