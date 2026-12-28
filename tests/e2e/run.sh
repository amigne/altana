#!/usr/bin/env bash
# Starts the end-to-end stack, runs the tests, and removes the stack. Arguments go to Playwright.
set -euo pipefail
cd "$(dirname "$0")"

export E2E_PROJECT="altana-e2e-$$" E2E_HOST=altana.example.test E2E_GATEWAY_IMAGE=${E2E_GATEWAY_IMAGE:-altana-gateway:check}
# The host is on this machine, even if the environment names a proxy.
export NO_PROXY="${NO_PROXY:+$NO_PROXY,}$E2E_HOST" no_proxy="${no_proxy:+$no_proxy,}$E2E_HOST"
cleanup() {
  local code=$?
  [ "$code" -eq 0 ] || docker compose logs --no-color
  docker compose down --volumes --remove-orphans >/dev/null 2>&1
}
trap cleanup EXIT

if [ -n "${CI:-}" ]; then npx playwright install --with-deps chromium; fi
docker compose up --detach --wait --quiet-pull
E2E_ADDRESS=$(docker inspect "$(docker compose ps --quiet traefik)" \
  --format '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}')
export E2E_ADDRESS
# Traefik learns about the containers a moment after they start.
for _ in {1..60}; do
  code=$(curl --silent --insecure --noproxy '*' --resolve "$E2E_HOST:443:$E2E_ADDRESS" --output /dev/null \
    --write-out '%{http_code}' "https://$E2E_HOST/healthz" || true)
  [ "$code" != 204 ] || break
  sleep 0.5
done
npx playwright test "$@"
