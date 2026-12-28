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
key_hash() {
  openssl x509 -in "$1" -pubkey -noout | openssl pkey -pubin -outform der | openssl dgst -sha256 -binary | openssl base64
}
E2E_KEY_HASH=$(key_hash "$work/traefik/tls.crt")
export E2E_KEY_HASH
# Files are kept for seconds instead of hours.
export E2E_RETENTION=25
settings=(
  "DOWNLOAD_RETENTION_SECONDS=$E2E_RETENTION" "UPLOAD_RETENTION_SECONDS=$E2E_RETENTION"
  DOWNLOAD_INCOMPLETE_RETENTION_SECONDS=15 DOWNLOAD_CLEANUP_INTERVAL_SECONDS=1 DOWNLOAD_TRANSFER_GRACE_SECONDS=8
  DOWNLOAD_MAX_FILE_SIZE=250m UPLOAD_MAX_FILE_SIZE=1m STORAGE_MIN_FREE_SPACE=100m PROFILE_MAX_SIZE=500m
  STREAM_FRAMERATE=24 STREAM_BITRATE=6000 STREAM_AUDIO_BITRATE=96000
)
# The pictures of the documentation show the default settings.
[ -z "${E2E_ILLUSTRATIONS:-}" ] || settings=()
start_instance "$instance" "$E2E_HOST" "${settings[@]}"
start_site "$instance"
E2E_SITE_KEY_HASH=$(key_hash "$work/site.crt")
export E2E_SITE_KEY_HASH
E2E_PASSWORD=$(password_of "$instance")
export E2E_PASSWORD
wait_for "the route" is_routed "$E2E_HOST"

# Chrome and Edge are tested in CI, where both are installed.
export E2E_CHANNELS=${E2E_CHANNELS:-}
if [ -n "${CI:-}" ]; then
  npx playwright install --with-deps chromium
  sudo apt-get install --yes --no-install-recommends openbox pulseaudio xvfb >/dev/null
  E2E_CHANNELS="chrome msedge"
fi
# The official Firefox is tested: Playwright only has its own version.
E2E_FIREFOX=${E2E_FIREFOX:-$(command -v firefox)} || {
  echo "Install Firefox, or give its path in E2E_FIREFOX" >&2
  exit 1
}
export E2E_FIREFOX
# Firefox plays nothing without a sound card. This one is silent.
export PULSE_SERVER="unix:$work/pulse"
pulseaudio --daemonize=no --exit-idle-time=-1 --use-pid-file=no -n --load=module-null-sink \
  --load="module-native-protocol-unix socket=$work/pulse auth-anonymous=1" >"$work/pulse.log" 2>&1 &
host_pids+=($!)

# The host is on this machine, even if the environment names a proxy.
export NO_PROXY="${NO_PROXY:+$NO_PROXY,}$E2E_HOST" no_proxy="${no_proxy:+$no_proxy,}$E2E_HOST"
# Like on a real desktop, a window manager answers when Firefox asks for the full screen: Firefox waits for it.
# shellcheck disable=SC2016 # The variable belongs to the inner shell.
if ! xvfb-run --auto-servernum --server-args="-screen 0 1920x1200x24" \
  bash -c 'openbox & npx playwright test "$@"; code=$?; kill %1; exit $code' bash "$@"; then
  compose "$instance" logs --no-color
  exit 1
fi
