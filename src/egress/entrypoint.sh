#!/bin/sh
# Writes the settings of this instance for Squid, then starts it. A setting that is missing or not understood stops
# the container: without it, the filter would be weaker than expected.
set -eu
# Settings are split into words, but never expanded to file names.
set -f

fail() {
  echo "$1" >&2
  exit 1
}

: "${EGRESS_ALLOWED_PORTS:?}" "${SERVER_ADDRESSES:?}"

{
  for port in $EGRESS_ALLOWED_PORTS; do
    case $port in
      *[!0-9]* | ??????*) fail "EGRESS_ALLOWED_PORTS: \"$port\" is not a port" ;;
    esac
    [ "$port" -ge 1 ] && [ "$port" -le 65535 ] || fail "EGRESS_ALLOWED_PORTS: \"$port\" is not a port"
    echo "acl allowed_ports port $port"
  done
  for address in $SERVER_ADDRESSES; do
    # Squid also accepts names and files here.
    case $address in
      *[!0-9a-fA-F.:/]* | *[!.:/]*[!.:/]*/*/* | /*) fail "SERVER_ADDRESSES: \"$address\" is not an address" ;;
      *.*.*.* | *:*:*) echo "acl server dst $address" ;;
      *) fail "SERVER_ADDRESSES: \"$address\" is not an address" ;;
    esac
  done
  # Without domains, every website is allowed.
  for domain in ${EGRESS_ALLOWED_DOMAINS:-}; do
    # ".example.com" is this domain and all those below, "example.com" only this one.
    case $domain in
      *[!0-9a-zA-Z.-]* | *..* | *. | -*) fail "EGRESS_ALLOWED_DOMAINS: \"$domain\" is not a domain" ;;
      *[a-zA-Z]*) echo "acl allowed_domains dstdomain -n $domain" ;;
      *) fail "EGRESS_ALLOWED_DOMAINS: \"$domain\" is not a domain" ;;
    esac
  done
  if [ -n "${EGRESS_ALLOWED_DOMAINS:-}" ]; then echo "http_access deny !allowed_domains"; fi
} >/run/egress/settings.conf

exec /usr/sbin/squid-gnutls -N -f /etc/squid/squid.conf
