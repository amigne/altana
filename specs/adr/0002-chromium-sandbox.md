# ADR 0002: run Chromium with its sandbox in an unprivileged container

Status: accepted. Verified with `linuxserver/chromium` 3444baf2-ls70 (Chromium 156, Selkies 2.3.1) by [`tests/third-party/sandbox.sh`](../../tests/third-party/sandbox.sh).

## Context

The upstream launcher passes `--no-sandbox`, and the upstream container starts as root to prepare itself (SE-2 to SE-4).

## Decision

- Chromium is started by Altana's own launcher, without `--no-sandbox`.
- The container starts directly as an ordinary user, with no capability (`cap_drop: ALL`) and with `no-new-privileges`. The upstream init system, which needs root, is not used: `selkies session` is started directly.
- The container uses [`src/chromium/seccomp.json`](../../src/chromium/seccomp.json). It is [Docker's default profile](https://github.com/moby/profiles/blob/main/seccomp/default.json) with two additions:
  - `clone` and `unshare` may create user, PID and network namespaces, but not mount, cgroup, UTS or IPC namespaces;
  - `chroot`, which only works for a process that is root in a namespace of its own.

## Result

With Docker's default profile, Chromium refuses to start ("No usable sandbox"). With this profile, each renderer has its own PID namespace, its own seccomp filter and no capability.

## Consequences

- Unprivileged user namespaces expose more of the kernel to code in the container than Docker's default profile does. This is accepted: they isolate each website from the browser, its cookies and the other sites, which the container alone does not do.
- The host must allow unprivileged user namespaces. Debian 13 does by default. The installation script must check it.
- The profile must be compared with Docker's default when Docker is updated.
