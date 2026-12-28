#!/usr/bin/env bash
# The checks that scripts/check.sh runs. They take their target as an argument, so that tests/checks can prove that
# each of them detects a failure. Run from the root of the repository.

YAMLLINT_VERSION=1.38.0
RUFF_VERSION=0.17.8
MARKDOWNLINT_VERSION=0.25.0
ACTIONLINT_VERSION=v1.7.12
GITLEAKS_VERSION=v8.30.1
GOLANGCI_LINT_VERSION=v2.16.0
GOVULNCHECK_VERSION=v1.11.0
SHELLCHECK_IMAGE=koalaman/shellcheck:v0.12.0@sha256:58f379f5dc85dd049c9795f66706745f7cf9c8638f5149f4a5b87c0d42de4149
HADOLINT_IMAGE=hadolint/hadolint:v2.17.0@sha256:fcfb13bca1f605f3eb57d6afe57feb3451d1d4cbdfee1d3bdeeb3e7275b0f569
TRIVY_IMAGE=aquasec/trivy:0.77.0@sha256:6c905f47039ccead7e05e9c452b9a880e02d5a410d7eb6b70fa71fd9f7f54a36
export TRIVY_IMAGE

root=$(git -C "$(dirname "${BASH_SOURCE[0]}")" rev-parse --show-toplevel)

prepare_python() {
  [ -x "$root/.venv/bin/pip" ] || python3 -m venv "$root/.venv"
  "$root/.venv/bin/pip" install --quiet --disable-pip-version-check \
    "yamllint==$YAMLLINT_VERSION" "ruff==$RUFF_VERSION"
}

# list_files <directory> <pattern...>: the files Git knows or would add, each followed by a null character.
list_files() {
  git -C "$1" ls-files -z --cached --others --exclude-standard -- "${@:2}"
}

check_version() {
  # SemVer 2.0.0, limited to the pre-release suffix this project uses.
  if ! grep -Eqx '(0|[1-9][0-9]*)(\.(0|[1-9][0-9]*)){2}(-dev)?' "$1/VERSION"; then
    echo "VERSION does not hold X.Y.Z or X.Y.Z-dev" >&2
    return 1
  fi
}

# check_binaries <directory>: only the pictures of the documentation are not text.
check_binaries() (
  cd "$1" || exit
  comm -23 <(git ls-files | sort) <(git grep --cached -I -l '' | sort) | sed -E '/^docs\/users\/images\/[a-z-]+\.png$/d' |
    while IFS= read -r file; do
      # Git does not find text in an empty file either.
      if [ -s "$file" ]; then
        echo "Not a text file: $file" >&2
        exit 1
      fi
    done
)

# check_acceptance <directory>: every scenario of section 13 of the requirements has a test, and that test exists.
check_acceptance() {
  python3 "$root/scripts/acceptance.py" "$1"
}

# check_documentation <directory>: links lead somewhere, and both languages have the same pages.
check_documentation() {
  python3 "$root/scripts/documentation.py" "$1"
}

# The wiki pages can be written, and every link between them leads to a page.
check_wiki() (
  pages=$(mktemp -d)
  trap 'rm -rf "$pages"' EXIT
  python3 "$root/scripts/wiki.py" "$pages"
  grep -hoP '\]\(\K(?![a-z]+:|#)[^)#]+' "$pages"/*.md | sort -u >"$pages/links"
  while IFS= read -r link; do
    if [ ! -f "$pages/$link" ] && [ ! -f "$pages/$link.md" ]; then
      echo "$link does not exist in the wiki" >&2
      exit 1
    fi
  done <"$pages/links"
)

# Installed first: npx does not support that two checks install the same package at once.
prepare_markdown() {
  npx --yes --package "markdownlint-cli2@$MARKDOWNLINT_VERSION" -- true
}

check_markdown() {
  (cd "$1" && npx --yes "markdownlint-cli2@$MARKDOWNLINT_VERSION")
}

check_yaml() {
  (cd "$1" && list_files . '*.yml' '*.yaml' | xargs -0 "$root/.venv/bin/yamllint" --strict)
}

check_python() {
  (cd "$1" && "$root/.venv/bin/ruff" check && "$root/.venv/bin/ruff" format --check)
}

# A program is recognised by its first line, because some have no extension.
check_shell() {
  list_files "$1" '*' | (cd "$1" && xargs -0 awk 'FNR == 1 && /^#!.*[\/ ](ba|da)?sh( |$)/ { printf "%s%c", FILENAME, 0 } { nextfile }') |
    xargs -0 docker run --rm --volume "$1:/mnt:ro" --workdir /mnt "$SHELLCHECK_IMAGE" --external-sources
}

check_workflows() {
  (cd "$1" && go run "github.com/rhysd/actionlint/cmd/actionlint@$ACTIONLINT_VERSION")
}

check_secrets() {
  (cd "$1" && go run "github.com/zricethezav/gitleaks/v8@$GITLEAKS_VERSION" git --no-banner --redact .)
}

# trivy <docker options...> -- <arguments...>. Several scans may run at once: they share the database of
# vulnerabilities, which prepare_trivy downloads first, but not the cache of results.
trivy() {
  local options=()
  while [ "$1" != -- ]; do
    options+=("$1")
    shift
  done
  # Behind a proxy that inspects TLS, Trivy needs the local certificate bundle.
  if [ -n "${SSL_CERT_FILE:-}" ]; then
    options+=(--volume "$SSL_CERT_FILE:/ca.crt:ro" --env SSL_CERT_FILE=/ca.crt)
  fi
  docker run --rm "${options[@]}" --volume altana-trivy-cache:/root/.cache "$TRIVY_IMAGE" "${@:2}"
}

prepare_trivy() {
  # A registry sometimes announces a database a few minutes before it can provide it.
  local try
  for try in {1..10}; do
    if trivy -- image --quiet --download-db-only; then return; fi
    echo "Attempt $try to download the database of vulnerabilities failed" >&2
    sleep 20
  done
  return 1
}

check_configuration() {
  trivy --volume "$1:/src:ro" -- filesystem --no-progress --cache-backend memory --skip-db-update \
    --scanners vuln,misconfig,secret --include-dev-deps --severity MEDIUM,HIGH,CRITICAL --exit-code 1 \
    --skip-dirs .venv --skip-dirs '**/node_modules' /src
}

check_go_tests() {
  (cd "$1" && go test -race -count=1 ./...)
}

check_go_lint() {
  (cd "$1" && go run "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$GOLANGCI_LINT_VERSION" run \
    --config "$root/.golangci.yaml" --allow-parallel-runners)
}

check_go_vulnerabilities() {
  if [ -z "${CI:-}" ] && ! curl --silent --fail --max-time 10 --output /dev/null https://vuln.go.dev/index/db.json; then
    echo "NOT TESTED: vuln.go.dev is not reachable from here. CI tests it."
    return
  fi
  (cd "$1" && go run "golang.org/x/vuln/cmd/govulncheck@$GOVULNCHECK_VERSION" ./...)
}

check_dockerfiles() {
  list_files "$1" '*Dockerfile' |
    xargs -0 docker run --rm --volume "$1:/mnt:ro" --workdir /mnt "$HADOLINT_IMAGE" hadolint
}

# build_image <directory> <tag>
build_image() {
  local options=()
  if [ -n "${SSL_CERT_FILE:-}" ]; then
    options+=(--secret "id=ca_certificates,src=$SSL_CERT_FILE")
  fi
  docker build --quiet "${options[@]}" --tag "$2" "$1"
}

# check_image <image> [exceptions file]
check_image() {
  "$root/.venv/bin/python" "$root/scripts/image_scan.py" "$@"
}

prepare_npm() {
  (cd "$1" && npm ci --no-fund --no-audit)
}

# check_javascript <directory>: with the linter and the rules of the end-to-end tests.
check_javascript() {
  (cd "$1" && "$root/tests/e2e/node_modules/.bin/eslint" --config "$root/tests/e2e/eslint.config.js" --max-warnings 0 .)
}

check_npm_vulnerabilities() {
  (cd "$1" && npm audit --audit-level=moderate)
}
