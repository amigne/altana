#!/usr/bin/env bash
# Runs every check required before a merge. CI runs this same script.
set -euo pipefail

MARKDOWNLINT_VERSION=0.25.0
YAMLLINT_VERSION=1.38.0
RUFF_VERSION=0.17.8
ACTIONLINT_VERSION=v1.7.12
GITLEAKS_VERSION=v8.30.1
SHELLCHECK_IMAGE=koalaman/shellcheck:v0.12.0@sha256:58f379f5dc85dd049c9795f66706745f7cf9c8638f5149f4a5b87c0d42de4149
TRIVY_IMAGE=aquasec/trivy:0.77.0@sha256:6c905f47039ccead7e05e9c452b9a880e02d5a410d7eb6b70fa71fd9f7f54a36

root=$(git -C "$(dirname "$0")" rev-parse --show-toplevel)
cd "$root"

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

check_version() {
  # SemVer 2.0.0, limited to the pre-release suffix this project uses.
  if ! grep -Eqx '(0|[1-9][0-9]*)(\.(0|[1-9][0-9]*)){2}(-dev)?' VERSION; then
    echo "VERSION does not hold X.Y.Z or X.Y.Z-dev" >&2
    return 1
  fi
}

check_yaml() {
  git ls-files -z --cached --others --exclude-standard -- '*.yml' '*.yaml' |
    xargs -0 .venv/bin/yamllint --strict
}

check_python() {
  .venv/bin/ruff check && .venv/bin/ruff format --check
}

check_shell() {
  git ls-files -z --cached --others --exclude-standard -- '*.sh' |
    xargs -0 docker run --rm --volume "$root:/mnt:ro" --workdir /mnt "$SHELLCHECK_IMAGE" --external-sources
}

check_trivy() {
  local options=()
  # Behind a proxy that inspects TLS, Trivy needs the local certificate bundle.
  if [ -n "${SSL_CERT_FILE:-}" ]; then
    options+=(--volume "$SSL_CERT_FILE:/ca.crt:ro" --env SSL_CERT_FILE=/ca.crt)
  fi
  docker run --rm "${options[@]}" --volume "$root:/src:ro" --volume altana-trivy-cache:/root/.cache \
    "$TRIVY_IMAGE" filesystem --no-progress --scanners vuln,misconfig,secret \
    --severity MEDIUM,HIGH,CRITICAL --exit-code 1 --skip-dirs .venv /src
}

[ -x .venv/bin/pip ] || python3 -m venv .venv
.venv/bin/pip install --quiet --disable-pip-version-check "yamllint==$YAMLLINT_VERSION" "ruff==$RUFF_VERSION"

check "Version" check_version
check "Markdown" npx --yes "markdownlint-cli2@$MARKDOWNLINT_VERSION"
check "YAML" check_yaml
check "Python" check_python
check "Shell scripts" check_shell
check "GitHub Actions workflows" go run "github.com/rhysd/actionlint/cmd/actionlint@$ACTIONLINT_VERSION"
check "Secrets in Git history" go run "github.com/zricethezav/gitleaks/v8@$GITLEAKS_VERSION" git --no-banner --redact .
check "Dependencies and configuration" check_trivy
for test in authelia egress network sandbox upload; do
  check "Third-party behaviour: $test" "tests/third-party/$test.sh"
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
