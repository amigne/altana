# Settings

All settings are in the file `src/.env`. Copy `src/.env.example` to create it. A change takes effect after `docker compose up --detach` in the directory `src`.

## Server

| Setting | Default | Meaning |
| --- | --- | --- |
| `ALTANA_INSTANCE` | `altana` | Name of the instance: lowercase letters, digits and hyphens. The containers, networks, volumes and Traefik routers are named after it. To run two instances on one server, give each its own directory, name and host name. |
| `ALTANA_HOST` | none | Host name of the instance. It must contain a dot. Do not serve another application under one of its subdomains: browsers would send it Altana's login cookie. |
| `TRAEFIK_NETWORK` | `traefik-public` | Docker network of the existing Traefik |
| `TRAEFIK_ENTRYPOINT` | `websecure` | HTTPS entry point of Traefik |
| `TRAEFIK_CERT_RESOLVER` | `letsencrypt` | Certificate resolver of Traefik |
| `TZ` | `Europe/Zurich` | Time zone |
| `BROWSER_LANGUAGE` | `fr` | Language of the remote browser, for example `fr`, `en`, `de` or `it`. Websites follow the languages in Chromium's own settings, which keep the value of the first start. |

## Login

| Setting | Default | Meaning |
| --- | --- | --- |
| `SESSION_EXPIRATION` | `12h` | Longest duration of a session |
| `SESSION_INACTIVITY` | `1h` | A session ends after this time without use |
| `LOGIN_MAX_RETRIES` | `3` | Failures that lead to a ban |
| `LOGIN_FIND_TIME` | `2m` | Period in which failures are counted. It cannot exceed `LOGIN_BAN_TIME`. |
| `LOGIN_BAN_TIME` | `5m` | Duration of a ban |
| `SMTP_ADDRESS` | none | Mail server that sends the messages of the login service, for example `submission://mail.example.com:587`. Without it, they are written to a file, which `./altana messages` shows. |
| `SMTP_USERNAME` | none | User name on the mail server. The password goes to the file `secrets/smtp_password`. |
| `SMTP_SENDER` | none | Sender, for example `Altana <altana@example.com>` |

## Files

Files stay on the server for a short time only. All these settings are numbers of seconds.

| Setting | Default | Meaning |
| --- | --- | --- |
| `DOWNLOAD_RETENTION_SECONDS` | `18000` (5 hours) | A downloaded file is deleted this long after the end of its download |
| `UPLOAD_RETENTION_SECONDS` | `18000` (5 hours) | A file sent to the remote browser is deleted this long after it arrived |
| `DOWNLOAD_INCOMPLETE_RETENTION_SECONDS` | `3600` (1 hour) | An incomplete file is deleted after this time without activity. This includes paused downloads, and downloads that Chromium keeps until you confirm them. |
| `DOWNLOAD_DELETE_AFTER_TRANSFER` | `true` | A downloaded file is deleted soon after you received it. With `false`, it is kept until its expiry. |
| `DOWNLOAD_TRANSFER_GRACE_SECONDS` | `600` (10 minutes) | Time between a complete transfer to your computer and the deletion. You can transfer the file again during this time, which then starts again. |
| `DOWNLOAD_STALL_TIMEOUT_SECONDS` | `60` | A transfer stops if your computer accepts nothing for this time. The file is kept, and you can resume. |
| `DOWNLOAD_CLEANUP_INTERVAL_SECONDS` | `60` | Time between two checks, 60 at most |

A change of the first two settings applies to the next files only.

A web server cannot know whether your browser saved a file. It only knows that it sent every byte. Check the file on your computer before the end of the 10 minutes.

## Websites that can be reached

| Setting | Default | Meaning |
| --- | --- | --- |
| `SERVER_ADDRESSES` | none | Public addresses of the server, IPv4 and IPv6, separated by spaces. The remote browser cannot reach them. `ip address` lists them, except behind a router that translates addresses: then add the address of the router. |
| `EGRESS_ALLOWED_PORTS` | `80 443` | Ports that the remote browser may use, separated by spaces |
| `EGRESS_IPV6` | `false` | `true` if the server has IPv6 and the remote browser should use it |

Private and reserved addresses are always refused, and so are names that lead to them. A setting that is not understood stops the outbound proxy: `docker compose logs egress` gives the reason.

## Limits of the containers

| Setting | Default | Meaning |
| --- | --- | --- |
| `CHROMIUM_CPUS` | `2` | Processors for the browser. It cannot exceed the number of processors of the server. |
| `CHROMIUM_MEMORY` | `3g` | Memory for the browser |
| `CHROMIUM_SHARED_MEMORY` | `1g` | Part of this memory that the browser's processes share |
| `CHROMIUM_PIDS` | `2048` | Number of processes and threads of the browser |
| `GATEWAY_CPUS`, `EGRESS_CPUS`, `AUTHELIA_CPUS` | `1` | Processors for the gateway, for the login service and for the outbound proxy |
| `GATEWAY_MEMORY`, `EGRESS_MEMORY` | `256m` | Memory for the gateway and for the outbound proxy |
| `AUTHELIA_MEMORY` | `512m` | Memory for the login service |
