# Altana: requirements specification

Status: approved by the owner on 2026-12-28. Applies to release 0.0.0.

"Must" marks a requirement. "Should" marks a preference that may be dropped with a documented reason. Items that depended on third-party behaviour were confirmed by a test, and link to their decision record.

## 1. Purpose

Altana is a self-hosted web application that gives its user a Chromium browser running in a container on a remote server. The user reaches it over HTTPS from any standard web browser, with nothing to install.

It lets the user visit websites without exposing their own computer: pages, scripts and downloads are handled on the server, and only the picture, the sound, the clipboard and the files the user chooses to transfer reach the computer.

## 2. Users

- Release 0.0.0 serves one user, who also administers the server.
- Later releases may serve family and friends. Release 0.0.0 does not implement this, but must not make it needlessly hard: accounts are kept in the authentication service, and stored file records carry an owner.

## 3. Scope of release 0.0.0

In scope:

- mandatory authentication with multi-factor authentication (MFA);
- web browsing in the remote Chromium;
- file transfer in both directions, with automatic deletion;
- clipboard copy and paste in both directions;
- network isolation and outbound filtering, with an optional destination allowlist that is off by default;
- installation, update, backup, restore and uninstallation procedures;
- user documentation in French and English.

Out of scope:

- several users, or one Chromium profile per user;
- audio and video calls (WebRTC) inside the remote browser, see section 8;
- GPU acceleration;
- deploying or modifying Traefik.

## 4. Target environment

| Item | Value |
| --- | --- |
| Server | VPS running Debian 13 |
| Runtime | Docker Engine and Docker Compose |
| Reverse proxy | Existing Traefik, which also manages Let's Encrypt certificates |
| Shared network | Existing external Docker network `traefik-public` |
| Default installation directory | `/home/prod/chromium` |
| Time zone | `Europe/Zurich` |

Other applications run in production on the same server. Altana must therefore:

- publish no port on the host;
- reuse the existing Traefik and never start a second one;
- leave existing services and the host firewall unchanged;
- read every environment-specific value from `.env`, including the host name, the Traefik entry point, the certificate resolver and the network name;
- derive container, network, volume and Traefik router names from a configurable instance name, so that two instances can run on one server.

### Test instances

One test instance is planned. It runs on the same VPS as production, with its own directory, subdomain, instance name, volumes and secrets. Its address and secrets are not recorded in this repository.

Deploying to the server, for test or production, requires the owner's explicit approval.

## 5. Architecture

```text
Internet -- HTTPS --> Traefik --(traefik-public)--> gateway --(internal)--> chromium
                         |                                                     |
                         +--(traefik-public)--> authelia                (internal)
                                                                              |
                                                       Internet <-- egress proxy
```

| Component | Role | Basis |
| --- | --- | --- |
| `chromium` | Browser and remote display | `linuxserver/chromium` (Selkies), with a thin derived image if needed |
| `gateway` | Only way in to `chromium`; file interface and file lifecycle | Developed in Go, with SQLite |
| `authelia` | Login, MFA, sessions, brute-force protection | Official Authelia image |
| `egress` | Only way out for `chromium`; destination filtering | Squid, official Ubuntu image. See [ADR 0005](adr/0005-egress-proxy.md) |

Design decisions:

- **`chromium` is never attached to `traefik-public`.** It is attached only to internal networks, shared with `gateway` and `egress`.
- **A single host name.** Selkies, the file interface and Authelia are served under different paths of one host name. The session cookie is then limited to that host and is not sent to other applications on the same domain. See [ADR 0001](adr/0001-authelia-path.md).
- **A companion file service is needed.** Selkies lists and transfers files, but no expiry or deletion after transfer was found in its documentation or settings.
- **Authelia runs without extra services**: a user file, SQLite storage, no Redis and no LDAP.

Significant technical choices are recorded as architecture decision records (ADRs) in `specs/`.

## 6. Browser

- BR-1. The user can browse modern websites with several tabs, JavaScript, WebSockets, audio and video.
- BR-2. Keyboard, mouse and full screen work, and the resolution follows the window size.
- BR-3. Text can be copied and pasted in both directions. Images should be supported where the local browser allows it. Limits of each local browser are documented.
- BR-4. The stream quality is configurable.
- BR-5. Bookmarks, settings, cookies and website sessions survive restarts and updates.
- BR-6. The interface is in French by default, and the language is configurable.
- BR-7. Current desktop versions of Chrome, Edge, Firefox and Safari are supported as local browsers. Tests are automated where possible; Safari is checked manually.
- BR-8. Native Chromium and Selkies features are preferred to new development.

## 7. Authentication

- AU-1. No route is reachable without authentication, except those needed to log in. This covers pages, WebSockets, file transfers and APIs.
- AU-2. MFA is mandatory. TOTP and WebAuthn (security keys and passkeys) are offered.
- AU-3. Repeated failed logins lead to a temporary ban, with configurable limits.
- AU-4. The user can log out explicitly. Sessions have an absolute lifetime (default: 12 hours) and an inactivity timeout (default: 1 hour), both configurable. An open remote browser counts as activity.
- AU-5. Logging out or reaching the absolute lifetime also closes WebSockets that are already open, within 60 seconds. Traefik checks authentication only when a WebSocket opens, so `gateway` must enforce this.
- AU-6. `gateway` does not trust an identity header unless the request came through Traefik and Authelia. Another container on `traefik-public` must not be able to bypass authentication.
- AU-7. The authentication cookie is removed before requests are forwarded to `chromium`.
- AU-8. Secrets are generated at installation, stored outside Git with restrictive permissions, and passwords are stored only as hashes.
- AU-9. Messages from Authelia, such as MFA enrolment codes, are written to a local file by default. SMTP can be configured.

## 8. Network isolation

- NE-1. `chromium` reaches the Internet only through `egress`. Bypassing the proxy settings from inside the container must not give network access.
- NE-2. `egress` refuses loopback, private, link-local, carrier-grade NAT, multicast and other reserved ranges, and cloud metadata services, in IPv4 and IPv6, including IPv4 addresses embedded in IPv6 ones.
- NE-3. `egress` resolves the name, checks every address, and connects to the address it checked. Redirects are checked as new requests. This prevents DNS rebinding.
- NE-4. `egress` also refuses the server's own public addresses, configured at installation, so that administration interfaces are not reachable from the remote browser.
- NE-5. `chromium` cannot reach other containers or services listening on the host, including through the gateway address of its Docker networks. See [ADR 0003](adr/0003-isolated-networks.md).
- NE-6. An optional allowlist restricts browsing to listed domains. It is off by default.
- NE-7. HTTP, HTTPS and WebSockets work. Allowed destination ports are configurable (default: 80 and 443).

**Accepted limitation:** traffic goes through an HTTP proxy, so UDP is unavailable. WebRTC audio and video calls (Meet, Teams and similar) are not expected to work in the remote browser, and QUIC is disabled.

## 9. Files

### 9.1 Downloads: from the remote browser to the user

- DL-1. Chromium saves downloads in a dedicated directory, separate from its profile.
- DL-2. The file interface lists, for each file: name, size, download date, expiry date, time left, state, and the actions "download" and "delete".
- DL-3. Files still being downloaded by Chromium are not offered for transfer.
- DL-4. Transfers are streamed without loading whole files into memory, and support HTTP range requests and resuming.
- DL-5. The interface is responsive, simple, and available in French and English.

### 9.2 Deletion after transfer

A web server cannot prove that a standard browser saved a file to disk. It only knows which bytes it sent without a connection error. Altana therefore works as follows:

- DT-1. A transfer is complete once every byte of the file has been sent successfully, in one response or in several range responses taken together.
- DT-2. The file is then marked "transferred" and deleted after a grace period (default: 10 minutes), during which it can be downloaded again.
- DT-3. A new transfer during the grace period suspends deletion. The full grace period restarts when that transfer ends.
- DT-4. An interrupted or failed transfer never counts as complete. The file is kept and can be retried.
- DT-5. The file interface states this behaviour and shows the deletion time.
- DT-6. Deletion is decided and carried out by the server only.

### 9.3 Expiry

- EX-1. A file that was not transferred is deleted 5 hours after Chromium finished downloading it.
- EX-2. The expiry date is stored and survives restarts.
- EX-3. Expiry is checked at least every 60 seconds.
- EX-4. A file being transferred is not deleted. Stalled transfers time out, so they cannot postpone expiry indefinitely.
- EX-5. For a transferred file, the end of the grace period replaces the expiry date, even if it is later.
- EX-6. Incomplete downloads with no activity are removed after a configurable delay.
- EX-7. File records are deleted together with the files.
- EX-8. Deletion can only affect the download and upload directories.

### 9.4 Uploads: from the user to the remote browser

- UP-1. The user can send files to a dedicated upload directory, from which Chromium can submit them to websites. The native Selkies upload is used. See [ADR 0004](adr/0004-selkies-uploads.md).
- UP-2. The native Selkies download is disabled, because it would bypass the deletion rules.
- UP-3. Uploaded files appear in the file interface and are deleted 5 hours after the upload ends. The user can delete them earlier.
- UP-4. Rules EX-2, EX-3, EX-6, EX-7 and EX-8 also apply to uploads.

### 9.5 Storage limits

- ST-1. Configurable limits apply to the size of one file, to the total size, and to the free disk space that must remain.
- ST-2. When a limit is reached, the operation is refused or stopped, the incomplete file is removed, and the interface explains why.
- ST-3. Chromium writes its downloads directly to disk, so `gateway` enforces the limits by monitoring. A limit can be exceeded briefly; the free-space reserve must be large enough to absorb this.
- ST-4. The browser profile has a configurable maximum size. When websites exceed it, their data is deleted.

### 9.6 Settings

| Setting | Default |
| --- | --- |
| `DOWNLOAD_DIRECTORY` | `/downloads` |
| `DOWNLOAD_RETENTION_SECONDS` | `18000` |
| `DOWNLOAD_CLEANUP_INTERVAL_SECONDS` | `60` |
| `DOWNLOAD_DELETE_AFTER_TRANSFER` | `true` |
| `DOWNLOAD_TRANSFER_GRACE_SECONDS` | `600` |
| `DOWNLOAD_INCOMPLETE_RETENTION_SECONDS` | `3600` |
| `DOWNLOAD_MAX_FILE_SIZE` | 5 GiB |
| `DOWNLOAD_MAX_TOTAL_SIZE` | 20 GiB |
| `UPLOAD_DIRECTORY` | `/uploads` |
| `UPLOAD_RETENTION_SECONDS` | `18000` |
| `UPLOAD_MAX_FILE_SIZE` | 5 GiB |
| `UPLOAD_MAX_TOTAL_SIZE` | 10 GiB |
| `STORAGE_MIN_FREE_SPACE` | 5 GiB |
| `PROFILE_MAX_SIZE` | 5 GiB |

`DOWNLOAD_CLEANUP_INTERVAL_SECONDS` applies to uploads too and cannot exceed 60.

## 10. Security

### Containers

- SE-1. No `privileged` mode, no Docker socket, no `host` network.
- SE-2. Each container has only the volumes and Linux capabilities it needs, and configurable resource limits. `no-new-privileges` is enabled where compatible.
- SE-3. The remote desktop offers no terminal and no `sudo`. The upstream image provides both by default and has settings to disable them.
- SE-4. The Chromium sandbox should be enabled. The upstream launcher passes `--no-sandbox`, so the launcher must be replaced and a suitable seccomp profile is needed. See [ADR 0002](adr/0002-chromium-sandbox.md). If this proves impossible without weakening the container further, the reason and the remaining risk are documented and submitted to the owner.
- SE-5. Chromium cannot browse local files through `file://` addresses, except as needed to upload files.

### File handling

- SE-6. File names from websites are untrusted. Path traversal, symbolic links, special files and access outside the two directories are refused.
- SE-7. Files are always sent as attachments and never displayed or executed.
- SE-8. Actions that change data are protected against CSRF.
- SE-9. Logs contain no secrets, cookies, tokens or file contents.

### Supply chain

- SE-10. Images are pinned to a version and digest. `latest` is not used.

## 11. Data

| Data | Kept | Backed up |
| --- | --- | --- |
| Chromium profile | Yes | Yes |
| Configuration, secrets, Authelia accounts and MFA data | Yes | Yes |
| File records | Until the file is deleted | No |
| Downloaded and uploaded files | Until transfer or expiry | No |
| Caches | No | No |

Backups contain secrets and website sessions. The documentation must say so and explain how to protect them.

## 12. Quality

All of the following run in CI and must pass, with no finding of medium severity or higher:

- unit, integration and end-to-end tests;
- linting and static analysis;
- security, dependency and image analysis;
- secret detection.

**Upstream images.** Third-party images can contain known vulnerabilities that only their publisher can fix. A finding of medium severity or higher in such an image is accepted only if no fixed version is available, and it is listed in a reviewed exceptions file with a reason and an expiry date. No exception applies to Altana's own code or to its direct dependencies.

End-to-end tests run the full stack behind a test Traefik, with shortened retention times.

## 13. Acceptance criteria

| # | Scenario | Expected result |
| --- | --- | --- |
| 1 | Access without authentication, on every route including WebSockets | Refused |
| 2 | Access with valid credentials and MFA | Allowed |
| 3 | Repeated failed logins | Temporary ban |
| 4 | Logout while the remote browser is open | Display closed within 60 seconds |
| 5 | Direct access to a backend from the Internet | Impossible |
| 6 | Access to `gateway` from another container with forged headers | Refused |
| 7 | Web browsing, tabs, WebSockets, audio and video | Working |
| 8 | Clipboard in both directions | Working |
| 9 | Container restart or update | Profile and persistent data kept |
| 10 | Download in Chromium | File available in the interface once complete |
| 11 | Complete transfer | File deleted after the grace period |
| 12 | Interrupted transfer, then retry | File kept, retry works |
| 13 | Transfer resumed with range requests | Complete only when all bytes were sent |
| 14 | Large file | Memory use stays bounded |
| 15 | Simultaneous transfers | Working |
| 16 | Manual deletion | Working |
| 17 | File not transferred within the retention time | Deleted automatically |
| 18 | Restart during the retention time | Original expiry kept |
| 19 | Expiry during an active transfer | File not deleted early |
| 20 | File sent to the remote browser | Usable in Chromium, then deleted at expiry |
| 21 | Path traversal or symbolic link | Refused |
| 22 | Access to other containers, the host or private networks, in IPv4 and IPv6 | Refused |
| 23 | DNS rebinding, or redirect to a private address | Refused |
| 24 | Allowlist enabled | Only listed domains reachable |
| 25 | Storage limit reached | Handled cleanly, server disk not filled |
| 26 | Two instances on one server | No interference |

## 14. Deliverables

- `compose.yaml`, `.env.example`, Dockerfiles, service configurations and source code, under `src/`;
- installation and maintenance scripts;
- automated tests and CI;
- user documentation in `docs/users/`, in French and English: installation, Traefik integration, administration, update, backup, restore, uninstallation, use, and an illustrated tutorial;
- a list of known limitations.

Development documentation is in English.

## 15. Licence and visibility

The project is released under GPL-3.0. The GitHub repository is public. Third-party images are referenced or built upon under their own licences.

## 16. Known limitations

- The server cannot confirm that a file was saved on the user's disk (section 9.2).
- WebRTC calls are not expected to work in the remote browser (section 8).
- Storage limits on downloads can be exceeded briefly (section 9.5).
- Websites may detect or block a browser hosted in a data centre.
- Altana reduces the risk to the user's computer but does not make a downloaded file safe to open. Files are not scanned for malware.
