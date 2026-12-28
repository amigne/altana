#!/usr/bin/env bash
# Starts an instance behind a test Traefik, runs the browser tests, and removes everything. Arguments go to Playwright.
# shellcheck source=tests/stack/lib.sh
source "$(dirname "$0")/../stack/lib.sh"
cd "$root/tests/e2e"

instance="$prefix-e2e"
export E2E_INSTANCE=$instance E2E_DIRECTORY="$work/$instance"
export E2E_HOST="e2e-$$.example.test"
start_traefik
export E2E_ADDRESS=$traefik_address
# WebAuthn needs a certificate that the browser accepts. The browser is told to accept this public key.
E2E_KEY_HASH=$(openssl x509 -in "$work/traefik/tls.crt" -pubkey -noout | openssl pkey -pubin -outform der |
  openssl dgst -sha256 -binary | openssl base64)
export E2E_KEY_HASH
start_instance "$instance" "$E2E_HOST"
start_site "$instance"
E2E_PASSWORD=$(password_of "$instance")
export E2E_PASSWORD
wait_for "the route" is_routed "$E2E_HOST"

# The host is on this machine, even if the environment names a proxy.
export NO_PROXY="${NO_PROXY:+$NO_PROXY,}$E2E_HOST" no_proxy="${no_proxy:+$no_proxy,}$E2E_HOST"
if [ -n "${CI:-}" ]; then npx playwright install --with-deps chromium; fi
if ! npx playwright test "$@"; then
  compose "$instance" logs --no-color
  exit 1
fi
