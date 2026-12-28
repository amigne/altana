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

## Limites des conteneurs

| Paramètre | Défaut | Signification |
| --- | --- | --- |
| `CHROMIUM_CPUS` | `2` | Processeurs pour le navigateur. La valeur ne peut pas dépasser le nombre de processeurs du serveur. |
| `CHROMIUM_MEMORY` | `3g` | Mémoire pour le navigateur |
| `CHROMIUM_SHARED_MEMORY` | `1g` | Part de cette mémoire que les processus du navigateur partagent |
| `CHROMIUM_PIDS` | `2048` | Nombre de processus et de fils d'exécution du navigateur |
| `GATEWAY_CPUS`, `EGRESS_CPUS` | `1` | Processeurs pour la passerelle et pour le proxy de sortie |
| `GATEWAY_MEMORY`, `EGRESS_MEMORY` | `256m` | Mémoire pour la passerelle et pour le proxy de sortie |
