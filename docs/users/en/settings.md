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

Files stay on the server for a short time only. Times are numbers of seconds. Sizes are numbers followed by `m` or `g`, for example `500m` or `5g`.

| Setting | Default | Meaning |
| --- | --- | --- |
| `DOWNLOAD_RETENTION_SECONDS` | `18000` (5 hours) | A downloaded file is deleted this long after the end of its download |
| `UPLOAD_RETENTION_SECONDS` | `18000` (5 hours) | A file sent to the remote browser is deleted this long after it arrived |
| `DOWNLOAD_INCOMPLETE_RETENTION_SECONDS` | `3600` (1 hour) | An incomplete file is deleted after this time without activity. This includes paused downloads, and downloads that Chromium keeps until you confirm them. |
| `DOWNLOAD_DELETE_AFTER_TRANSFER` | `true` | A downloaded file is deleted soon after you received it. With `false`, it is kept until its expiry. |
| `DOWNLOAD_TRANSFER_GRACE_SECONDS` | `600` (10 minutes) | Time between a complete transfer to your computer and the deletion. You can transfer the file again during this time, which then starts again. |
| `DOWNLOAD_STALL_TIMEOUT_SECONDS` | `60` | A transfer stops if your computer accepts nothing for this time. The file is kept, and you can resume. |
| `DOWNLOAD_CLEANUP_INTERVAL_SECONDS` | `60` | Time between two checks, 60 at most |
| `DOWNLOAD_MAX_FILE_SIZE` | `5g` | Largest size of a download |
| `DOWNLOAD_MAX_TOTAL_SIZE` | `20g` | Largest size of all downloads together |
| `UPLOAD_MAX_FILE_SIZE` | `5g` | Largest size of a file sent to the remote browser |
| `UPLOAD_MAX_TOTAL_SIZE` | `10g` | Largest size of all sent files together |
| `STORAGE_MIN_FREE_SPACE` | `5g` | Space that must remain free on the disk of the server |
| `PROFILE_MAX_SIZE` | `5g` | Space for the data that websites keep in the remote browser, and for its cache, `500m` at least. When it is full, Chromium deletes the data of the websites that you have not used for the longest time, or refuses new data. If the profile becomes larger all the same, the remote browser starts again without the data of websites. Cookies, bookmarks, passwords and the history are kept. |

A change of the first two settings and of the sizes applies to the next files only.

A download or an upload that reaches a limit is stopped and removed, and the [list of files](files.md) says why. Altana looks at the sizes every second, so a fast download can exceed a limit for a moment. Keep a reserve of at least a few seconds of your connection: 1 GB for a connection of 1 Gbit/s, for example. If less than the reserve is free, for any reason, every new download is refused.

A web server cannot know whether your browser saved a file. It only knows that it sent every byte. Check the file on your computer before the end of the 10 minutes.

## Websites that can be reached

| Setting | Default | Meaning |
| --- | --- | --- |
| `SERVER_ADDRESSES` | none | Public addresses of the server, IPv4 and IPv6, separated by spaces. The remote browser cannot reach them. `ip address` lists them, except behind a router that translates addresses: then add the address of the router. |
| `EGRESS_ALLOWED_PORTS` | `80 443` | Ports that the remote browser may use, separated by spaces |
| `EGRESS_ALLOWED_DOMAINS` | none | If set, only these domains can be visited, separated by spaces |
| `EGRESS_IPV6` | `false` | `true` if the server has IPv6 and the remote browser should use it |

Private and reserved addresses are always refused, and so are names that lead to them. A setting that is not understood stops the outbound proxy: `docker compose logs egress` gives the reason.

### Allow some websites only

By default, every public website can be visited. To restrict the remote browser, list domains in `EGRESS_ALLOWED_DOMAINS`:

| Value | Allowed |
| --- | --- |
| `example.com` | `example.com` only |
| `.example.com` | `example.com`, `www.example.com`, `a.b.example.com` and all other names below it |

For example, `EGRESS_ALLOWED_DOMAINS=.wikipedia.org .wikimedia.org www.example.com`. The other rules still apply.

- Most websites load pictures, scripts or fonts from other domains, and look broken if these are missing. Chromium shows them under **Network** in its developer tools (F12).
- Write the names without `https://`, port, path or `*`. A name with accents needs its technical form, for example `xn--caf-dma.example`.
- Numeric addresses are refused.
- The list compares the names that Chromium asks for. It is not a protection against a website that is in the list and forwards requests elsewhere.

## Picture and sound

| Setting | Default | Meaning |
| --- | --- | --- |
| `STREAM_FRAMERATE` | `60` | Pictures per second, from 8 to 240 |
| `STREAM_BITRATE` | `8000` | Bandwidth of the picture, in kbit/s. It adapts to a slower connection. |
| `STREAM_ENCODER` | `h264enc` | Video format: `h264enc`, `h265enc`, `vp8enc`, `vp9enc`, `av1enc` or `jpeg`. H.264 needs the least work from the server and is supported by all browsers. |
| `STREAM_AUDIO_BITRATE` | `128000` | Bandwidth of the sound, in bit/s |

These are the values at the beginning. The user can change them in the bar on the left of the remote browser, and the local browser remembers the choice. If the server is busy or the connection slow, first reduce the number of pictures per second to 30.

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
