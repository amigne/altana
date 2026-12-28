#!/usr/bin/env bash
# The gateway checks who sends a request, and closes the remote browser when the session ends.
# shellcheck source=tests/stack/lib.sh
source "$(dirname "$0")/lib.sh"

a="$prefix-gateway"
start_traefik
start_instance "$a" "a-$$.example.test" SESSION_EXPIRATION=50s SESSION_INACTIVITY=20s
wait_for "the route" is_routed "a-$$.example.test"
prepare_logins "$a" "a-$$.example.test"

websocket() { python3 "$root/tests/stack/websocket.py" "$traefik_address" "$login_host" "$(session_cookie)" "$1"; }
between() { if [ "$1" -ge "$2" ] && [ "$1" -le "$3" ]; then echo yes; else echo "$1 seconds"; fi; }

# A session in use ends after its absolute lifetime only, which is longer than its inactivity timeout.
visitor=1
first_factor "$password" >/dev/null
second_factor 0 >/dev/null
websocket 90 >"$work/lifetime" &
lifetime=$!

visitor=2
expect "the user logs in" "200 200" "$(first_factor "$password") $(second_factor 1)"
expect "the remote browser answers" 200 "$(visit /browser/)"
expect "no other host name is served" 421 "$(docker run --rm --network "$public" --entrypoint curl "$CHROMIUM_IMAGE" \
  --silent --output /dev/null --write-out '%{http_code}' "http://$a-gateway-1:8080/")"

# from <container options...> -- <curl arguments...>: the status that another container gets from the gateway.
from_public() {
  docker run --rm --network "$public" --entrypoint curl "$CHROMIUM_IMAGE" --silent --output /dev/null \
    --write-out '%{http_code}' --header "Host: $login_host" "$@" "http://$a-gateway-1:8080/browser/"
}
forged=(--header 'Remote-User: tester' --header 'Remote-Groups: admins' --header 'Remote-Email: tester@example.test'
  --header "X-Forwarded-Host: $login_host" --header 'X-Forwarded-Proto: https' --header 'X-Forwarded-For: 127.0.0.1')
expect "another container is refused" 401 "$(from_public)"
expect "forged headers are refused" 401 "$(from_public "${forged[@]}")"
expect "a forged cookie is refused" 401 "$(from_public "${forged[@]}" --header 'Cookie: authelia_session=forged')"
expect "a WebSocket with forged headers is refused" 401 "$(from_public "${forged[@]}" --header 'Connection: Upgrade' \
  --header 'Upgrade: websocket' --header "Origin: https://$login_host")"
expect "the same request with the session of the user is accepted" 200 \
  "$(from_public --header "Cookie: authelia_session=$(session_cookie)")"
# shellcheck disable=SC2016 # The variable belongs to the inner shell.
expect "the remote browser itself is refused" "HTTP/1.1 401 Unauthorized" "$(docker exec "$a-chromium-1" timeout 5 bash -c '
  exec 3<>/dev/tcp/gateway/8080
  printf "GET /browser/ HTTP/1.1\r\nHost: $0\r\nRemote-User: tester\r\nConnection: close\r\n\r\n" >&3
  head -n 1 <&3' "$login_host" | tr -d '\r')"

websocket 60 >"$work/logout" &
logout=$!
is_open() { grep -q 101 "$work/logout"; }
wait_for "the WebSocket" is_open
expect "the user logs out" 200 "$(post /auth/api/logout '{}')"
wait "$logout"
expect "the remote browser is closed after logout" yes "$(between "$(tail -n 1 "$work/logout")" 0 40)"

wait "$lifetime"
expect "a WebSocket opens in a short session" 101 "$(head -n 1 "$work/lifetime")"
expect "it is closed after the absolute lifetime" yes "$(between "$(tail -n 1 "$work/lifetime")" 40 85)"

finish
