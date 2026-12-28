#!/usr/bin/env bash
# Runs every check required before a merge. CI runs this same script.
set -euo pipefail

cd "$(dirname "$0")/.."
# shellcheck source=scripts/checks.sh
source scripts/checks.sh

logs=$(mktemp -d)
trap 'rm -rf "$logs"' EXIT
names=()
pids=()

# Starts a check in the background. The checks do not depend on each other.
check() {
  local name=$1
  shift
  "$@" >"$logs/${#names[@]}" 2>&1 &
  names+=("$name")
  pids+=("$!")
}

prepare_python
prepare_markdown
prepare_npm tests/e2e
prepare_trivy
images=(gateway authelia chromium egress)
builds=()
for image in "${images[@]}"; do
  build_image "src/$image" "altana-$image:check" &
  builds+=("$!")
done
for build in "${builds[@]}"; do wait "$build"; done

check "Version" check_version "$root"
check "Binary files" check_binaries "$root"
check "Acceptance scenarios" check_acceptance "$root"
check "Documentation" check_documentation "$root"
check "Wiki" check_wiki
check "Markdown" check_markdown "$root"
check "YAML" check_yaml "$root"
check "Python" check_python "$root"
check "Shell scripts" check_shell "$root"
check "GitHub Actions workflows" check_workflows "$root"
check "Dockerfiles" check_dockerfiles "$root"
check "Secrets in Git history" check_secrets "$root"
check "Dependencies and configuration" check_configuration "$root"
check "Gateway: tests" check_go_tests src/gateway
check "Gateway: lint and static analysis" check_go_lint src/gateway
check "Gateway: vulnerabilities" check_go_vulnerabilities src/gateway
check "Image: gateway" check_image altana-gateway:check
for image in authelia chromium egress; do
  check "Image: $image" check_image "altana-$image:check" "security/exceptions/$image.yaml"
done
check "Interface: JavaScript" check_javascript src/gateway/web
check "End-to-end tests: JavaScript" check_javascript tests/e2e
check "End-to-end tests: vulnerabilities" check_npm_vulnerabilities tests/e2e
check "Failures are detected" tests/checks/detects-failures.sh
# A browser drops its connections when a network appears on its machine, as Docker does for the other tests. The
# end-to-end tests are therefore alone with Docker.
check "End-to-end tests" flock "$logs/docker" tests/e2e/run.sh
for test in isolation login gateway maintenance; do
  check "Stack: $test" flock --shared "$logs/docker" "tests/stack/$test.sh"
done
for test in authelia egress network sandbox upload; do
  check "Third-party behaviour: $test" flock --shared "$logs/docker" "tests/third-party/$test.sh"
done

failed=()
for i in "${!names[@]}"; do
  result=passed
  if ! wait "${pids[$i]}"; then
    result=FAILED
    failed+=("${names[$i]}")
  fi
  printf '\n== %s: %s\n' "${names[$i]}" "$result"
  cat "$logs/$i"
done

if [ ${#failed[@]} -gt 0 ]; then
  printf '\nFailed:\n' >&2
  printf -- '- %s\n' "${failed[@]}" >&2
  exit 1
fi
printf '\nAll checks passed.\n'
