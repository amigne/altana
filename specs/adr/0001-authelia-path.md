# ADR 0001: serve Authelia under a path of the application's host name

Status: accepted. Verified with Authelia 4.39.28 and Traefik 3.8.3 by [`tests/third-party/authelia.sh`](../../tests/third-party/authelia.sh).

## Context

Section 5 of the requirements wants one host name for the browser, the file interface and Authelia, so that the session cookie is not sent to other applications of the same domain.

## Decision

Authelia listens under a path (`server.address: 'tcp://:9091/auth'`), and the application's host name is both the cookie's `domain` and the host of `authelia_url`. Traefik sends that path to Authelia without authentication, and protects everything else with the `/auth/api/authz/forward-auth` endpoint.

## Result

- The portal, its scripts and its login work under the path.
- The cookie carries `Domain=<host name>`, `HttpOnly`, `Secure` and `SameSite=Lax`. It is not sent to another host of the domain.
- A WebSocket that opens without a session is refused.

## Consequences

- Browsers send a cookie with a `Domain` attribute to subdomains of that host too. No application may be served under a subdomain of Altana's host name. The installation guide must say so.
- The host name must contain a dot, because Authelia refuses other cookie domains.
- Authelia runs as an ordinary user with a read-only image. This requires `server.disable_healthcheck: true`, as Authelia otherwise writes a file to its image; Compose defines the health check instead.
