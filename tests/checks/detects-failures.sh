#!/usr/bin/env bash
# Proves that each check of scripts/checks.sh detects a failure: it runs them on files that are wrong on purpose.
set -euo pipefail

cd "$(dirname "$0")/../.."
# shellcheck source=scripts/checks.sh
source scripts/checks.sh

work=$(mktemp -d)
prefix="altana-checks-$$"
cleanup() {
  docker image rm --force "$prefix-vulnerable" "$prefix-empty" >/dev/null 2>&1 || true
  rm -rf "$work"
}
trap cleanup EXIT
failures=0

# detects <description> <expected text> <check> <arguments...>
detects() {
  local description=$1 expected=$2 output
  shift 2
  if output=$("$@" 2>&1); then
    printf 'FAIL  %s: the check passed\n' "$description"
  elif ! grep -qF -- "$expected" <<<"$output"; then
    printf 'FAIL  %s: "%s" is not in the output:\n%s\n' "$description" "$expected" "$output"
  else
    printf 'ok    %s\n' "$description"
    return
  fi
  failures=$((failures + 1))
}

# directory <name>: creates an empty repository. The caller then writes its files.
directory() {
  mkdir -p "$work/$1"
  git -C "$work/$1" init --quiet
  echo "$work/$1"
}

d=$(directory version)
echo 1.2 >"$d/VERSION"
detects "an invalid version" "does not hold" check_version "$d"
d=$(directory binaries)
printf 'program\0' >"$d/program"
git -C "$d" add program
detects "a compiled file" "Not a text file: program" check_binaries "$d"
d=$(directory acceptance)
mkdir "$d/docs" "$d/specs"
printf '## 13. Acceptance criteria\n| 1 | a | b |\n| 2 | a | b |\n## 14. x\n' >"$d/specs/requirements.md"
# shellcheck disable=SC2016 # These are not commands.
printf '| 1 | a | `VERSION`: "0.0.0"; `VERSION`: "missing" |\n' >"$d/docs/acceptance.md"
echo 0.0.0 >"$d/VERSION"
detects "a scenario without a test" "Scenario 2 has no test" check_acceptance "$d"
detects "a test that does not exist" 'VERSION does not contain "missing"' check_acceptance "$d"
d=$(directory documentation)
mkdir -p "$d/docs/users/fr" "$d/docs/users/en"
printf '# A\n\n[x](missing.md) [y](#b)\n' >"$d/docs/users/fr/a.md"
printf '# A\n\n## B\n' >"$d/docs/users/en/a.md"
echo '# B' >"$d/docs/users/en/b.md"
detects "a broken link" "missing.md does not exist" check_documentation "$d"
detects "a missing heading" "#b has no such heading" check_documentation "$d"
detects "a page in one language" "b.md exists in one language only" check_documentation "$d"
detects "a different translation" "a.md is not the same in both languages" check_documentation "$d"

d=$(directory markdown)
cp .markdownlint-cli2.yaml "$d/"
printf '# Title\n\n### Skipped level\n' >"$d/page.md"
detects "invalid Markdown" MD001 check_markdown "$d"

d=$(directory yaml)
printf 'a: 1\na: 2\n' >"$d/file.yaml"
detects "invalid YAML" "duplication of key" check_yaml "$d"

d=$(directory python)
echo 'import os' >"$d/script.py"
detects "a Python lint error" F401 check_python "$d"

d=$(directory shell)
# shellcheck disable=SC2016 # The variable belongs to the script that is written.
printf '#!/bin/bash\nrm $1\n' >"$d/script.sh"
detects "a shell script error" SC2086 check_shell "$d"
mv "$d/script.sh" "$d/program"
detects "an error in a shell program without extension" SC2086 check_shell "$d"

d=$(directory workflow)
mkdir -p "$d/.github/workflows"
printf 'on: push\njobs:\n  a:\n    steps: []\n' >"$d/.github/workflows/ci.yml"
detects "a workflow error" "runs-on" check_workflows "$d"

d=$(directory secrets)
# Assembled here, so that this file holds no secret.
printf 'token = "%s%s"\n' ghp_ "$(openssl rand -hex 18)" >"$d/config.toml"
git -C "$d" add .
git -C "$d" -c user.name=test -c user.email=test@example.test commit --quiet --message test
detects "a secret in the history" "leaks found: 1" check_secrets "$d"

d=$(directory configuration)
printf 'FROM alpine:3.20\nRUN echo ok\n' >"$d/Dockerfile"
detects "an image that runs as root" "Specify at least 1 USER command" check_configuration "$d"
detects "a Dockerfile lint error" DL3059 check_dockerfiles \
  "$(d=$(directory dockerfile) && printf 'FROM alpine:3.20\nRUN echo a\nRUN echo b\n' >"$d/Dockerfile" && echo "$d")"

d=$(directory go-dependency)
printf 'module example.test/a\n\ngo 1.27.5\n\nrequire golang.org/x/text v0.3.0\n' >"$d/go.mod"
detects "a vulnerable Go dependency" golang.org/x/text check_configuration "$d"
cat >"$d/main.go" <<'EOF'
package main

import (
	"fmt"

	"golang.org/x/text/language"
)

func main() {
	fmt.Println(language.ParseAcceptLanguage("fr"))
}
EOF
(cd "$d" && go mod tidy >/dev/null 2>&1)
if [ -n "${CI:-}" ] || curl --silent --fail --max-time 10 --output /dev/null https://vuln.go.dev/index/db.json; then
  detects "a vulnerable Go function" "GO-" check_go_vulnerabilities "$d"
else
  echo "NOT TESTED: govulncheck, because vuln.go.dev is not reachable from here. CI tests it."
fi

d=$(directory go)
printf 'module example.test/b\n\ngo 1.27.5\n' >"$d/go.mod"
cat >"$d/main.go" <<'EOF'
package main

import (
	"crypto/md5"
	"fmt"
	"os"
)

func main() {
	os.Remove("a")
	fmt.Println(md5.Sum(nil))
}
EOF
cat >"$d/failing_test.go" <<'EOF'
package main

import "testing"

func TestFails(t *testing.T) { t.Error("expected failure") }
EOF
detects "a failing Go test" "expected failure" check_go_tests "$d"
detects "an ignored Go error" errcheck check_go_lint "$d"
detects "a Go security error" G401 check_go_lint "$d"
cat >"$d/failing_test.go" <<'EOF'
package main

import "testing"

func TestRaces(t *testing.T) {
	n, done := 0, make(chan bool)
	go func() { n++; done <- true }()
	n++
	<-done
	_ = n
}
EOF
detects "a data race" "DATA RACE" check_go_tests "$d"

# An old Alpine has known vulnerabilities with a fix.
echo 'FROM alpine:3.18.0' | docker build --quiet --tag "$prefix-vulnerable" - >/dev/null
detects "a vulnerable image" "not listed, fixed in" check_image "$prefix-vulnerable"
printf 'FROM scratch\nCOPY VERSION /\n' | docker build --quiet --tag "$prefix-empty" --file - . >/dev/null
detects "an image whose packages are unknown" "found no package" check_image "$prefix-empty"

# exceptions <expiry date> <reason> [other lines]: an exceptions file for every finding of the vulnerable image.
findings=$(check_image "$prefix-vulnerable" 2>&1 | grep -o '^- CVE-[0-9-]*' | cut -c3- | sort -u | paste --serial --delimiters=, || true)
exceptions() {
  printf 'exceptions:\n  - reason: "%s"\n    expires: %s\n    vulnerabilities: [%s]\n%s' "$2" "$1" "$findings" "${3:-}" \
    >"$work/exceptions.yaml"
  echo "$work/exceptions.yaml"
}
soon=$(date --utc --date '+30 days' +%F)
waiting=$'    waiting_for_image: true\n'
detects "an exception although a fix exists" "a fixed version exists" \
  check_image "$prefix-vulnerable" "$(exceptions "$soon" test)"
detects "an expired exception" "expired on" \
  check_image "$prefix-vulnerable" "$(exceptions "$(date --utc --date yesterday +%F)" test "$waiting")"
detects "an exception without a reason" "no reason" check_image "$prefix-vulnerable" "$(exceptions "$soon" "" "$waiting")"
detects "an exception that expires too late" "more than 90 days" \
  check_image "$prefix-vulnerable" "$(exceptions "$(date --utc --date '+1 year' +%F)" test "$waiting")"
if ! output=$(check_image "$prefix-vulnerable" "$(exceptions "$soon" test "$waiting")" 2>&1); then
  printf 'FAIL  valid exceptions are refused:\n%s\n' "$output"
  failures=$((failures + 1))
fi

d=$(directory npm)
echo 'undefinedFunction();' >"$d/a.js"
detects "a JavaScript lint error" no-undef check_javascript "$d"
d=$(directory npm-dependency)
echo '{"name": "a", "version": "1.0.0", "dependencies": {"minimist": "0.0.8"}}' >"$d/package.json"
(cd "$d" && npm install --package-lock-only --no-fund --no-audit >/dev/null)
detects "a vulnerable npm package" minimist check_npm_vulnerabilities "$d"

[ "$failures" -eq 0 ] || { echo "$failures failure(s)"; exit 1; }
