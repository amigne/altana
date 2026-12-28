FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
WORKDIR /src
COPY go.* ./
# The optional secret is an additional certificate authority, for a build behind a proxy that inspects TLS.
RUN --mount=type=secret,id=ca_certificates,target=/etc/ssl/certs/additional.pem go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /gateway . \
  && install -d -o 1000 -g 1000 -m 700 /base/data /base/downloads /base/uploads

# The gateway follows the files, and sends or deletes them. A new volume gets the owner of these directories.
FROM scratch
# "./altana backup" writes this version in its files.
ARG ALTANA_VERSION=
LABEL altana.version=$ALTANA_VERSION
COPY --from=build /base /
COPY --from=build /gateway /gateway
USER 1000:1000
HEALTHCHECK --interval=30s --timeout=6s --start-period=30s --start-interval=1s CMD ["/gateway", "healthcheck"]
ENTRYPOINT ["/gateway"]
