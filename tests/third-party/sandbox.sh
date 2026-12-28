#!/usr/bin/env bash
# ADR 0002: Chromium runs with its sandbox, without root, capabilities or privilege escalation.
# shellcheck source=tests/third-party/lib.sh
source "$(dirname "$0")/lib.sh"

# start <name> <docker options...>: runs Chromium headless on a blank page.
start() {
  local name=$1
  shift
  docker run --detach --name "$prefix-$name" --network none --user 1000:1000 --cap-drop ALL \
    --security-opt no-new-privileges --shm-size 256m --env HOME=/tmp/home "$@" \
    --entrypoint /usr/lib/chromium/chromium "$CHROMIUM_IMAGE" \
    --headless --disable-gpu --user-data-dir=/tmp/profile --remote-debugging-port=9222 about:blank >/dev/null
}

start default
start sandbox --security-opt "seccomp=$root/src/chromium/seccomp.json"

wait_for "Chromium to stop" test "$(docker wait "$prefix-default")" -ge 0
expect "Docker's default seccomp profile prevents the sandbox" yes \
  "$(grep -q 'No usable sandbox' <<<"$(docker logs "$prefix-default" 2>&1)" && echo yes)"

renderers() { docker exec "$prefix-sandbox" pgrep --full -- '--type=renderer'; }
if ! wait_for "a renderer" renderers; then docker logs "$prefix-sandbox"; exit 1; fi

pid=$(renderers | head -n 1)
status=$(docker exec "$prefix-sandbox" cat "/proc/$pid/status")
field() { awk -v name="$1:" '$1 == name { $1 = ""; print substr($0, 2) }' <<<"$status"; }
expect "the renderer is in its own PID namespace" yes "$([ "$(field NSpid | wc -w)" -ge 2 ] && echo yes)"
expect "the renderer has its own seccomp filter" yes "$([ "$(field Seccomp_filters)" -ge 2 ] && echo yes)"
expect "the renderer has no capability" 0000000000000000 "$(field CapEff)"
expect "privilege escalation is disabled" 1 "$(field NoNewPrivs)"
expect "no process disables the sandbox" 0 \
  "$(docker exec "$prefix-sandbox" bash -c 'cat /proc/[0-9]*/cmdline | tr "\0" "\n" | grep -cx "[-]-no-sandbox" || true')"

# What the profile adds to Docker's default must stay limited to what the sandbox needs.
run_unshare() {
  docker run --rm --network none --user 1000:1000 --cap-drop ALL --security-opt no-new-privileges \
    --security-opt "seccomp=$root/src/chromium/seccomp.json" --entrypoint unshare "$CHROMIUM_IMAGE" "$@" true \
    >/dev/null 2>&1 && echo allowed || echo refused
}
expect "a user namespace is allowed" allowed "$(run_unshare --user)"
expect "a mount namespace is refused" refused "$(run_unshare --user --mount)"
expect "a UTS namespace is refused" refused "$(run_unshare --user --uts)"
expect "an IPC namespace is refused" refused "$(run_unshare --user --ipc)"
expect "a cgroup namespace is refused" refused "$(run_unshare --user --cgroup)"

finish
