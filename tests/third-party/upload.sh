#!/usr/bin/env bash
# ADR 0004: the native Selkies upload is confined to one directory, and the native download is refused.
# shellcheck source=tests/third-party/lib.sh
source "$(dirname "$0")/lib.sh"

mkdir "$work/uploads"
chmod 777 "$work/uploads"
docker network create "$prefix-net" >/dev/null
docker run --detach --name "$prefix-selkies" --network "$prefix-net" --user 1000:1000 --cap-drop ALL \
  --security-opt no-new-privileges --shm-size 256m --volume "$work/uploads:/uploads" \
  --tmpfs /config:uid=1000,gid=1000,mode=700 --tmpfs /run/altana:uid=1000,gid=1000,mode=700 \
  --env HOME=/config --env SELKIES_WM=true --env SELKIES_FILE_TRANSFERS=upload \
  --env SELKIES_FILE_MANAGER_PATH=/uploads --env SELKIES_FILE_DIALOGS=false --env SELKIES_PRINTING_ENABLED=false \
  --entrypoint selkies "$CHROMIUM_IMAGE" session --runtime-dir=/run/altana \
  --session='sleep infinity' --wayland-session='sleep infinity' --public --port=3000 >/dev/null
url="http://$(address_of "$prefix-selkies"):3000"
request() { curl --silent --noproxy '*' --max-time 20 --path-as-is --output /dev/null --write-out '%{http_code}' "$@"; }
wait_for "Selkies" curl --silent --fail --noproxy '*' "$url/api/health"

# upload <encoded path>
upload() { request --request POST --header "X-Upload-Path: $1" --data-binary 'content' "$url/api/upload"; }
listing() { (cd "$work/uploads" && find . -type f -printf '%P\n' | sort | paste --serial --delimiters=,); }

expect "a file is accepted" 200 "$(upload 'h%C3%A9llo%20world.txt')"
expect "it is stored in the upload directory" "héllo world.txt" "$(listing)"
expect "its content is intact" content "$(cat "$work/uploads/héllo world.txt")"

for path in ../escape ../../tmp/escape '..%2Fescape' 'a/../../escape' 'null%00byte' ''; do
  expect "the path '$path' is refused" 400 "$(upload "$path")"
done
docker exec "$prefix-selkies" ln -s /tmp /uploads/link
expect "a symbolic link is not followed" 400 "$(upload link/escape)"
expect "an absolute path stays in the upload directory" 200 "$(upload /etc/passwd)"
expect "nothing else was written" "etc/passwd,héllo world.txt" "$(listing)"
expect "nothing escaped" "" "$(docker exec "$prefix-selkies" find / -xdev -name escape 2>/dev/null)"

(printf 'partial'; sleep 20) |
  curl --silent --noproxy '*' --request POST --header 'X-Upload-Path: partial.bin' --upload-file - "$url/api/upload" &
client=$!
partial() { compgen -G "$work/uploads/.selkies-upload-*.part"; }
wait_for "an upload in progress" partial
expect "an unfinished file has a temporary name" "" "$(find "$work/uploads" -name partial.bin)"
kill "$client"
gone() { ! partial; }
expect "an interrupted upload is removed" yes "$(wait_for "removal" gone && echo yes)"

expect "the file list is refused" 403 "$(request "$url/api/files/")"
expect "a native download is refused" 403 "$(request "$url/api/files/h%C3%A9llo%20world.txt")"
for path in /files/ /print/ /api/computer-use /api/pelorus /metrics; do
  expect "$path is not served" 404 "$(request "$url$path")"
done

finish
