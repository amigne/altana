# Installer et entretenir Altana

Toutes les commandes s'exécutent sur le serveur, dans le répertoire `src` d'Altana. Le script `./altana` ne modifie que ce répertoire et les objets Docker de cette instance. `./altana help` affiche ses commandes.

## Avant l'installation

Il vous faut :

- un serveur avec Debian 13, Git et OpenSSL ;
- Docker 28 ou plus récent avec son module Compose, ce que `docker version` affiche. Les versions plus anciennes ne savent pas isoler un réseau du serveur. Si le paquet de Debian est trop ancien, installez Docker depuis [son propre dépôt](https://docs.docker.com/engine/install/debian/) ;
- 2 processeurs, 4 Go de mémoire et 40 Go d'espace disque libre, ou moins avec des [limites](settings.md) plus basses ;
- un nom d'hôte réservé à Altana, par exemple `browser.example.com`, qui mène au serveur ;
- Traefik 3 sur le même serveur, avec un point d'entrée HTTPS et un résolveur de certificats. Il doit surveiller Docker et partager un réseau Docker avec les applications.

Altana ne publie aucun port. Seul Traefik peut l'atteindre. Si vous ne connaissez pas les noms que Traefik utilise, regardez ses paramètres :

| Ce que Traefik contient | Paramètre d'Altana |
| --- | --- |
| `--entrypoints.websecure.address=:443` | `TRAEFIK_ENTRYPOINT=websecure` |
| `--certificatesresolvers.letsencrypt.…` | `TRAEFIK_CERT_RESOLVER=letsencrypt` |
| le réseau de `docker network ls` que Traefik et les applications partagent | `TRAEFIK_NETWORK=traefik-public` |

Altana ne demande aucun changement dans Traefik. Par défaut, Traefik arrête les requêtes qui mettent plus de 60 secondes à arriver : si l'envoi de gros fichiers échoue sur une connexion lente, augmentez `respondingTimeouts.readTimeout` du point d'entrée.

## Installation

```sh
git clone https://github.com/amigne/altana.git
cd altana/src
cp .env.example .env
```

Modifiez `.env`. Au moins `ALTANA_HOST` et `SERVER_ADDRESSES` sont nécessaires, et les [paramètres](settings.md) expliquent tous les autres. Ensuite :

```sh
./altana install
./altana user alice alice@example.com
```

La première commande vérifie le serveur, crée les secrets, construit les images et démarre le tout. Cela prend quelques minutes. S'il manque quelque chose sur le serveur, elle dit quoi et ne change rien. À la fin, elle vérifie que Chromium démarre. La seconde affiche le mot de passe de l'utilisateur. Continuez avec la [première connexion](login.md#première-connexion).

## Sauvegarde

```sh
./altana backup
```

Cette commande enregistre les paramètres, les secrets, les comptes avec leurs seconds facteurs, et le profil du navigateur distant dans un seul fichier du répertoire `backups`. Pour choisir le fichier, écrivez son nom après la commande. Les fichiers en transit et les caches sont laissés de côté. Le navigateur distant se ferme un instant, puis rouvre ses onglets.

**Une sauvegarde donne accès à tout** : elle contient les secrets d'Altana et les sessions ouvertes des sites. Seul l'administrateur peut lire le fichier. Copiez-le sur une autre machine, chiffré, par exemple avec `gpg --symmetric FICHIER`, et supprimez les anciennes sauvegardes.

## Mise à jour

```sh
git pull
./altana update
```

La mise à jour commence par une sauvegarde. Les sessions se terminent, et les utilisateurs se reconnectent. Comparez `.env.example` avec votre `.env` : un nouveau paramètre absent garde sa valeur par défaut.

Pour revenir à la version précédente, par exemple la 0.0.0, restaurez la sauvegarde que la mise à jour a faite :

```sh
git checkout v0.0.0
./altana restore backups/altana-20270101T120000Z.tar.gz --replace
```

Avant le prochain `git pull`, revenez à la branche des versions publiées avec `git switch master`. Une sauvegarde ne peut pas être restaurée sur une version plus ancienne que la sienne.

## Restauration

Sur le même serveur, ou sur un nouveau après `git clone` :

```sh
./altana restore backups/altana-20270101T120000Z.tar.gz
```

- Si le répertoire n'a pas de `.env`, celui de la sauvegarde est utilisé. Sur un autre serveur, copiez `.env.example` vers `.env` et adaptez-le avant la restauration : les adresses du serveur sont différentes.
- Si le répertoire contient déjà une instance, la commande refuse. Avec `--replace` à la fin, elle supprime les comptes et le profil actuels, puis restaure la sauvegarde.
- Gardez le même nom d'hôte. Les clés de sécurité et les clés d'accès ne fonctionnent qu'avec celui pour lequel elles ont été créées.

## Désinstallation

```sh
./altana remove
```

Cette commande retire les conteneurs, les réseaux et les images. Les données restent, et `./altana install` redémarre Altana. Pour supprimer aussi les comptes, le profil, les fichiers et les secrets :

```sh
./altana remove --delete-data
```

Cette commande demande le nom de l'instance, et ne peut pas être annulée. Le fichier `.env` et les sauvegardes restent : supprimez vous-même le répertoire si vous n'en avez plus besoin.

## Plusieurs instances

Clonez Altana une fois par instance, dans des répertoires différents, chacune avec ses propres `ALTANA_INSTANCE` et `ALTANA_HOST`. Elles ne partagent rien. Chacune utilise quatre réseaux Docker, et Docker en a environ 30 par défaut : au-delà d'environ sept instances, étendez `default-address-pools` dans les paramètres de Docker.

## Problèmes

| Problème | Que faire |
| --- | --- |
| Un conteneur ne démarre pas | `docker compose logs` en donne la raison, souvent un paramètre non valable |
| L'adresse répond « 404 page not found » | Traefik ne voit pas Altana : vérifiez `TRAEFIK_NETWORK` et `TRAEFIK_ENTRYPOINT`. Après un démarrage, attendez quelques secondes. |
| Le navigateur signale un problème de certificat | Vérifiez `TRAEFIK_CERT_RESOLVER`, et que le nom d'hôte mène au serveur |
| « Chromium does not start » | Le serveur interdit les espaces de noms utilisateur non privilégiés, qui protègent les sites les uns des autres. Debian 13 les autorise par défaut : vérifiez `sysctl user.max_user_namespaces`. |
| Aucun site ne s'ouvre | `docker compose logs egress` |
