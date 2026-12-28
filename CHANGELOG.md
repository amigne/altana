# Changelog

All notable changes to this project are recorded in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project follows [Semantic Versioning 2.0.0](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.0.0] - 2026-12-28

### Added

- Requirements specification, development rules and continuous integration.
- Decision records on Authelia, the Chromium sandbox, network isolation, uploads and the outbound proxy, each with its test.
- Go checks, image scanning with reviewed exceptions, and an end-to-end test stack.
- Compose stack with isolated networks: gateway, browser and outbound proxy.
- Hardened Chromium: sandbox, no terminal, no `sudo`, no local file browsing, fixed download directory, persistent profile.
- Outbound filter: configurable ports, and no access to reserved ranges or to the server's own addresses.
- Login with a password and a second factor (TOTP or WebAuthn), temporary bans and limited sessions, with Authelia.
- `altana` script: secrets, user and messages.
- Gateway in front of the remote browser. It checks the session of every request itself, and closes the remote browser when the session ends.
- Files on the server are followed from the start of their download, and deleted when they expire.
- Transfer of downloads to the user, with resuming. A file is deleted 10 minutes after a complete transfer.
- Files can be sent to the remote browser, and from there to websites.
- File interface in French and English, for computers and phones: states, remaining times, download, deletion and logout.
- Limits for the size of a file, the size of all files, the browser profile and the free space of the disk. The file interface explains a refusal.
- Clipboard for text and images, sound, full screen and a configurable quality, tested in Chromium, Chrome, Edge and Firefox.
- Optional list of the only domains that the remote browser may visit.
- Installation, update, backup, restoration and removal with the `altana` script.
- User documentation in French and English, with an illustrated tutorial and the known limitations.

### Known limitations

- This version was not tested in Safari, nor with a real security key or passkey. The [manual checks](docs/acceptance.md#manual-checks) remain to be done.
- 23 vulnerabilities of Authelia 4.39.28 are accepted until 2027-01-31, because no corrected image exists. The [exceptions](security/exceptions/README.md) list them, with those of the other third-party images.

[Unreleased]: https://github.com/amigne/altana/compare/v0.0.0...dev
[0.0.0]: https://github.com/amigne/altana/releases/tag/v0.0.0
