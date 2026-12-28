# Development rules

These rules apply to everyone who changes this repository, human or AI agent. The product is specified in [`specs/requirements.md`](specs/requirements.md).

## General

- When something is unclear, ambiguous or missing, ask the owner. Do not assume.
- Never put a secret (password, token, private key, `.env` file) in the repository, an issue, a pull request or a CI log.
- Without the owner's explicit approval, never force-push, rewrite pushed history, delete data, or deploy to or change a server. Deleting an issue branch after its merge is allowed.
- Do not invent configuration parameters for Docker, Traefik, Chromium, Selkies or Authelia. Check that they exist in the version used.

## Language

Code, comments, commit messages, issues, pull requests and specifications are in English. User documentation is in French and English.

## Structure

| Path | Content |
| --- | --- |
| `src/` | Deliverables: source code, Dockerfiles, Compose file, service configurations |
| `docs/` | Project documentation |
| `docs/users/` | User and administrator documentation, in French and English |
| `specs/` | Requirements and architecture decision records (ADRs) |
| `scripts/` | Development scripts |
| `tests/` | Tests that involve several components or third-party images |

## Branches and versions

- `master` holds releases. `dev` is the development branch. Each version is developed in `dev-X.Y.Z`.
- Versions follow Semantic Versioning 2.0.0. `VERSION` is authoritative, and any other file holding the version must match it.
- During development, the version is `X.Y.Z-dev`. The first release is `0.0.0`.
- The repository uses SHA-256 object hashes. Tools must support them.

## Issues

Every change needs an issue first. Each issue has:

- `target:X.Y.Z`, the version that must include it (except for `priority:information`);
- one of `priority:critical`, `priority:high`, `priority:medium`, `priority:low` or `priority:information`.

Optional labels are `bug`, `security`, `enhancement`, `feature`, `epic`, and component labels such as `frontend`, `backend`, `ci`, `docs` and `docker`.

Agents do not work on `priority:information` issues: the owner decides what to do with them. They do not block a release.

### Vulnerabilities

Never describe a vulnerability in a public issue. Use a private GitHub security advisory, which replaces the issue, and prepare the fix in its temporary private fork. CI is not available there, so run every check locally, then check CI after the merge. Commit messages and pull request titles must not describe the vulnerability and carry no issue number. Publish the advisory only after the fix is released. If one of these steps is not possible for you, ask the owner.

## Commits and pull requests

The first line of a commit message and the title of a pull request follow [Conventional Commits](https://www.conventionalcommits.org/) and include the issue number, for example `feat: add login form (#12)`.

## Working on an issue

1. Create `issue/<number>-<short-description>` from `dev-X.Y.Z`. If `dev-X.Y.Z` does not exist, create it from `dev` and set the version to `X.Y.Z-dev`.
2. Make the change, with its tests and its user documentation, including illustrations where useful.
3. Run every check.
4. Commit and push.
5. Check that CI passes. If not, fix the problem and start again from step 3.
6. Open a pull request to `dev-X.Y.Z`.
7. Check that CI passes, as in step 5.
8. Merge the pull request.
9. Delete the issue branch, locally and on GitHub.

After three CI failures on the same issue or pull request, put it on hold, continue with the next issues, and report all such cases to the owner at the end. Never merge while CI is failing.

## Checks

Required checks are unit, integration and end-to-end tests, linting, static analysis, security analysis, dependency analysis and secret detection. All must pass with no finding of medium severity or higher. The only exceptions are those that section 12 of the requirements allows for third-party images.

`scripts/check.sh` runs all of them, and CI runs that script. Whoever adds a component adds its checks there in the same change. Never skip, disable or weaken a check to make CI pass.

## Release

A release is published only when the owner decides so. All CI runs must pass at every step.

1. Merge all database migrations added since the previous release into one, through an issue. Never change a migration that was already released. The result must give the same schema and data, tested on a new installation and on an update from the previous release. Then bring the test instances listed in the requirements in line without losing data. If that is impossible, ask the owner.
2. Audit the quality and security of the whole project, and open an issue for each finding (or an advisory for a vulnerability).
3. Target critical, high and medium findings at `X.Y.Z`, and low ones at `X.Y.Z+1`. Leave `priority:information` findings to the owner.
4. Fix the findings targeted at `X.Y.Z`, then start again from step 1 until the audit finds no more.
5. Open a pull request from `dev-X.Y.Z` to `dev`, check CI, and merge. If CI fails, fix it through an issue and start again from step 1.
6. Through an issue merged into `dev`, update `CHANGELOG.md` and the release documentation, and set the version to `X.Y.Z`.
7. Open a pull request from `dev` to `master`, check CI, and merge. If CI fails, fix it through an issue and repeat this step, or start again from step 1 if the fix adds a migration.
8. Tag the `master` commit `vX.Y.Z`, push the tag, and create the GitHub release.
9. Publish the user documentation in the GitHub wiki, whose home page offers the choice of language.

## Hotfix

A hotfix corrects a released version `X.Y.Z` and is numbered `X.Y.Z+1`. It is started only when the owner decides so.

1. Create an issue with `target:X.Y.Z+1`, or an advisory for a vulnerability.
2. Create `dev-X.Y.Z+1` from `master` and set the version to `X.Y.Z+1-dev`. If the branch already exists, ask the owner.
3. Work on the issue as usual. The audit covers the fix only.
4. Update `CHANGELOG.md` and set the version to `X.Y.Z+1`.
5. Open a pull request to `master`, check CI, and merge.
6. Tag, create the GitHub release, and update the wiki.
7. Merge `master`, through pull requests, into `dev` and every open `dev-*` branch. These keep their own version.
8. Move the other issues planned for `X.Y.Z+1` to the next version.
