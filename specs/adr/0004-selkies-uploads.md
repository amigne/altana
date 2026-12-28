# ADR 0004: use the native Selkies upload and disable its download

Status: accepted. Verified with Selkies 2.3.1 by [`tests/third-party/upload.sh`](../../tests/third-party/upload.sh).

## Context

UP-1 prefers the native Selkies upload if it can be limited to a dedicated directory. UP-2 requires the native download to be disabled.

## Decision

| Variable | Value | Effect |
| --- | --- | --- |
| `SELKIES_FILE_TRANSFERS` | `upload` | Uploads only |
| `SELKIES_FILE_MANAGER_PATH` | the upload directory | Destination of uploads |
| `SELKIES_FILE_DIALOGS` | `false` | Chromium's own dialogs are used; the browser-side ones would also transfer files, outside the deletion rules |
| `SELKIES_PRINTING_ENABLED` | `false` | Printed documents are not sent to the user's browser, which would be another way out |

## Result

- Files are written to the upload directory only. Relative paths, encoded paths and symbolic links that lead elsewhere are refused.
- An unfinished upload is named `.selkies-upload-<random>.part`, and is removed when the connection is lost.
- The file list and downloads answer 403.

## Consequences

- Selkies creates subdirectories if the client asks for them, and replaces a file of the same name. The tracking of files must handle both.
- Selkies has no size or space limit. Uploads pass through `gateway`, which enforces the limits of section 9.5.
- If Selkies is stopped during an upload, the `.part` file remains. Rule EX-6 covers it.
