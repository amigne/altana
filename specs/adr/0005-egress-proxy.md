# ADR 0005: use Squid as the outbound proxy

Status: accepted. Verified with `ubuntu/squid` 7.2-26.04 by [`tests/third-party/egress.sh`](../../tests/third-party/egress.sh).

## Context

Section 5 prefers an existing proxy if one meets section 8 (NE-1 to NE-4 and NE-7), and otherwise a development in Go. Two maintained proxies were tested.

| Requirement | Squid 7 | Smokescreen 1.0.1 |
| --- | --- | --- |
| NE-2, reserved ranges in IPv4 and IPv6 | Yes, by configuration | Mostly built in, the rest by configuration |
| NE-3, a name with both a public and a private address | Refused | Allowed, through the public address |
| NE-3, connection to the address that was checked | Yes, see below | Yes |
| NE-4, the server's own addresses | Yes, by configuration | Yes, by configuration |
| NE-6, optional allowlist | Yes | Yes |
| NE-7, configurable destination ports | Yes | **No**: a request to port 8443 was accepted, and no option limits ports |

## Decision

Squid, with the rules of [`src/egress/squid.conf`](../../src/egress/squid.conf).

Squid looks a name up once and keeps the answer, which serves both the check and the connection. `negative_dns_ttl` sets the shortest time an answer is kept, even if the site's DNS server announces less. A name that could not be resolved is refused, because it might resolve to a private address a moment later.

## Result

- The test sends requests for 20 seconds to names whose address alternates between public and private with a lifetime of zero. None reached the private server. Before the rules were written down, about 190,000 such requests with answers kept for one second gave the same result.
- Squid runs as an ordinary user with a read-only image and no capability. Neither a cache nor a log of the visited sites is kept.

## Consequences

- The protection against DNS rebinding depends on Squid's cache, not on a published guarantee. The test must stay in the suite and pass at each update of Squid.
- The packages of this image are not visible to Trivy, whose "no vulnerability" result means nothing here. The image lists its packages in `/usr/share/rocks/dpkg.query`. The image scan must read that list, and must fail for an image in which it finds no package.
