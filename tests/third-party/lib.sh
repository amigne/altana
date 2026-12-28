#!/usr/bin/env bash
# Shared by the tests that use Docker directly. Each test names its Docker objects after its own process, and removes them.
set -euo pipefail

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
# shellcheck disable=SC2034 # Used by the tests.
root=$(cd "$here/../.." && pwd)
# shellcheck source=tests/third-party/images.env
source "$here/images.env"
export AUTHELIA_IMAGE CHROMIUM_IMAGE SQUID_IMAGE TRAEFIK_IMAGE

prefix="altana-test-$$"
work=$(mktemp -d)
chmod 755 "$work"
failures=0
host_pids=()

cleanup() {
  local ids
  [ ${#host_pids[@]} -eq 0 ] || kill "${host_pids[@]}" 2>/dev/null || true
  ids=$(docker ps --all --quiet --filter "name=^$prefix-")
  # shellcheck disable=SC2086 # One word per identifier.
  [ -z "$ids" ] || docker rm --force --volumes $ids >/dev/null
  ids=$(docker network ls --quiet --filter "name=^$prefix-")
  # shellcheck disable=SC2086
  [ -z "$ids" ] || docker network rm $ids >/dev/null
  ids=$(docker volume ls --quiet --filter "name=^$prefix-")
  # shellcheck disable=SC2086
  [ -z "$ids" ] || docker volume rm $ids >/dev/null
  ids=$(docker images --format '{{.Repository}}' --filter "reference=$prefix-*")
  # shellcheck disable=SC2086
  [ -z "$ids" ] || docker image rm $ids >/dev/null
  # Containers may have written files under other users.
  docker run --rm --network none --user 0 --volume "$work:/work" --entrypoint find "$CHROMIUM_IMAGE" \
    /work -mindepth 1 -delete
  rmdir "$work"
}
trap cleanup EXIT

# expect <description> <expected> <actual>
expect() {
  if [ "$2" = "$3" ]; then
    printf 'ok    %s\n' "$1"
  else
    printf 'FAIL  %s: expected "%s", got "%s"\n' "$1" "$2" "$3"
    failures=$((failures + 1))
  fi
}

# wait_for <description> <command...>
wait_for() {
  local description=$1 i
  shift
  for ((i = 0; i < 120; i++)); do
    if "$@" >/dev/null 2>&1; then return; fi
    sleep 0.5
  done
  echo "Timed out: $description" >&2
  return 1
}

# Succeeds if IPv6 can be tested. CI must always be able to; a development machine may not.
has_ipv6() {
  if [ -e /proc/net/if_inet6 ]; then return 0; fi
  if [ -n "${CI:-}" ]; then
    echo "IPv6 is not available in CI" >&2
    failures=$((failures + 1))
  fi
  echo "NOT TESTED: IPv6, which this kernel does not support. CI tests it."
  return 1
}

address_of() {
  docker inspect "$1" --format '{{range .NetworkSettings.Networks}}{{.IPAddress}} {{end}}' | cut -d' ' -f1
}

finish() {
  [ "$failures" -eq 0 ] || { echo "$failures failure(s)"; exit 1; }
}
