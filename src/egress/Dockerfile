# The only way out of the remote browser: the upstream proxy with Altana's rules.
FROM ubuntu/squid:7.2-26.04_stable@sha256:d7071432c0d1966bbae3ca2663a26392acbd98d7472a3fbc6147d9da5e5e652f
COPY squid.conf /etc/squid/squid.conf
COPY entrypoint.sh /entrypoint.sh
USER 13:13
EXPOSE 3128
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --start-interval=1s \
  CMD ["perl", "-MIO::Socket::INET", "-e", "exit !IO::Socket::INET->new('127.0.0.1:3128')"]
ENTRYPOINT ["/entrypoint.sh"]
