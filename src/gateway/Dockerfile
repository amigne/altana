FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
WORKDIR /src
COPY go.* ./
# The optional secret is an additional certificate authority, for a build behind a proxy that inspects TLS.
RUN --mount=type=secret,id=ca_certificates,target=/etc/ssl/certs/additional.pem go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /gateway .

FROM scratch
COPY --from=build /gateway /gateway
USER 1000:1000
HEALTHCHECK --interval=30s --timeout=6s --start-period=30s --start-interval=1s CMD ["/gateway", "healthcheck"]
ENTRYPOINT ["/gateway"]
