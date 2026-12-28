#!/usr/bin/env bash
# Takes the pictures of the tutorial again, in docs/users/images. To do when the interface changes.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
mkdir -p "$root/docs/users/images"
E2E_ILLUSTRATIONS=1 "$root/tests/e2e/run.sh"
