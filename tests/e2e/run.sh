#!/usr/bin/env bash
# Starts an instance behind a test Traefik, runs the browser tests, and removes everything. Arguments go to Playwright.
# shellcheck source=tests/stack/lib.sh
source "$(dirname "$0")/../stack/lib.sh"
cd "$root/tests/e2e"

export E2E_HOST="e2e-$$.example.test"
start_traefik
export E2E_ADDRESS=$traefik_address
start_instance "$prefix-e2e" "$E2E_HOST"
wait_for "the route" is_routed "$E2E_HOST"

# The host is on this machine, even if the environment names a proxy.
export NO_PROXY="${NO_PROXY:+$NO_PROXY,}$E2E_HOST" no_proxy="${no_proxy:+$no_proxy,}$E2E_HOST"
if [ -n "${CI:-}" ]; then npx playwright install --with-deps chromium; fi
if ! npx playwright test "$@"; then
  compose "$prefix-e2e" logs --no-color
  exit 1
fi
