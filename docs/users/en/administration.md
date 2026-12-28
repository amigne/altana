# Install and maintain Altana

All commands run on the server, in the directory `src` of Altana. The script `./altana` only changes this directory and the Docker objects of this instance. `./altana help` lists its commands.

## Before the installation

You need:

- a server with Debian 13, Git and OpenSSL;
- Docker 28 or later with its Compose plugin, which `docker version` shows. Older versions cannot isolate a network from the server. If the package of Debian is too old, install Docker from [its own repository](https://docs.docker.com/engine/install/debian/);
- 2 processors, 4 GB of memory and 40 GB of free disk space, or less with lower [limits](settings.md);
- a host name for Altana alone, for example `browser.example.com`, which leads to the server;
- Traefik 3 on the same server, with an HTTPS entry point and a certificate resolver. It must watch Docker and share a Docker network with the applications.

Altana publishes no port. Only Traefik can reach it. If you do not know the names that Traefik uses, look at its settings:

| What Traefik has | Setting of Altana |
| --- | --- |
| `--entrypoints.websecure.address=:443` | `TRAEFIK_ENTRYPOINT=websecure` |
| `--certificatesresolvers.letsencrypt.…` | `TRAEFIK_CERT_RESOLVER=letsencrypt` |
| the network in `docker network ls` that Traefik and the applications share | `TRAEFIK_NETWORK=traefik-public` |

Altana needs no change in Traefik. Traefik stops requests that take longer than 60 seconds to arrive by default: if large files fail to upload on a slow connection, increase `respondingTimeouts.readTimeout` of the entry point.

## Installation

```sh
git clone https://github.com/amigne/altana.git
cd altana/src
cp .env.example .env
```

Edit `.env`. At least `ALTANA_HOST` and `SERVER_ADDRESSES` are necessary, and the [settings](settings.md) explain all the others. Then:

```sh
./altana install
./altana user alice alice@example.com
```

The first command checks the server, creates the secrets, builds the images and starts everything. This takes a few minutes. If something is missing on the server, it says what, and changes nothing. At the end, it checks that Chromium starts. The second one shows the password of the user. Continue with the [first login](login.md#first-login).

## Backup

```sh
./altana backup
```

This saves the settings, the secrets, the accounts with their second factors, and the profile of the remote browser in one file in the directory `backups`. To choose the file, write its name after the command. Files in transit and caches are left out. The remote browser closes for a moment, and opens its tabs again afterwards.

**A backup gives access to everything**: it contains the secrets of Altana and the open sessions of websites. Only the administrator can read the file. Copy it to another machine, encrypted, for example with `gpg --symmetric FILE`, and delete old backups.

## Update

```sh
git pull
./altana update
```

The update makes a backup first. Sessions end, and users log in again. Compare `.env.example` with your `.env`: a new setting that is absent keeps its default value.

To return to the previous version, for example 0.0.0, restore the backup that the update made:

```sh
git checkout v0.0.0
./altana restore backups/altana-20270101T120000Z.tar.gz --replace
```

Before the next `git pull`, go back to the branch of the releases with `git switch master`. A backup cannot be restored on a version that is older than its own.

## Restore

On the same server, or on a new one after `git clone`:

```sh
./altana restore backups/altana-20270101T120000Z.tar.gz
```

- If the directory has no `.env`, the one of the backup is used. On another server, copy `.env.example` to `.env` and adapt it before the restoration: the addresses of the server are different.
- If the directory already has an instance, the command refuses. With `--replace` at the end, it deletes the present accounts and profile, then restores the backup.
- Keep the same host name. Security keys and passkeys only work with the one for which they were created.

## Removal

```sh
./altana remove
```

This removes the containers, the networks and the images. The data stays, and `./altana install` starts Altana again. To delete the accounts, the profile, the files and the secrets as well:

```sh
./altana remove --delete-data
```

This asks for the name of the instance, and cannot be undone. The file `.env` and the backups remain: delete the directory yourself if you no longer need them.

## Several instances

Clone Altana once for each instance, in different directories, each with its own `ALTANA_INSTANCE` and `ALTANA_HOST`. They share nothing. Each one uses four Docker networks, and Docker has about 30 by default: for more than about seven instances, extend `default-address-pools` in the settings of Docker.

## Problems

| Problem | What to do |
| --- | --- |
| A container does not start | `docker compose logs` gives the reason, often a setting that is not valid |
| The address answers "404 page not found" | Traefik does not see Altana: check `TRAEFIK_NETWORK` and `TRAEFIK_ENTRYPOINT`. After a start, wait a few seconds. |
| The browser warns about the certificate | Check `TRAEFIK_CERT_RESOLVER`, and that the host name leads to the server |
| "Chromium does not start" | The server forbids unprivileged user namespaces, which protect websites from each other. Debian 13 allows them by default: check `sysctl user.max_user_namespaces`. |
| No website opens | `docker compose logs egress` |
