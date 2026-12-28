#!/usr/bin/env bash
# ADR 0005: Squid filters destinations by address, and connects only to addresses it checked. This tests the image of
# Altana, which scripts/check.sh builds first.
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
# The server's own addresses, one for each network. $public.99 answers too, so that only the rule can refuse it.
server=("$public.99")
if [ -n "$ipv6" ]; then server+=("$public6::99"); fi
docker run --detach --name "$prefix-server" --network "$prefix-public" --ip "$public.99" ${ipv6:+--ip6 "$public6::99"} \
  --volume "$here/web.py:/web.py:ro" --entrypoint python3 "$CHROMIUM_IMAGE" /web.py 80 >/dev/null

egress_options=(--user 13:13 --read-only --cap-drop ALL --security-opt no-new-privileges
  --tmpfs "/run/egress:uid=13,gid=13,mode=700")
# start_egress <name> <address> <allowed ports> [allowed domains]
start_egress() {
  docker run --detach --name "$prefix-$1" --network "$prefix-public" --ip "$2" --dns "$public.53" \
    "${egress_options[@]}" --env "SERVER_ADDRESSES=${server[*]}" --env "EGRESS_ALLOWED_PORTS=$3" \
    --env "EGRESS_ALLOWED_DOMAINS=${4:-}" altana-egress:check >/dev/null
}
start_egress egress "$public.20" "80 443"
start_egress other-ports "$public.21" "8080"
start_egress domains "$public.22" "80" "public.test .Tree.test private.test"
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

proxy="http://$public.21:3128"
expect "another allowed port works" "reached $public.10 8080" "$(visit http://public.test:8080/)"
expect "port 80 is then refused" refused "$(visit http://public.test/)"
proxy="http://$public.20:3128"

for host in www.public.test notpublic.test nottree.test www.tree.test; do
  expect "without a list of domains, $host is allowed" "reached $public.10 80" "$(visit "http://$host/")"
done
proxy="http://$public.22:3128"
for host in public.test PUBLIC.test tree.test www.tree.test a.b.tree.test; do
  expect "$host is in the list of domains" "reached $public.10 80" "$(visit "http://$host/")"
  expect "a tunnel to $host is in the list of domains" "reached $public.10 80" "$(visit --proxytunnel "http://$host/")"
done
for host in www.public.test notpublic.test nottree.test test "$public.10" private.test; do
  expect "with the list of domains, $host is refused" refused "$(visit "http://$host/")"
  expect "with the list of domains, a tunnel to $host is refused" refused "$(visit --proxytunnel "http://$host/")"
done
expect "with the list of domains, a redirect elsewhere is refused" refused "$(visit http://public.test/redirect-to-private)"
proxy="http://$public.20:3128"

expect "the server itself works" "reached $public.99 80" "$(docker exec "$prefix-web" curl --silent "http://$public.99/")"
for host in "$public.99" "[::ffff:$public.99]" "ip-$(printf '%02x' ${public//./ } 99).test"; do
  expect "the server's address is refused as $host" refused "$(visit "http://$host/")"
  expect "a tunnel to the server's address is refused as $host" refused "$(visit --proxytunnel "http://$host/")"
done

# settings <server addresses> <allowed ports> [allowed domains]: whether the proxy starts, however long this takes.
settings() {
  local container
  container=$(docker run --detach --name "$prefix-settings" --network none "${egress_options[@]}" \
    --env "SERVER_ADDRESSES=$1" --env "EGRESS_ALLOWED_PORTS=$2" --env "EGRESS_ALLOWED_DOMAINS=${3:-}" altana-egress:check)
  until [ "$(docker inspect "$container" --format '{{.State.Status}}')" = exited ]; do
    if grep --quiet 'Accepting HTTP Socket connections' <<<"$(docker logs "$container" 2>&1)"; then
      echo started
      docker rm --force "$container" >/dev/null
      return
    fi
    sleep 0.1
  done
  echo refused
  docker rm "$container" >/dev/null
}
expect "valid settings are accepted" started "$(settings "11.0.0.1 11.0.0.0/30 2a00:1::1" "80 443 65535")"
expect "a domain can be in the list twice" started "$(settings 11.0.0.1 80 "www.example.com .example.com a.example.com example.com")"
for domain in '*.example.com' 'https://example.com' example.com/path example.com:443 11.0.0.1 . .. a..b '"/etc/passwd"' \
  example.com. all,none; do
  expect "the domain $domain is refused" refused "$(settings 11.0.0.1 80 "$domain")"
done
while IFS='|' read -r addresses ports; do
  expect "the settings \"$addresses\" and \"$ports\" are refused" refused "$(settings "$addresses" "$ports")"
done <<'EOF'
|80
11.0.0.1|
11.0.0.1|0
11.0.0.1|65536
11.0.0.1|80-90
11.0.0.1|http
example.com|80
"/etc/passwd"|80
/11.0.0.1|80
11.0.0|80
11.0.0.1.2|80
300.0.0.1|80
11.0.0.1/33|80
12:34|80
*|80
EOF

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
  expect "the server's IPv6 address is refused" refused "$(visit "http://[$public6::99]/")"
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
