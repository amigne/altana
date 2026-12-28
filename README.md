# Altana

Altana is a self-hosted web application that gives you a Chromium browser running in a container on your own server. You reach it over HTTPS from any standard web browser, with nothing to install, and visit websites without exposing your own computer.

The [releases](https://github.com/amigne/altana/releases) are on the branch `master`. The [changelog](CHANGELOG.md) gives the known limitations of each one.

## Features

- Mandatory login with multi-factor authentication
- Web browsing in a remote Chromium, isolated from the server's other applications and private networks
- File transfer in both directions, with automatic deletion from the server
- Clipboard copy and paste in both directions

Altana is designed for a server running Debian 13, Docker Compose and an existing Traefik reverse proxy.

## Documentation

- [User documentation, in French and English](docs/users/README.md)
- [Requirements specification](specs/requirements.md)
- [Acceptance scenarios and their tests](docs/acceptance.md)
- [Development rules](AGENTS.md)
- [Changelog](CHANGELOG.md)

## Checks

`scripts/check.sh` runs every check that CI runs. It needs Bash, Git, Node.js 22 or later, Go, a C compiler, Python 3, Docker with Compose, Firefox, Xvfb, Openbox and PulseAudio. A check that the machine cannot run, for example because it has no IPv6, prints `NOT TESTED`; CI runs them all.

`scripts/illustrations.sh` takes the pictures of the tutorial again, and `scripts/wiki.py DIRECTORY` writes the pages of the GitHub wiki.

Vulnerabilities of third-party images are accepted only if they are listed in [`security/exceptions`](security/exceptions/README.md).

## Licence

Altana is released under the [GNU General Public License v3.0](LICENSE).
