# ADR 0003: use isolated internal networks for Chromium

Status: accepted. Verified with Docker Engine 29.10.2 by [`tests/third-party/network.sh`](../../tests/third-party/network.sh).

## Context

`chromium` must not reach the host or other containers, including through the gateway address of its networks (NE-1, NE-5).

## Decision

The networks of `chromium` are `internal` and use these options of the bridge driver:

```yaml
driver_opts:
  com.docker.network.bridge.gateway_mode_ipv4: isolated
  com.docker.network.bridge.gateway_mode_ipv6: isolated
```

## Result

- `internal: true` alone is **not enough**: the host keeps an address on the bridge, and a container reaches every service of the host that listens on all addresses.
- With the `isolated` mode, the host has no address on the bridge, in IPv4 or IPv6. The container has no route to the host, to other networks or to the Internet.
- Docker's resolver does not forward queries about Internet names from such a network. DNS cannot be used to get data out.

## Consequences

- `gateway` and `egress` are attached to these networks and to a second network each. They are the only ways in and out.
- An older Docker Engine may not know this mode. It was added in 28.0. Before the installation, the script creates a network and checks that it has no gateway address, rather than rely on a version number.
- Traffic between containers of the same network is not filtered. `chromium` therefore shares one network with `gateway` and another with `egress`, and no other container joins them.
