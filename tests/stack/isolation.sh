#!/usr/bin/env bash
# Two instances run on one server without interference, and the browser reaches neither the host nor other containers.
# shellcheck source=tests/stack/lib.sh
source "$(dirname "$0")/lib.sh"

a="$prefix-a" b="$prefix-b"
start_traefik
start_instance "$a" "a-$$.example.test" &
start_instance "$b" "b-$$.example.test"
wait $!

for name in a b; do
  if ! wait_for "the route of $name" is_routed "$name-$$.example.test"; then docker logs "$prefix-traefik"; exit 1; fi
done
expect "each instance has its own login page" "a-$$.example.test b-$$.example.test" \
  "$(for name in a b; do request "$name-$$.example.test" /auth/ | grep -o 'base href="https://[^/]*' | cut -d/ -f3; done | xargs)"

# Containers
containers() { compose "$a" ps --all --quiet; }
inspect() {
  # shellcheck disable=SC2046 # One word per container.
  docker inspect $(containers) --format "$1" | sort -u
}
expect "no port is published on the host" "map[]" "$(inspect '{{.HostConfig.PortBindings}}')"
expect "no container is privileged" false "$(inspect '{{.HostConfig.Privileged}}')"
expect "no container has a capability" "[ALL] []" "$(inspect '{{.HostConfig.CapDrop}} {{.HostConfig.CapAdd}}')"
expect "privileges cannot be escalated" "" "$(inspect '{{.HostConfig.SecurityOpt}}' | grep -v no-new-privileges)"
expect "no image is writable" true "$(inspect '{{.HostConfig.ReadonlyRootfs}}')"
expect "no container runs as root" "" "$(inspect '{{.Config.User}}' | grep -E '^(root|0?)(:.*)?$')"
expect "every container has limits" "" \
  "$(inspect '{{.HostConfig.Memory}} {{.HostConfig.NanoCpus}} {{.HostConfig.PidsLimit}}' | grep -E '(^| )(0|<nil>|-1)( |$)')"
expect "each container has only the volumes it needs" "authelia:/data downloads:/downloads downloads:/downloads gateway:/data \
profile:/config uploads:/uploads uploads:/uploads" \
  "$(inspect "{{range .Mounts}}{{.Name}}:{{.Destination}} {{end}}" | tr ' ' '\n' | sed -n "s/^${a}_//p" | sort | xargs)"
expect "only the secrets of the host are mounted" "$(printf "$work/$a/secrets/%s " reset_password session smtp_password storage | xargs)" \
  "$(inspect '{{range .Mounts}}{{if eq .Type "bind"}}{{.Source}} {{end}}{{end}}' | xargs -n 1 | sort | xargs)"
expect "every image is pinned" "" "$(grep --no-filename '^FROM .*:' "$root"/src/*/Dockerfile | grep -v '@sha256:')"

# Networks
members() {
  docker network inspect "$1" --format '{{range .Containers}}{{.Name}}{{"\n"}}{{end}}' | grep . | sort | xargs
}
expect "only the gateway shares a network with the browser" "$a-chromium-1 $a-gateway-1" "$(members "${a}_browser")"
expect "only the gateway shares a network with Authelia" "$a-authelia-1 $a-gateway-1" "$(members "${a}_login")"
expect "only the proxy shares the other one" "$a-chromium-1 $a-egress-1" "$(members "${a}_outbound")"
expect "only the proxy has Internet access" "$a-egress-1" "$(members "${a}_internet")"
expect "only the gateways, Authelia and Traefik share the public network" \
  "$a-authelia-1 $a-gateway-1 $b-authelia-1 $b-gateway-1 $prefix-traefik" "$(members "$public")"

# probe <address> <port>: from inside the browser's container, without its proxy settings.
probe() {
  # shellcheck disable=SC2016 # The variables belong to the inner shell.
  docker exec "$a-chromium-1" timeout 2 bash -c 'exec 3<>"/dev/tcp/$0/$1"' "$1" "$2" 2>/dev/null &&
    echo open || echo closed
}
port=$((30000 + $$ % 10000))
python3 "$here/web.py" "$port" &
host_pids+=($!)
wait_for "the server on the host" curl --silent --fail --noproxy '*' "http://127.0.0.1:$port/"

expect "the browser reaches its proxy" open "$(probe egress 3128)"
expect "the browser has no route" "" "$(docker exec "$a-chromium-1" awk 'NR > 1 && $2 == "00000000"' /proc/net/route)"
read -ra host_addresses <<<"$(hostname -I)"
for address in "${host_addresses[@]}"; do
  expect "the browser does not reach the host at $address" closed "$(probe "$address" "$port")"
done
address_in() { docker inspect "$1" --format "{{with index .NetworkSettings.Networks \"$2\"}}{{.IPAddress}}{{end}}"; }
while read -r name container network port; do
  address=$(address_in "$container" "$network")
  expect "$name has an address" yes "$([ -n "$address" ] && echo yes)"
  expect "the browser does not reach $name" closed "$(probe "$address" "$port")"
done <<EOF
Traefik $prefix-traefik $public 443
its-own-gateway-from-outside $a-gateway-1 $public 8080
Authelia $a-authelia-1 $public 9091
Authelia-inside $a-authelia-1 ${a}_login 9091
the-other-gateway $b-gateway-1 $public 8080
the-other-gateway-inside $b-gateway-1 ${b}_browser 8080
the-other-proxy $b-egress-1 ${b}_outbound 3128
the-other-browser $b-chromium-1 ${b}_browser 3000
EOF

# Interference
docker exec "$a-chromium-1" touch /downloads/only-in-a
expect "the instances do not share their volumes" "" "$(docker exec "$b-chromium-1" ls /downloads)"
started=$(docker inspect "$b-chromium-1" "$b-gateway-1" "$b-egress-1" --format '{{.Id}} {{.State.StartedAt}}')
compose "$a" down --volumes >/dev/null 2>&1
expect "removing an instance leaves nothing of it" "" \
  "$(docker ps --all --format '{{.Names}}' --filter "name=^$a"; docker volume ls --quiet --filter "name=^$a"; docker network ls --quiet --filter "name=^$a")"
expect "the other instance keeps running" "$started" \
  "$(docker inspect "$b-chromium-1" "$b-gateway-1" "$b-egress-1" --format '{{.Id}} {{.State.StartedAt}}')"
expect "it still answers" 200 "$(status "b-$$.example.test" /auth/api/health)"

finish
