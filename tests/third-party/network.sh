#!/usr/bin/env bash
# ADR 0003: a container on an isolated internal network cannot reach the host, other containers or a DNS resolver.
# shellcheck source=tests/third-party/lib.sh
source "$(dirname "$0")/lib.sh"

port=$((20000 + $$ % 10000))
python3 "$here/web.py" "$port" &
host_pids+=($!)
wait_for "the server on the host" curl --silent --fail --noproxy '*' "http://127.0.0.1:$port/"

# probe <network> <address> <port>
probe() {
  docker run --rm --network "$1" --user 1000:1000 --cap-drop ALL --volume "$here/connect.py:/connect.py:ro" \
    --entrypoint python3 "$CHROMIUM_IMAGE" /connect.py "$2" "$3"
}
# subnet_of <network> <index>
subnet_of() { docker network inspect "$1" --format "{{(index .IPAM.Config $2).Subnet}}"; }
# first_address <subnet>: the address Docker gives to the host by default.
first_address() { python3 -c 'import ipaddress, sys; print(ipaddress.ip_network(sys.argv[1])[1])' "$1"; }

ipv6_plain=()
ipv6_isolated=()
if has_ipv6; then
  ipv6_plain=(--ipv6)
  ipv6_isolated=(--ipv6 --opt com.docker.network.bridge.gateway_mode_ipv6=isolated)
fi
docker network create --internal "${ipv6_plain[@]}" "$prefix-plain" >/dev/null
docker network create --internal "${ipv6_isolated[@]}" \
  --opt com.docker.network.bridge.gateway_mode_ipv4=isolated "$prefix-isolated" >/dev/null
docker network create "${ipv6_plain[@]}" "$prefix-other" >/dev/null
docker run --detach --name "$prefix-neighbour" --network "$prefix-other" --volume "$here/web.py:/web.py:ro" \
  --entrypoint python3 "$CHROMIUM_IMAGE" /web.py 80 >/dev/null
neighbour=$(address_of "$prefix-neighbour")
wait_for "the neighbour" curl --silent --fail --noproxy '*' "http://$neighbour/"

# The first result proves that the probe works, and why "internal" alone is not enough.
expect "a plain internal network reaches the host" open \
  "$(probe "$prefix-plain" "$(first_address "$(subnet_of "$prefix-plain" 0)")" "$port")"

isolated_gateway=$(docker network inspect "$prefix-isolated" --format '{{(index .IPAM.Config 0).Gateway}}')
expect "the host has no address in the isolated network" "" "${isolated_gateway//invalid IP/}"
targets=("$(first_address "$(subnet_of "$prefix-plain" 0)")" "$(first_address "$(subnet_of "$prefix-other" 0)")")
read -ra host_addresses <<<"$(hostname -I)"
for address in "${targets[@]}" "${host_addresses[@]}"; do
  expect "the isolated network does not reach the host at $address" closed "$(probe "$prefix-isolated" "$address" "$port")"
done
expect "the isolated network does not reach another container" closed "$(probe "$prefix-isolated" "$neighbour" 80)"

if [ ${#ipv6_isolated[@]} -gt 0 ]; then
  expect "a plain internal network reaches the host in IPv6" open \
    "$(probe "$prefix-plain" "$(first_address "$(subnet_of "$prefix-plain" 1)")" "$port")"
  bridge="br-$(docker network inspect "$prefix-isolated" --format '{{slice .Id 0 12}}')"
  # A link-local address would let a container reach the host without a route.
  expect "the host has no IPv6 address on the isolated bridge" "" \
    "$(awk -v bridge="$bridge" '$6 == bridge { print $1 }' /proc/net/if_inet6)"
  neighbour6=$(docker inspect "$prefix-neighbour" \
    --format '{{range .NetworkSettings.Networks}}{{.GlobalIPv6Address}}{{end}}')
  expect "the isolated network does not reach another container in IPv6" closed \
    "$(probe "$prefix-isolated" "$neighbour6" 80)"
fi

resolve() {
  docker run --rm --network "$1" --user 1000:1000 --cap-drop ALL --entrypoint python3 "$CHROMIUM_IMAGE" -c \
    'import socket
try:
    print(socket.gethostbyname("example.com"))
except OSError:
    print("no answer")'
}
expect "the isolated network does not resolve Internet names" "no answer" "$(resolve "$prefix-isolated")"

finish
