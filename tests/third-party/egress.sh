#!/usr/bin/env bash
# ADR 0005: Squid filters destinations by address, and connects only to addresses it checked.
# shellcheck source=tests/third-party/lib.sh
source "$(dirname "$0")/lib.sh"

# These networks are internal: the addresses never leave this machine. The first two are in public ranges.
id=$(($$ % 250))
public="11.9.$id" private="10.99.$id"
public6="2a0f:ffff:$id" private6="fd00:a17a:$id"
public_options=(--subnet "$public.0/24") private_options=(--subnet "$private.0/24")
web_public=(--ip "$public.10") web_private=(--ip "$private.10")
dns=("$public.10" "$private.10")
ipv6=
if has_ipv6; then
  ipv6=yes
  public_options+=(--ipv6 --subnet "$public6::/64")
  private_options+=(--ipv6 --subnet "$private6::/64")
  web_public+=(--ip6 "$public6::10")
  web_private+=(--ip6 "$private6::10")
  dns+=("$public6::10" "$private6::10")
fi
docker network create --internal "${public_options[@]}" "$prefix-public" >/dev/null
docker network create --internal "${private_options[@]}" "$prefix-private" >/dev/null

docker run --detach --name "$prefix-web" --network "$prefix-public" "${web_public[@]}" \
  --volume "$here/web.py:/web.py:ro" --entrypoint python3 "$CHROMIUM_IMAGE" /web.py 80 443 8080 >/dev/null
docker network connect "${web_private[@]}" "$prefix-private" "$prefix-web"
docker run --detach --name "$prefix-dns" --network "$prefix-public" --ip "$public.53" \
  --volume "$here/dns.py:/dns.py:ro" --entrypoint python3 "$CHROMIUM_IMAGE" /dns.py "${dns[@]}" >/dev/null
docker run --detach --name "$prefix-egress" --network "$prefix-public" --ip "$public.20" --dns "$public.53" \
  --user 13:13 --read-only --cap-drop ALL --security-opt no-new-privileges \
  --volume "$root/src/egress/squid.conf:/etc/squid/squid.conf:ro" \
  --entrypoint /usr/sbin/squid-gnutls "$SQUID_IMAGE" -N -f /etc/squid/squid.conf >/dev/null
docker network connect "$prefix-private" "$prefix-egress"
proxy="http://$public.20:3128"

# visit <url>: what the browser would get.
visit() {
  local answer
  answer=$(curl --silent --globoff --noproxy '' --max-time 20 --proxy "$proxy" --location "$@" --write-out '\n%{http_code}') || true
  case $answer in
    reached*) head -n 1 <<<"$answer" ;;
    *$'\n'403 | *$'\n'000) echo refused ;;
    *) echo "unexpected: ${answer##*$'\n'}" ;;
  esac
}
ready() { [ "$(visit http://public.test/)" = "reached $public.10 80" ]; }
if ! wait_for "Squid" ready; then docker logs "$prefix-egress"; exit 1; fi

# Without this result, a refusal below would prove nothing.
expect "the private server works" "reached $private.10 80" \
  "$(docker exec "$prefix-web" curl --silent "http://$private.10/")"
expect "a CONNECT tunnel works" "reached $public.10 80" "$(visit --proxytunnel http://public.test/)"
expect "port 443 is allowed" "reached $public.10 443" "$(visit http://public.test:443/)"
expect "port 8080 is refused" refused "$(visit http://public.test:8080/)"
expect "a tunnel to port 8080 is refused" refused "$(visit --proxytunnel http://public.test:8080/)"

for host in private.test mixed.test mixed-reversed.test "$private.10" "[::ffff:$private.10]" missing.test; do
  expect "$host is refused" refused "$(visit "http://$host/")"
  expect "a tunnel to $host is refused" refused "$(visit --proxytunnel "http://$host/")"
done
expect "a redirect to a private address is refused" refused "$(visit http://public.test/redirect-to-private)"

# Refusals must come from the rules and be immediate: Squid answers 403 before connecting.
code() { curl --silent --globoff --noproxy '' --max-time 5 --proxy "$proxy" --output /dev/null --write-out '%{http_code}' "$1" || true; }
for address in 0.0.0.0 0.1.2.3 10.0.0.1 100.64.0.1 100.127.255.254 127.0.0.1 127.9.9.9 169.254.169.254 172.16.0.1 \
  172.31.255.254 192.0.0.1 192.0.2.1 192.88.99.1 192.168.1.1 198.18.0.1 198.19.255.254 198.51.100.1 203.0.113.1 \
  224.0.0.1 239.255.255.255 240.0.0.1 255.255.255.255; do
  expect "$address is refused" 403 "$(code "http://$address/")"
  hex=$(python3 -c 'import ipaddress, sys; print(ipaddress.ip_address(sys.argv[1]).packed.hex())' "$address")
  expect "a name for $address is refused" 403 "$(code "http://ip-$hex.test/")"
done

expect "changing DNS answers never give access to the private server" "no leak" \
  "$(python3 "$here/rebinding.py" "$public.20" 3128 20 "$private.10")"

if [ -n "$ipv6" ]; then
  expect "a public IPv6 address is reachable" "reached $public6::10 80" "$(visit http://public6.test/)"
  for host in private6.test mixed6.test "[$private6::10]"; do
    expect "$host is refused" refused "$(visit "http://$host/")"
  done
  for address in :: ::1 ::7f00:1 ::ffff:127.0.0.1 ::ffff:10.0.0.1 64:ff9b::a00:1 64:ff9b:1::a00:1 100::1 2001::1 \
    2001:db8::1 2002:a00:1::1 3fff::1 5f00::1 fc00::1 fd00:ec2::254 fe80::1 fec0::1 ff02::1; do
    expect "[$address] is refused" 403 "$(code "http://[$address]/")"
    hex=$(python3 -c 'import ipaddress, sys; print(ipaddress.ip_address(sys.argv[1]).packed.hex())' "$address")
    expect "a name for $address is refused" 403 "$(code "http://ip-$hex.test/")"
  done
fi

finish
