# Login. The upstream image with Altana's configuration.
FROM authelia/authelia:4.39.28@sha256:bd97cff4fcbf715b5ff1f9ae286afbe6033afce385302520b0368122d43a6f54
# Docker gives a new volume the owner of this directory.
RUN install -d -o 1000 -g 1000 -m 700 /data
COPY configuration.yaml.template /etc/authelia/configuration.yaml
ENV X_AUTHELIA_CONFIG=/etc/authelia/configuration.yaml X_AUTHELIA_CONFIG_FILTERS=template
USER 1000:1000
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --start-interval=1s \
  CMD ["wget", "--quiet", "--spider", "http://127.0.0.1:9091/auth/api/health"]
