#!/usr/bin/env bash
# Starts complete instances of Altana behind a test Traefik. scripts/check.sh builds the images first.
# shellcheck source=tests/third-party/lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/../third-party/lib.sh"

public="$prefix-public"

# compose <instance> <arguments...>. Each instance has its own copy of src/, as on a server.
compose() {
  docker compose --project-directory "$work/$1" "${@:2}"
}

start_traefik() {
  mkdir "$work/traefik"
  openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj /CN=example.test -addext 'subjectAltName=DNS:*.example.test' \
    -keyout "$work/traefik/tls.key" -out "$work/traefik/tls.crt" 2>/dev/null
  chmod a+r "$work/traefik/tls.key"
  cat >"$work/traefik/dynamic.yaml" <<'EOF'
tls:
  stores:
    default:
      defaultCertificate:
        certFile: /dynamic/tls.crt
        keyFile: /dynamic/tls.key
EOF
  docker network create "$public" >/dev/null
  docker run --detach --name "$prefix-traefik" --network "$public" \
    --volume /var/run/docker.sock:/var/run/docker.sock:ro --volume "$work/traefik:/dynamic:ro" "$TRAEFIK_IMAGE" \
    --providers.file.directory=/dynamic \
    --providers.docker.exposedbydefault=false --entrypoints.websecure.address=:443 >/dev/null
  traefik_address=$(address_of "$prefix-traefik")
}

# start_instance <instance> <host name> [variable=value...]
start_instance() {
  local component
  for component in gateway authelia chromium egress; do
    docker tag "altana-$component:check" "$1-$component"
  done
  cp -R "$root/src" "$work/$1"
  rm -rf "$work/$1/.env" "$work/$1/secrets"
  {
    cat "$root/src/.env.example"
    printf '%s\n' "ALTANA_INSTANCE=$1" "ALTANA_HOST=$2" "TRAEFIK_NETWORK=$public" \
      "SERVER_ADDRESSES=11.8.0.1" "${@:3}"
  } >"$work/$1/.env"
  "$work/$1/altana" init
  "$work/$1/altana" user tester tester@example.test >"$work/$1/user" 2>"$work/up.log" || { cat "$work/up.log"; return 1; }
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
  openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj /CN=site.test -addext 'subjectAltName=DNS:site.test' \
    -keyout "$work/site.key" -out "$work/site.crt" 2>/dev/null
  chmod a+r "$work/site.key"
  docker network create --internal --subnet "11.8.$(($$ % 250)).0/24" "$prefix-site" >/dev/null
  docker run --detach --name "$prefix-site" --network "$prefix-site" --network-alias site.test \
    --volume "$root/tests/stack/site.py:/site.py:ro" --volume "$work/site.crt:/site.crt:ro" --volume "$work/site.key:/site.key:ro" \
    --entrypoint python3 "$CHROMIUM_IMAGE" /site.py >/dev/null
  docker network connect "$prefix-site" "$1-egress-1"
}

# request <host name> <path> [options...]: what a visitor gets. No authority signed Traefik's certificate.
request() {
  curl --silent --insecure --noproxy '*' --max-time 20 --resolve "$1:443:$traefik_address" "https://$1$2" "${@:3}"
}
status() { request "$@" --output /dev/null --write-out '%{http_code}'; }
is_routed() { [ "$(status "$1" /auth/api/health) $(status "$1" /)" = "200 302" ]; }
password_of() { sed -n 's/^Password: //p' "$work/$1/user"; }

# prepare_logins <instance> <host name>: gives the user a TOTP secret, for the functions below.
prepare_logins() {
  login_instance=$1 login_host=$2 visitor=
  # shellcheck disable=SC2034 # Used by the tests.
  password=$(password_of "$1")
  secret=$(compose "$1" exec --no-TTY authelia authelia storage user totp generate tester |
    sed -n 's/.*secret=\([A-Z2-7]*\).*/\1/p' | head -n 1)
}
# Each $visitor has its own cookies.
cookies() { echo "$work/cookies-$login_instance-$visitor"; }
visit() { status "$login_host" "$1" --cookie "$(cookies)" --cookie-jar "$(cookies)" "${@:2}"; }
answer() {
  request "$login_host" "$1" --cookie "$(cookies)" --cookie-jar "$(cookies)" --output /dev/null \
    --write-out '%{http_code} %{redirect_url}' "${@:2}"
}
session_cookie() { awk '$6 == "authelia_session" { print $7 }' "$(cookies)"; }
# post <path> <JSON>
post() { visit "$1" --header 'Content-Type: application/json' --data "$2"; }
# first_factor <password> [remember]
first_factor() {
  post /auth/api/firstfactor "{\"username\":\"tester\",\"password\":\"$1\",\"keepMeLoggedIn\":${2:-false}}"
}
# second_factor <offset>: a code works once, so each login uses another one.
second_factor() {
  post /auth/api/secondfactor/totp "{\"token\":\"$(python3 "$root/tests/stack/totp.py" "$secret" "$1")\"}"
}
