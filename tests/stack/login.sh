#!/usr/bin/env bash
# Nothing is reachable without both factors, failures lead to a ban, and sessions end.
# shellcheck source=tests/stack/lib.sh
source "$(dirname "$0")/lib.sh"

a="$prefix-login" host="login-$$.example.test"
start_traefik
start_instance "$a" "$host" SESSION_EXPIRATION=12s SESSION_INACTIVITY=6s LOGIN_MAX_RETRIES=3 LOGIN_FIND_TIME=8s \
  LOGIN_BAN_TIME=8s
wait_for "the route" is_routed "$host"
prepare_logins "$a" "$host"

websocket=(--http1.1 --header 'Connection: Upgrade' --header 'Upgrade: websocket' --header 'Sec-WebSocket-Version: 13'
  --header 'Sec-WebSocket-Key: AAAAAAAAAAAAAAAAAAAAAA==')
paths=(/ /healthz /browser/ /api/files /download/1 /auth../healthz /authentication //healthz /AUTH/)

# is_refused <answer>: a redirection to the login, or a refusal.
is_refused() {
  case $1 in
    "302 https://$host/auth/"* | "303 https://$host/auth/"* | "401 "* | "403 "*) echo refused ;;
    *) echo "answered $1" ;;
  esac
}
all_refused() {
  local path
  for path in "${paths[@]}"; do
    expect "$path is refused $1" refused "$(is_refused "$(answer "$path" --path-as-is)")"
    expect "a WebSocket on $path is refused $1" refused "$(is_refused "$(answer "$path" --path-as-is "${websocket[@]}")")"
    expect "a POST to $path is refused $1" refused "$(is_refused "$(answer "$path" --path-as-is --data x=1)")"
  done
}
# Traefik cleans "/auth/../healthz" before it chooses a route.
expect "a path that leaves the login page is refused" refused "$(is_refused "$(answer /auth/../healthz --path-as-is)")"
all_refused "before login"
expect "an encoded path that leaves the login page does not reach the application" 1 \
  "$(request "$host" '/auth/..%2fhealthz' --path-as-is | grep -c "<base href=\"https://$host/auth/\"")"
expect "forged identity headers change nothing" refused \
  "$(is_refused "$(answer / --header 'Remote-User: tester' --header 'X-Forwarded-User: tester' --header 'X-Original-URL: /auth/')")"

visitor=1
expect "the password is accepted" 200 "$(first_factor "$password")"
all_refused "with the password only"
# The checks above may take longer than a session without activity lasts.
expect "both factors are accepted" "200 200" "$(first_factor "$password") $(second_factor -1)"
expect "the application is then reachable" 204 "$(visit /healthz)"
expect "logging out works" 200 "$(post /auth/api/logout '{}')"
expect "the application is refused after logout" refused "$(is_refused "$(answer /healthz)")"

visitor=2
expect "the options of a login are accepted" "200 200" "$(first_factor "$password" true) $(second_factor 0)"
expect "a session that asks to be remembered works" 204 "$(visit /healthz)"
sleep 7
expect "it ends without activity" refused "$(is_refused "$(answer /healthz)")"

visitor=3
first_factor "$password" >/dev/null
second_factor 1 >/dev/null
used=$(($(date +%s) / 30 + 1))
SECONDS=0
while [ "$(visit /healthz)" = 204 ] && [ "$SECONDS" -lt 30 ]; do sleep 1; done
expect "a session in use ends after its absolute lifetime" yes \
  "$(if [ "$SECONDS" -ge 10 ] && [ "$SECONDS" -le 14 ]; then echo yes; else echo "after $SECONDS seconds"; fi)"

visitor=4
for try in 1 2 3; do
  expect "wrong password $try is refused" 401 "$(first_factor wrong)"
done
expect "the right password is refused during the ban" 401 "$(first_factor "$password")"
visitor=5
allowed_again() { [ "$(first_factor "$password")" = 200 ]; }
expect "it is accepted after the ban" yes "$(wait_for "the end of the ban" allowed_again && echo yes)"

# Changes of the account
api() { request "$login_host" "/auth/api/$1" --cookie "$(cookies)" --cookie-jar "$(cookies)" --header 'Content-Type: application/json' "${@:2}"; }
visitor=6
# The login page also asks who the user is. Authelia then knows that there is a second factor.
first_factor "$password" >/dev/null
post /auth/api/user/info '{}' >/dev/null
api user/session/elevation --request POST --data '{}' >/dev/null
code=$("$work/$a/altana" messages 2>/dev/null | grep -oE '^ *[A-Z0-9]{8} *$' | tail -n 1 | xargs)
expect "the code of the message is accepted" '{"status":"OK"}' "$(api user/session/elevation --request PUT --data "{\"otc\":\"$code\"}")"
expect "a change of the account needs the second factor too" '{"status":"KO","data":{"elevation":false,"first_factor":false,"second_factor":true}}' \
  "$(api secondfactor/totp/register --request PUT --data '{"algorithm":"SHA1","length":6,"period":30}')"
# A code works once: this one is later than the last one.
while [ "$(($(date +%s) / 30))" -lt "$used" ]; do sleep 1; done
expect "the second factor is accepted" 200 "$(second_factor 1)"
changed="Changed-$password"
api change-password --request POST \
  --data "{\"username\":\"tester\",\"old_password\":\"$password\",\"new_password\":\"$changed\"}" >/dev/null
password=$changed visitor=7
expect "with both factors, the user can change the password" 200 "$(first_factor "$password")"
expect "only the administrator gives a new password" 404 \
  "$(visit /auth/api/reset-password/identity/start --header 'Content-Type: application/json' --data '{"username":"tester"}')"

# The codes of all addresses count together: the test network of Traefik has several.
visitor=8
first_factor "$password" >/dev/null
cookie="authelia_session=$(session_cookie)"
# wrong_codes <path>: the answers to 40 wrong codes, from 5 addresses at the same time. Each request writes the host and
# the headers in another way.
wrong_codes() {
  # shellcheck disable=SC2016 # The variables belong to the inner shell.
  for _ in {1..5}; do
    docker run --rm --network "$public" --entrypoint bash "$CHROMIUM_IMAGE" -c '
      for i in {1..8}; do
        curl --silent --insecure --output /dev/null --write-out "%{http_code}\n" --resolve "$0:443:$1" --cookie "$2" \
          --header "Host: $0:$((RANDOM + i))" --header "X-Altana-Codes: $RANDOM" \
          --header "Content-Type: application/json" --data "{\"token\":\"000000\"}" "https://$0$3"
      done' "$host" "$traefik_address" "$cookie" "$1" &
  done | sort -u | xargs
}
expect "wrong codes are limited for all addresses together" "403 429" "$(wrong_codes /auth/api/secondfactor/totp)"
# One more try is allowed every 12 seconds.
expect "another spelling of the address changes nothing" 429 "$(wrong_codes /auth/api/secondfactor/%74otp | grep -o 429)"

smtp=$(compose "$a" run --rm --no-deps --no-TTY --env SMTP_ADDRESS=submission://mail.example.test:587 \
  --env SMTP_USERNAME=altana --env 'SMTP_SENDER=Altana <altana@example.test>' authelia authelia config validate 2>/dev/null)
expect "messages can be sent by e-mail" "Configuration parsed and loaded successfully without errors." "$(xargs <<<"$smtp")"

# Secrets
expect "the secrets are private" 700 "$(stat --format %a "$work/$a/secrets")"
before=$(sha256sum "$work/$a"/secrets/*)
"$work/$a/altana" init
expect "existing secrets are kept" "$before" "$(sha256sum "$work/$a"/secrets/*)"
expect "the password is stored as a hash only" "1 0" \
  "$(compose "$a" exec --no-TTY authelia sh -c 'cat /data/users.yaml' >"$work/users"; grep -c 'argon2id' "$work/users") $(grep -cF "$password" "$work/users")"
expect "no secret is in the settings of the containers" 0 \
  "$(docker inspect "$a-authelia-1" "$a-gateway-1" | grep -cFf <(cat "$work/$a/secrets/session" "$work/$a/secrets/storage"))"

"$work/$a/altana" user tester new@example.test >"$work/$a/user" 2>/dev/null
new_password_works() { [ "$(visitor=$RANDOM first_factor "$(password_of "$a")")" = 200 ]; }
expect "the user can get a new password" yes "$(wait_for "the new password" new_password_works && echo yes)"
visitor=6
expect "the old one is refused" 401 "$(first_factor "$password")"

finish
