# Paramètres

Tous les paramètres se trouvent dans le fichier `src/.env`. Pour le créer, copiez `src/.env.example`. Une modification prend effet après `docker compose up --detach` dans le répertoire `src`.

## Serveur

| Paramètre | Défaut | Signification |
| --- | --- | --- |
| `ALTANA_INSTANCE` | `altana` | Nom de l'instance : lettres minuscules, chiffres et tirets. Les conteneurs, réseaux, volumes et routeurs Traefik en tirent leur nom. Pour faire fonctionner deux instances sur un serveur, donnez à chacune son répertoire, son nom et son nom d'hôte. |
| `ALTANA_HOST` | aucun | Nom d'hôte de l'instance. Il doit contenir un point. Ne servez aucune autre application sous l'un de ses sous-domaines : les navigateurs lui enverraient le cookie de connexion d'Altana. |
| `TRAEFIK_NETWORK` | `traefik-public` | Réseau Docker du Traefik existant |
| `TRAEFIK_ENTRYPOINT` | `websecure` | Point d'entrée HTTPS de Traefik |
| `TRAEFIK_CERT_RESOLVER` | `letsencrypt` | Résolveur de certificats de Traefik |
| `TZ` | `Europe/Zurich` | Fuseau horaire |
| `BROWSER_LANGUAGE` | `fr` | Langue du navigateur distant, par exemple `fr`, `en`, `de` ou `it`. Les sites suivent les langues des paramètres de Chromium, qui gardent la valeur du premier démarrage. |

## Connexion

| Paramètre | Défaut | Signification |
| --- | --- | --- |
| `SESSION_EXPIRATION` | `12h` | Durée maximale d'une session |
| `SESSION_INACTIVITY` | `1h` | Une session se termine après cette durée sans utilisation |
| `LOGIN_MAX_RETRIES` | `3` | Nombre d'échecs qui mène à un bannissement |
| `LOGIN_FIND_TIME` | `2m` | Période pendant laquelle les échecs sont comptés. Elle ne peut pas dépasser `LOGIN_BAN_TIME`. |
| `LOGIN_BAN_TIME` | `5m` | Durée d'un bannissement |
| `SMTP_ADDRESS` | aucun | Serveur de messagerie qui envoie les messages du service de connexion, par exemple `submission://mail.example.com:587`. Sans lui, ils sont écrits dans un fichier, que `./altana messages` affiche. |
| `SMTP_USERNAME` | aucun | Nom d'utilisateur sur le serveur de messagerie. Le mot de passe va dans le fichier `secrets/smtp_password`. |
| `SMTP_SENDER` | aucun | Expéditeur, par exemple `Altana <altana@example.com>` |

## Fichiers

Les fichiers ne restent que peu de temps sur le serveur. Les durées sont des nombres de secondes. Les tailles sont des nombres suivis de `m` ou `g`, par exemple `500m` ou `5g`.

| Paramètre | Défaut | Signification |
| --- | --- | --- |
| `DOWNLOAD_RETENTION_SECONDS` | `18000` (5 heures) | Un fichier téléchargé est supprimé après cette durée, comptée depuis la fin de son téléchargement |
| `UPLOAD_RETENTION_SECONDS` | `18000` (5 heures) | Un fichier envoyé au navigateur distant est supprimé après cette durée, comptée depuis son arrivée |
| `DOWNLOAD_INCOMPLETE_RETENTION_SECONDS` | `3600` (1 heure) | Un fichier incomplet est supprimé après cette durée sans activité. Cela comprend les téléchargements en pause, et ceux que Chromium retient jusqu'à votre confirmation. |
| `DOWNLOAD_DELETE_AFTER_TRANSFER` | `true` | Un fichier téléchargé est supprimé peu après que vous l'avez reçu. Avec `false`, il est conservé jusqu'à son échéance. |
| `DOWNLOAD_TRANSFER_GRACE_SECONDS` | `600` (10 minutes) | Temps entre un transfert complet vers votre ordinateur et la suppression. Vous pouvez transférer de nouveau le fichier pendant ce temps, qui recommence alors. |
| `DOWNLOAD_STALL_TIMEOUT_SECONDS` | `60` | Un transfert s'arrête si votre ordinateur n'accepte rien pendant ce temps. Le fichier est conservé, et vous pouvez reprendre. |
| `DOWNLOAD_CLEANUP_INTERVAL_SECONDS` | `60` | Temps entre deux contrôles, 60 au plus |
| `DOWNLOAD_MAX_FILE_SIZE` | `5g` | Taille maximale d'un téléchargement |
| `DOWNLOAD_MAX_TOTAL_SIZE` | `20g` | Taille maximale de tous les téléchargements ensemble |
| `UPLOAD_MAX_FILE_SIZE` | `5g` | Taille maximale d'un fichier envoyé au navigateur distant |
| `UPLOAD_MAX_TOTAL_SIZE` | `10g` | Taille maximale de tous les fichiers envoyés ensemble |
| `STORAGE_MIN_FREE_SPACE` | `5g` | Espace qui doit rester libre sur le disque du serveur |
| `PROFILE_MAX_SIZE` | `5g` | Espace pour les données que les sites conservent dans le navigateur distant, et pour son cache, au moins `500m`. Quand il est plein, Chromium supprime les données des sites que vous n'avez pas utilisés depuis le plus longtemps, ou refuse les nouvelles données. Si le profil devient tout de même plus grand, le navigateur distant redémarre sans les données des sites. Les cookies, les favoris, les mots de passe et l'historique sont conservés. |

Une modification des deux premiers paramètres et des tailles ne s'applique qu'aux fichiers suivants.

Un téléchargement ou un envoi qui atteint une limite est arrêté et supprimé, et la [liste des fichiers](files.md) en donne la raison. Altana contrôle les tailles chaque seconde : un téléchargement rapide peut donc dépasser une limite un instant. Gardez une réserve d'au moins quelques secondes de votre connexion : 1 Go pour une connexion à 1 Gbit/s, par exemple. Si l'espace libre est inférieur à la réserve, quelle qu'en soit la raison, tout nouveau téléchargement est refusé.

Un serveur web ne peut pas savoir si votre navigateur a enregistré un fichier. Il sait seulement qu'il en a envoyé tous les octets. Vérifiez le fichier sur votre ordinateur avant la fin des 10 minutes.

## Sites accessibles

| Paramètre | Défaut | Signification |
| --- | --- | --- |
| `SERVER_ADDRESSES` | aucun | Adresses publiques du serveur, IPv4 et IPv6, séparées par des espaces. Le navigateur distant ne peut pas les atteindre. `ip address` les affiche, sauf derrière un routeur qui traduit les adresses : ajoutez alors l'adresse du routeur. |
| `EGRESS_ALLOWED_PORTS` | `80 443` | Ports que le navigateur distant peut utiliser, séparés par des espaces |
| `EGRESS_ALLOWED_DOMAINS` | aucun | S'il est rempli, seuls ces domaines sont accessibles, séparés par des espaces |
| `EGRESS_IPV6` | `false` | `true` si le serveur dispose d'IPv6 et que le navigateur distant doit l'utiliser |

Les adresses privées et réservées sont toujours refusées, de même que les noms qui y mènent. Un paramètre qui n'est pas compris arrête le proxy de sortie : `docker compose logs egress` en donne la raison.

### N'autoriser que certains sites

Par défaut, tous les sites publics sont accessibles. Pour restreindre le navigateur distant, indiquez des domaines dans `EGRESS_ALLOWED_DOMAINS` :

| Valeur | Autorisé |
| --- | --- |
| `example.com` | `example.com` seulement |
| `.example.com` | `example.com`, `www.example.com`, `a.b.example.com` et tous les autres noms au-dessous |

Par exemple, `EGRESS_ALLOWED_DOMAINS=.wikipedia.org .wikimedia.org www.example.com`. Les autres règles restent valables.

- La plupart des sites chargent des images, des scripts ou des polices depuis d'autres domaines, et s'affichent mal sans eux. Chromium les montre sous **Réseau** dans ses outils de développement (F12).
- Écrivez les noms sans `https://`, port, chemin ni `*`. Un nom accentué demande sa forme technique, par exemple `xn--caf-dma.example`.
- Les adresses numériques sont refusées.
- La liste compare les noms que Chromium demande. Elle ne protège pas contre un site de la liste qui transmettrait des requêtes ailleurs.

## Image et son

| Paramètre | Défaut | Signification |
| --- | --- | --- |
| `STREAM_FRAMERATE` | `60` | Images par seconde, de 8 à 240 |
| `STREAM_BITRATE` | `8000` | Débit de l'image, en kbit/s. Il s'adapte à une connexion plus lente. |
| `STREAM_ENCODER` | `h264enc` | Format vidéo : `h264enc`, `h265enc`, `vp8enc`, `vp9enc`, `av1enc` ou `jpeg`. H.264 demande le moins de travail au serveur et fonctionne dans tous les navigateurs. |
| `STREAM_AUDIO_BITRATE` | `128000` | Débit du son, en bit/s |

Ce sont les valeurs de départ. L'utilisateur peut les changer dans la barre à gauche du navigateur distant, et le navigateur local retient ce choix. Si le serveur est chargé ou la connexion lente, réduisez d'abord le nombre d'images par seconde à 30.

## Limites des conteneurs

| Paramètre | Défaut | Signification |
| --- | --- | --- |
| `CHROMIUM_CPUS` | `2` | Processeurs pour le navigateur. La valeur ne peut pas dépasser le nombre de processeurs du serveur. |
| `CHROMIUM_MEMORY` | `3g` | Mémoire pour le navigateur |
| `CHROMIUM_SHARED_MEMORY` | `1g` | Part de cette mémoire que les processus du navigateur partagent |
| `CHROMIUM_PIDS` | `2048` | Nombre de processus et de fils d'exécution du navigateur |
| `GATEWAY_CPUS`, `EGRESS_CPUS`, `AUTHELIA_CPUS` | `1` | Processeurs pour la passerelle, pour le service de connexion et pour le proxy de sortie |
| `GATEWAY_MEMORY`, `EGRESS_MEMORY` | `256m` | Mémoire pour la passerelle et pour le proxy de sortie |
| `AUTHELIA_MEMORY` | `512m` | Mémoire pour le service de connexion |
