# The only way out of the remote browser: the upstream proxy with Altana's rules.
FROM ubuntu/squid:7.2-26.04_stable@sha256:d7071432c0d1966bbae3ca2663a26392acbd98d7472a3fbc6147d9da5e5e652f
COPY squid.conf /etc/squid/squid.conf
USER 13:13
EXPOSE 3128
ENTRYPOINT ["/usr/sbin/squid-gnutls", "-N", "-f", "/etc/squid/squid.conf"]
