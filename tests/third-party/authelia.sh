#!/usr/bin/env bash
# ADR 0001: Authelia is served under a path of the application's host name, and its cookie is limited to that host.
# shellcheck source=tests/third-party/lib.sh
source "$(dirname "$0")/lib.sh"

host=altana.example.test
sibling=other.example.test
password=$(openssl rand -hex 16)
hash=$(docker run --rm --network none "$AUTHELIA_IMAGE" authelia crypto hash generate argon2 \
  --iterations 1 --memory 8192 --parallelism 1 --password "$password" | sed -n 's/^Digest: //p')

mkdir "$work/authelia" "$work/traefik"
cat >"$work/authelia/configuration.yml" <<EOF
server:
  address: 'tcp://:9091/auth'
  # Authelia would otherwise write to its image, which is read-only.
  disable_healthcheck: true
log:
  level: info
session:
  secret: '$(openssl rand -hex 32)'
  cookies:
    - domain: '$host'
      authelia_url: 'https://$host/auth'
identity_validation:
  reset_password:
    jwt_secret: '$(openssl rand -hex 32)'
storage:
  encryption_key: '$(openssl rand -hex 32)'
  local:
    path: /config/db.sqlite3
authentication_backend:
  file:
    path: /config/users.yml
notifier:
  filesystem:
    filename: /config/notification.txt
ntp:
  disable_startup_check: true
access_control:
  default_policy: one_factor
EOF
cat >"$work/authelia/users.yml" <<EOF
users:
  tester:
    displayname: Tester
    password: '$hash'
    email: tester@example.test
EOF
cat >"$work/traefik/dynamic.yml" <<EOF
http:
  middlewares:
    authelia:
      forwardAuth:
        address: http://authelia:9091/auth/api/authz/forward-auth
        authResponseHeaders: [Remote-User]
  services:
    authelia: {loadBalancer: {servers: [{url: 'http://authelia:9091'}]}}
    app: {loadBalancer: {servers: [{url: 'http://app'}]}}
  routers:
    authelia: {rule: 'Host(\`$host\`) && PathPrefix(\`/auth\`)', service: authelia, tls: {}}
    app: {rule: 'Host(\`$host\`)', service: app, middlewares: [authelia], tls: {}}
    sibling: {rule: 'Host(\`$sibling\`)', service: app, tls: {}}
EOF
chmod -R a+rX "$work"
chmod 777 "$work/authelia"

docker network create "$prefix-net" >/dev/null
docker run --detach --name "$prefix-authelia" --network "$prefix-net" --network-alias authelia \
  --user 1000:1000 --cap-drop ALL --security-opt no-new-privileges --read-only \
  --volume "$work/authelia:/config" "$AUTHELIA_IMAGE" >/dev/null
docker run --detach --name "$prefix-app" --network "$prefix-net" --network-alias app \
  --volume "$here/web.py:/web.py:ro" --entrypoint python3 "$CHROMIUM_IMAGE" /web.py 80 >/dev/null
docker run --detach --name "$prefix-traefik" --network "$prefix-net" --volume "$work/traefik:/dynamic:ro" \
  "$TRAEFIK_IMAGE" --providers.file.directory=/dynamic --entrypoints.websecure.address=:443 >/dev/null
address=$(address_of "$prefix-traefik")

# Traefik answers with its own self-signed certificate.
request() {
  curl --silent --insecure --noproxy '*' --max-time 20 --cookie "$work/cookies" --cookie-jar "$work/cookies" \
    --resolve "$host:443:$address" --resolve "$sibling:443:$address" "$@"
}
status() { request --output /dev/null --write-out '%{http_code}' "$@"; }
ready() { [ "$(status "https://$host/auth/api/health")" = 200 ]; }
if ! wait_for "Authelia" ready; then docker logs "$prefix-authelia"; exit 1; fi

expect "the application redirects to the portal" "302 https://$host/auth/?rd=https%3A%2F%2F$host%2F&rm=GET" \
  "$(request --output /dev/null --write-out '%{http_code} %{redirect_url}' --header 'Accept: text/html' "https://$host/")"
expect "a WebSocket is refused before login" 401 "$(status --http1.1 --header 'Connection: Upgrade' \
  --header 'Upgrade: websocket' --header 'Sec-WebSocket-Version: 13' --header 'Sec-WebSocket-Key: AAAAAAAAAAAAAAAAAAAAAA==' \
  --header 'Accept: */*' --header 'X-Requested-With: XMLHttpRequest' "https://$host/")"
request "https://$host/auth/" >"$work/portal.html"
expect "the portal knows its path" yes "$(grep -qF "<base href=\"https://$host/auth/\"" "$work/portal.html" && echo yes)"
script=$(grep -o 'src="[^"]*\.js"' "$work/portal.html" | head -n 1 | cut -d'"' -f2)
expect "the portal's script is served under its path" 200 "$(status "https://$host/auth/${script#./}")"

login="{\"username\":\"tester\",\"password\":\"$password\",\"keepMeLoggedIn\":false}"
expect "the login succeeds" 200 "$(status --dump-header "$work/headers" --header 'Content-Type: application/json' \
  --data "$login" "https://$host/auth/api/firstfactor")"
cookie=$(tr -d '\r' <"$work/headers" | grep -i '^set-cookie: authelia_session=' | tail -n 1)
expect "the cookie is limited to the host" yes "$(grep -qi "; domain=$host\(;\|$\)" <<<"$cookie" && echo yes)"
for attribute in HttpOnly Secure SameSite=Lax; do
  expect "the cookie has $attribute" yes "$(grep -qi "; $attribute\(;\|$\)" <<<"$cookie" && echo yes)"
done
expect "the application is reachable after login" 200 "$(status "https://$host/")"

sent_to() { request --verbose --output /dev/null "https://$1/" 2>&1 | grep -ci '^> cookie: .*authelia_session=' || true; }
expect "the cookie is sent to the application" 1 "$(sent_to "$host")"
expect "the cookie is not sent to another host of the domain" 0 "$(sent_to "$sibling")"

finish
