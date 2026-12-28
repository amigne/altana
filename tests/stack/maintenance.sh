#!/usr/bin/env bash
# Installation, update, backup, restore and removal, as an administrator does them, with nothing changed elsewhere.
# shellcheck source=tests/stack/lib.sh
source "$(dirname "$0")/lib.sh"

a="$prefix-m" host="m-$$.example.test"
start_traefik
mkdir "$work/server"
cp -R "$root/src" "$root/VERSION" "$work/server/"
rm -rf "$work/server/src/.env" "$work/server/src/secrets" "$work/server/src/backups"
ln -s server/src "$work/$a"
cd "$work/server/src"

# altana <arguments...>: the last line that the command prints, and its result.
altana() {
  local code=0
  ./altana "$@" >"$work/output" 2>&1 || code=$?
  printf '%s, %s\n' "$code" "$(tail -n 1 "$work/output")"
}
# succeeds <description> <arguments...>, fails <description> <text> <arguments...>
succeeds() {
  local result
  result=$(altana "${@:2}" </dev/null)
  expect "$1" 0 "${result%%,*}"
  [ "${result%%,*}" = 0 ] || cat "$work/output"
}
fails() {
  local result
  result=$(altana "${@:3}" </dev/null)
  expect "$1" "1, yes" "${result%%,*}, $(if grep --quiet --fixed-strings "$2" "$work/output"; then echo yes; else cat "$work/output"; fi)"
}
settings() {
  cat .env.example
  printf '%s\n' "ALTANA_INSTANCE=$a" "TRAEFIK_NETWORK=$public" "$@"
}
objects() {
  docker ps --all --format '{{.Names}}' --filter "name=^$a"
  docker network ls --format '{{.Name}}' --filter "name=^$a"
  docker images --format '{{.Repository}}' --filter "reference=$a-*"
}
volumes() { docker volume ls --quiet --filter "name=^${a}_" | sed "s/^${a}_//" | sort | xargs; }
in_browser() { docker exec "$a-chromium-1" bash -c "$1"; }

# Installation
fails "without settings, nothing is installed" "no file .env" install
settings "ALTANA_HOST=$host" >.env
fails "the addresses of the server are required" "SERVER_ADDRESSES" install
settings SERVER_ADDRESSES=11.8.0.1 >.env
fails "the host name is required" "ALTANA_HOST" install
settings SERVER_ADDRESSES=11.8.0.1 "ALTANA_HOST=$host" TRAEFIK_NETWORK=missing >.env
fails "the network of Traefik is required" '"missing" does not exist' install
# Docker before version 28 refuses the option, or ignores it.
mkdir "$work/refuses" "$work/ignores"
docker=$(command -v docker)
printf '#!/bin/bash\n[[ "$*" != *=isolated* ]] || exit 1\nexec %s "$@"\n' "$docker" >"$work/refuses/docker"
# shellcheck disable=SC2016 # The variables belong to this other program.
printf '#!/bin/bash\n[[ "$*" != *=isolated* ]] || set -- network create "${@: -1}"\nexec %s "$@"\n' "$docker" >"$work/ignores/docker"
chmod +x "$work"/*/docker
settings SERVER_ADDRESSES=11.8.0.1 "ALTANA_HOST=$host" >.env
for old in refuses ignores; do
  PATH="$work/$old:$PATH" fails "a Docker that $old isolated networks is not enough" "needs Docker 28" install
done
expect "a refusal changes nothing" "" "$(objects)$(ls -d secrets 2>/dev/null)"
succeeds "Altana is installed" install
wait_for "the route" is_routed "$host"
expect "the secrets are protected" "700 3" "$(stat --format %a secrets) $(find secrets -type f | wc -l)"
cp -R . "$work/copy"
expect "another directory cannot take the name of the instance" 1 \
  "$(cd "$work/copy" && ./altana install 2>&1 | grep -c 'Another instance is named')"

./altana user tester tester@example.test >"$work/$a/user" 2>/dev/null
prepare_logins "$a" "$host"
visitor=1
expect "the user logs in" "200 200" "$(first_factor "$password") $(second_factor 0)"
in_browser 'echo kept >/config/profile/kept; mkdir -p "/config/profile/Default/Code Cache"; echo cache >"/config/profile/Default/Code Cache/x"
  echo secret >/downloads/transit.txt; echo secret >/uploads/transit.txt'

# Backup
succeeds "a backup is made" backup "$work/backup.tar.gz"
expect "only the administrator can read it" 600 "$(stat --format %a "$work/backup.tar.gz")"
content=$(tar -tzf "$work/backup.tar.gz")
expect "it contains the settings, the secrets, the accounts and the profile" 5 \
  "$(grep -cxE '\.env|secrets/storage|authelia/users.yaml|authelia/authelia.sqlite3|profile/profile/kept' <<<"$content")"
expect "it contains neither files in transit nor caches" "" "$(grep -E 'transit|/(Code )?Cache/' <<<"$content")"
expect "everything runs again" 4 "$(compose "$a" ps --services --status running | wc -l)"
fails "an existing backup is never replaced" "already exists" backup "$work/backup.tar.gz"

started=$(docker inspect "$a-chromium-1" "$a-authelia-1" --format '{{.State.StartedAt}}')
for arguments in "backup --help" "update -h" "install --help"; do
  # shellcheck disable=SC2086 # These are several arguments.
  succeeds "\"$arguments\" shows the help" $arguments
  expect "it does nothing else" "Usage: ./altana COMMAND" "$(head -n 1 "$work/output")"
done
for arguments in "backup --unknown" "update now" "backup one two" "remove --unknown"; do
  # shellcheck disable=SC2086
  result=$(altana $arguments </dev/null)
  expect "\"$arguments\" is refused" "2 Usage: ./altana COMMAND" "${result%%,*} $(head -n 1 "$work/output")"
done
expect "nothing was stopped or created" "$started" "$(docker inspect "$a-chromium-1" "$a-authelia-1" --format '{{.State.StartedAt}}')$(find . -name '-*'; ls backups 2>/dev/null)"
fails "a backup in a missing directory fails" "" backup "$work/missing/backup.tar.gz"
expect "everything runs after it" 4 "$(compose "$a" ps --services --status running | wc -l)"

in_browser 'head -c 1500000000 /dev/zero >/config/profile/large'
setsid ./altana backup "$work/interrupted.tar.gz" >"$work/output" 2>&1 &
backup=$!
wait_for "a backup in progress" test -s "$work/interrupted.tar.gz.new"
expect "Altana is stopped during a backup" 2 "$(compose "$a" ps --services --status running | wc -l)"
kill -TERM -- "-$backup"
code=0
wait "$backup" || code=$?
expect "an interrupted backup fails" 130 "$code"
expect "everything runs again after it" 4 "$(compose "$a" ps --services --status running | wc -l)"
expect "it leaves no file" "" "$(compgen -G "$work/interrupted*")"
in_browser 'rm /config/profile/large'

# Update
echo 9.9.9 >../VERSION
sed -i 's/^STREAM_FRAMERATE=.*/STREAM_FRAMERATE=30/' .env
succeeds "Altana is updated" update
expect "the new version is shown" "Altana is up to date: 9.9.9" "$(tail -n 1 "$work/output")"
expect "a backup was made first" 1 "$(find backups -name "$a-*.tar.gz" | wc -l)"
# shellcheck disable=SC2016 # The variables belong to the inner shell.
expect "the profile and the files are kept" "kept secret" "$(in_browser 'echo $(cat /config/profile/kept /downloads/transit.txt)')"
# shellcheck disable=SC2016
expect "the new settings are used" 30 "$(in_browser 'echo $SELKIES_FRAMERATE')"
wait_for "the route" is_routed "$host"
visitor=2
expect "the accounts are kept" "200 200" "$(first_factor "$password") $(second_factor 1)"

# Return to the previous version. The new one changed the database of the gateway.
docker run --rm --network none --user 1000:1000 --volume "${a}_gateway:/data" --entrypoint python3 "$CHROMIUM_IMAGE" -c '
import glob, sqlite3
[database] = glob.glob("/data/altana.db")
sqlite3.connect(database).execute("PRAGMA user_version = 1000")'
in_browser 'echo newer >/config/profile/kept'
echo 0.0.0 >../VERSION
succeeds "the backup of the update is restored on the previous version" restore backups/"$a"-*.tar.gz --replace
expect "the profile is that of the previous version" "kept" "$(in_browser 'cat /config/profile/kept')"
expect "files in transit are still there" "secret" "$(in_browser 'cat /downloads/transit.txt')"

# Removal
succeeds "Altana is removed" remove
expect "its containers, networks and images are gone" "" "$(objects)"
expect "its data is kept" "authelia downloads gateway profile uploads" "$(volumes)"
succeeds "it can be installed again" install
expect "with its data" kept "$(in_browser 'cat /config/profile/kept')"
fails "without confirmation, no data is deleted" "Nothing was deleted" remove --delete-data
expect "everything still runs" 4 "$(compose "$a" ps --services --status running | wc -l)"
expect "with a confirmation, the data is deleted" 0 "$(./altana remove --delete-data <<<"$a" >"$work/output" 2>&1; echo $?)"
expect "nothing remains on the server" "" "$(objects)$(volumes)$(ls -d secrets 2>/dev/null)"
expect "the settings and the backups remain" yes "$([ -f .env ] && [ -d backups ] && echo yes)"

# Restore
fails "another file is not restored" "is not a backup" restore altana
rm .env
echo 0.0.0 >../VERSION
succeeds "the backup is restored" restore "$work/backup.tar.gz"
wait_for "the route" is_routed "$host"
expect "the settings come from the backup" "$host" "$(sed -n 's/^ALTANA_HOST=//p' .env | tail -n 1)"
expect "the profile is restored, without the files" "kept" "$(in_browser 'cat /config/profile/kept; ls /downloads /uploads | grep transit')"
visitor=3
expect "the accounts are restored" "200 200" "$(first_factor "$password") $(second_factor 1)"
in_browser 'echo changed >/config/profile/kept'
fails "the present data is not replaced by accident" "add --replace" restore "$work/backup.tar.gz"
expect "nothing has changed" changed "$(in_browser 'cat /config/profile/kept')"
succeeds "it is replaced on request" restore "$work/backup.tar.gz" --replace
expect "the profile comes from the backup" kept "$(in_browser 'cat /config/profile/kept')"
mkdir "$work/newer"
tar -xzf "$work/backup.tar.gz" -C "$work/newer"
echo 1.0.0 >"$work/newer/VERSION"
tar -czf "$work/newer.tar.gz" -C "$work/newer" VERSION .env secrets authelia profile
fails "a backup of a newer version is refused" "newer than this one" restore "$work/newer.tar.gz" --replace
expect "the profile is still there" kept "$(in_browser 'cat /config/profile/kept')"
expect "no temporary file remains" "" "$(find . -maxdepth 1 -name 'secrets.*')"

finish
