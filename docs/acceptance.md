# Acceptance

Each scenario of section 13 of the [requirements](../specs/requirements.md), with the tests that check it. `scripts/check.sh` runs all of them, and also checks that every scenario has a test and that every test in this table exists.

| No. | Scenario | Tests |
| --- | --- | --- |
| 1 | Access without authentication | `tests/stack/login.sh`: "a WebSocket on $path is refused $1"; `src/gateway/login_test.go`: "TestOnlyALoggedInUserIsServed" |
| 2 | Access with valid credentials and MFA | `tests/e2e/tests/login.setup.js`: "a new user adds an authenticator application and logs in"; `tests/e2e/tests/login.spec.js`: "a security key is a second factor" |
| 3 | Repeated failed logins | `tests/stack/login.sh`: "the right password is refused during the ban" |
| 4 | Logout while the remote browser is open | `tests/stack/gateway.sh`: "the remote browser is closed after logout"; `tests/e2e/tests/remote.spec.js`: "the remote browser closes after logout from another tab" |
| 5 | Direct access to a backend | `tests/stack/isolation.sh`: "no port is published on the host" |
| 6 | Another container with forged headers | `tests/stack/gateway.sh`: "forged headers are refused"; `tests/stack/gateway.sh`: "a WebSocket with forged headers is refused" |
| 7 | Web browsing | `tests/e2e/tests/acceptance.spec.js`: "tabs work, and a video plays"; `tests/e2e/tests/browser.spec.js`: "HTTPS and WebSockets work through the proxy"; `tests/e2e/tests/browsers.spec.js`: "sound is heard" |
| 8 | Clipboard in both directions | `tests/e2e/tests/browsers.spec.js`: "text is copied in both directions"; `tests/e2e/tests/browsers.spec.js`: "images are copied in both directions" |
| 9 | Container restart or update | `tests/e2e/tests/browser.spec.js`: "the profile survives a restart and an update of the image"; `tests/stack/maintenance.sh`: "the profile and the files are kept" |
| 10 | Download in Chromium | `tests/e2e/tests/files.spec.js`: "files are followed and deleted at their expiry, even after a restart"; `src/gateway/files_test.go`: "TestADownloadIsAvailableOnceComplete" |
| 11 | Complete transfer | `tests/e2e/tests/files.spec.js`: "the user receives a file, which is deleted after the grace period" |
| 12 | Interrupted transfer, then retry | `tests/e2e/tests/files.spec.js`: "the user receives a file, which is deleted after the grace period"; `src/gateway/transfer_test.go`: "TestAnInterruptedTransferCanBeResumed" |
| 13 | Transfer resumed with range requests | `tests/e2e/tests/acceptance.spec.js`: "a transfer in parts is complete with its last byte, and several transfers run at once"; `src/gateway/transfer_test.go`: "TestATransferInParts" |
| 14 | Large file | `tests/e2e/tests/acceptance.spec.js`: "a transfer in parts is complete with its last byte, and several transfers run at once"; `src/gateway/transfer_test.go`: "TestMemoryDoesNotDependOnTheSize" |
| 15 | Simultaneous transfers | `tests/e2e/tests/acceptance.spec.js`: "a transfer in parts is complete with its last byte, and several transfers run at once"; `src/gateway/transfer_test.go`: "TestSimultaneousTransfers" |
| 16 | Manual deletion | `tests/e2e/tests/interface.spec.js`: "the user deletes a file, and nothing else can" |
| 17 | File not transferred within the retention time | `tests/e2e/tests/files.spec.js`: "files are followed and deleted at their expiry, even after a restart" |
| 18 | Restart during the retention time | `tests/e2e/tests/files.spec.js`: "files are followed and deleted at their expiry, even after a restart"; `src/gateway/files_test.go`: "TestFilesExpireEvenAfterARestart" |
| 19 | Expiry during an active transfer | `src/gateway/transfer_test.go`: "TestExpiryWaitsForTransfers" |
| 20 | File sent to the remote browser | `tests/e2e/tests/files.spec.js`: "the user sends a file, which a website receives, and which is deleted at its expiry" |
| 21 | Path traversal or symbolic link | `src/gateway/files_test.go`: "TestNothingOutsideIsReached"; `tests/third-party/upload.sh`: "the path '$path' is refused"; `tests/third-party/upload.sh`: "a symbolic link is not followed" |
| 22 | Other containers, the host or private networks | `tests/stack/isolation.sh`: "the browser does not reach $name"; `tests/stack/isolation.sh`: "the browser does not reach the host at $address"; `tests/third-party/egress.sh`: "a name for $address is refused"; `tests/third-party/network.sh`: "the isolated network does not reach another container in IPv6" |
| 23 | DNS rebinding, or redirect to a private address | `tests/third-party/egress.sh`: "changing DNS answers never give access to the private server"; `tests/third-party/egress.sh`: "a redirect to a private address is refused" |
| 24 | Allowlist enabled | `tests/third-party/egress.sh`: "with the list of domains, $host is refused" |
| 25 | Storage limit reached | `tests/e2e/tests/limits.spec.js`: "a download that is too large stops, and the user learns why"; `src/gateway/limits_test.go`: "TestTheReserveOfTheDiskHolds"; `src/gateway/limits_test.go`: "TestARemovedFileUsesNoSpace" |
| 26 | Two instances on one server | `tests/stack/isolation.sh`: "the instances do not share their volumes"; `tests/stack/isolation.sh`: "the other instance keeps running" |

## Manual checks

No scenario depends on a manual check only. These points cannot be tested automatically, and are checked on a real server before a release:

- everything in Safari: see the [checklist](safari.md);
- a passkey and a security key of the user, instead of the virtual one of the tests (scenario 2);
- the fluidity of a video with sound over the user's own connection (scenario 7);
- the **Paste** button of Firefox, which automated browsers do not show (scenario 8);
- a download of several gigabytes through the real Traefik, interrupted then resumed (scenarios 12 to 14).
