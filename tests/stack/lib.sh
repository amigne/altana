#!/usr/bin/env bash
# Starts complete instances of Altana behind a test Traefik. scripts/check.sh builds the images first.
# shellcheck source=tests/third-party/lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/../third-party/lib.sh"

public="$prefix-public"

# compose <instance> <arguments...>
compose() {
  docker compose --file "$root/src/compose.yaml" --env-file "$work/$1.env" "${@:2}"
}

start_traefik() {
  docker network create "$public" >/dev/null
  docker run --detach --name "$prefix-traefik" --network "$public" \
    --volume /var/run/docker.sock:/var/run/docker.sock:ro "$TRAEFIK_IMAGE" \
    --providers.docker.exposedbydefault=false --entrypoints.websecure.address=:443 >/dev/null
  traefik_address=$(address_of "$prefix-traefik")
}

# start_instance <instance> <host name> [variable=value...]
start_instance() {
  local component
  for component in gateway chromium egress; do
    docker tag "altana-$component:check" "$1-$component"
  done
  {
    cat "$root/src/.env.example"
    printf '%s\n' "ALTANA_INSTANCE=$1" "ALTANA_HOST=$2" "TRAEFIK_NETWORK=$public" \
      "SERVER_ADDRESSES=11.8.0.1" "${@:3}"
  } >"$work/$1.env"
  if ! compose "$1" up --detach --wait --no-build >"$work/up.log" 2>&1; then
    cat "$work/up.log"
    compose "$1" logs --no-color
    return 1
  fi
}

# start_site <instance>: a website that the outbound proxy of the instance accepts, at http://site.test and
# https://site.test. Its address is in
# a public range, but the network is internal: nothing leaves this machine.
start_site() {
  openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj /CN=site.test -keyout "$work/site.key" -out "$work/site.crt" \
    2>/dev/null
  chmod a+r "$work/site.key"
  docker network create --internal --subnet "11.8.$(($$ % 250)).0/24" "$prefix-site" >/dev/null
  docker run --detach --name "$prefix-site" --network "$prefix-site" --network-alias site.test \
    --volume "$root/tests/stack/site.py:/site.py:ro" --volume "$work/site.crt:/site.crt:ro" --volume "$work/site.key:/site.key:ro" \
    --entrypoint python3 "$CHROMIUM_IMAGE" /site.py >/dev/null
  docker network connect "$prefix-site" "$1-egress-1"
}

# request <host name> <path> [options...]: what a visitor gets. Traefik answers with its own self-signed certificate.
request() {
  curl --silent --insecure --noproxy '*' --max-time 20 --resolve "$1:443:$traefik_address" "https://$1$2" "${@:3}"
}
status() { request "$@" --output /dev/null --write-out '%{http_code}'; }
is_routed() { [ "$(status "$1" /healthz)" = 204 ]; }
