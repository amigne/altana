"""Checks the vulnerabilities of a Docker image against the reviewed exceptions of that image.

Usage: image_scan.py IMAGE [EXCEPTIONS]

Every finding of medium severity or higher must be listed in the exceptions file, with a reason and an expiry date.
A finding for which a fixed version exists is refused unless its entry has "waiting_for_image: true": the publisher
has not released an image that contains the fix yet.
"""

import datetime
import json
import os
import pathlib
import subprocess
import sys
import tempfile

import yaml

TRIVY_IMAGE = os.environ["TRIVY_IMAGE"]
MAX_DAYS = 90
ENTRY_KEYS = {"reason", "expires", "vulnerabilities", "waiting_for_image"}

# Ubuntu "rock" images list their binary packages in a file that Trivy does not know, and without the source packages
# that Ubuntu's security data refers to. The longest matching prefix gives the source package.
ROCK_PACKAGES = "usr/share/rocks/dpkg.query"
ROCK_SOURCES = {
    "coreutils": "coreutils-from",
    "gcc-16-base": "gcc-16",
    "gnu-coreutils": "coreutils",
    "libaudit": "audit",
    "libbz2": "bzip2",
    "libc-bin": "glibc",
    "libc6": "glibc",
    "libcap-ng": "libcap-ng",
    "libcom-err2": "e2fsprogs",
    "libcrypt1": "libxcrypt",
    "libdb5.3": "db5.3",
    "libecap3": "libecap",
    "libffi8": "libffi",
    "libgcc-s1": "gcc-16",
    "libgdbm": "gdbm",
    "libgmp10": "gmp",
    "libgnutls30": "gnutls28",
    "libgssapi-krb5": "krb5",
    "libhogweed6": "nettle",
    "libidn2": "libidn2",
    "libk5crypto3": "krb5",
    "libkeyutils1": "keyutils",
    "libkrb5": "krb5",
    "libldap": "openldap",
    "libltdl7": "libtool",
    "libmnl0": "libmnl",
    "libmpfr6": "mpfr4",
    "libnetfilter-conntrack3": "libnetfilter-conntrack",
    "libnettle8": "nettle",
    "libnfnetlink0": "libnfnetlink",
    "libnspr4": "nspr",
    "libnss3": "nss",
    "libp11-kit0": "p11-kit",
    "libpam": "pam",
    "libpcre2": "pcre2",
    "libperl5": "perl",
    "libreadline8": "readline",
    "libsasl2": "cyrus-sasl2",
    "libselinux1": "libselinux",
    "libsigsegv2": "libsigsegv",
    "libsqlite3": "sqlite3",
    "libssl3": "openssl",
    "libstdc++6": "gcc-16",
    "libsystemd0": "systemd",
    "libtinfo6": "ncurses",
    "libunistring5": "libunistring",
    "libzstd1": "libzstd",
    "openssl-": "openssl",
    "perl": "perl",
    "readline-common": "readline",
    "squid": "squid",
    "squid-langpack": "squid-langpack",
    "zlib1g": "zlib",
}
SAME_SOURCE = {
    "base-files",
    "base-passwd",
    "dash",
    "gawk",
    "grep",
    "libcap2",
    "libdbi-perl",
    "libtasn1-6",
    "openssl",
    "tzdata",
}


def run(*command):
    return subprocess.run(command, check=True, stdout=subprocess.PIPE).stdout


def trivy(kind, target, *mounts):
    options = [option for mount in mounts for option in ("--volume", mount)]
    if certificates := os.environ.get("SSL_CERT_FILE"):
        options += ["--volume", f"{certificates}:/ca.crt:ro", "--env", "SSL_CERT_FILE=/ca.crt"]
    output = run(
        *("docker", "run", "--rm", *options, "--volume", "altana-trivy-cache:/root/.cache", TRIVY_IMAGE),
        *(kind, "--quiet", "--scanners", "vuln", "--severity", "MEDIUM,HIGH,CRITICAL"),
        # The database is downloaded beforehand, and the cache of results cannot be shared by several scans.
        *("--skip-db-update", "--cache-backend", "memory"),
        *("--list-all-pkgs", "--timeout", "15m", "--format", "json", target),
    )
    return json.loads(output).get("Results") or []


def rock_packages(image):
    """Returns the package list of a rock image, or None for another image."""
    container = run("docker", "create", image, "-").decode().strip()
    try:
        archive = subprocess.run(
            ("docker", "cp", f"{container}:/{ROCK_PACKAGES}", "-"), check=False, capture_output=True
        )
        if archive.returncode != 0:
            return None
        return subprocess.run(("tar", "-xO"), input=archive.stdout, check=True, stdout=subprocess.PIPE).stdout.decode()
    finally:
        run("docker", "rm", container)


def source_of(package, version):
    """Returns the source package of a binary package, in the format of dpkg."""
    if package == "libtdb1":
        # Its version is its own, followed by Samba's: "2:1.4.14+samba4.23.6+dfsg-1ubuntu2".
        epoch, rest = version.split(":", 1)
        return f"samba ({epoch}:{rest.split('+samba', 1)[1]})"
    if package in SAME_SOURCE:
        return package
    prefixes = [prefix for prefix in ROCK_SOURCES if package.startswith(prefix)]
    if not prefixes:
        sys.exit(f"The source of the package {package} is unknown. Add it to {pathlib.Path(__file__).name}.")
    return ROCK_SOURCES[max(prefixes, key=len)]


def scan_rock(packages):
    """Gives Trivy the package list in the format of an ordinary Ubuntu system."""
    release = "".join(line + "\n" for line in packages.splitlines() if is_assignment(line))
    status = ""
    for line in packages.splitlines():
        if line.startswith("ii,"):
            name, version = line.split(",")[1:3]
            name = name.split(":")[0]
            status += f"Package: {name}\nStatus: install ok installed\nArchitecture: amd64\n"
            status += f"Source: {source_of(name, version)}\nVersion: {version}\n\n"
    with tempfile.TemporaryDirectory() as directory:
        root = pathlib.Path(directory)
        root.chmod(0o755)
        (root / "etc").mkdir()
        (root / "etc/os-release").write_text(release)
        (root / "var/lib/dpkg").mkdir(parents=True)
        (root / "var/lib/dpkg/status").write_text(status)
        return trivy("rootfs", "/image", f"{directory}:/image:ro")


def is_assignment(line):
    return "=" in line and line.split("=")[0].isupper()


def read_exceptions(path, today):
    """Returns the exceptions by vulnerability, and the errors of the file."""
    exceptions, errors = {}, []
    for number, entry in enumerate(yaml.safe_load(path.read_text())["exceptions"], 1):
        where = f"{path}, exception {number}"
        expires = entry.get("expires")
        if unknown := entry.keys() - ENTRY_KEYS:
            errors.append(f"{where}: unknown key {', '.join(sorted(unknown))}")
        if not str(entry.get("reason") or "").strip():
            errors.append(f"{where}: no reason")
        if not isinstance(expires, datetime.date):
            errors.append(f"{where}: no expiry date")
        elif expires < today:
            errors.append(f"{where}: expired on {expires}")
        elif expires > today + datetime.timedelta(MAX_DAYS):
            errors.append(f"{where}: expires in more than {MAX_DAYS} days")
        for vulnerability in entry.get("vulnerabilities") or []:
            if vulnerability in exceptions:
                errors.append(f"{where}: {vulnerability} is listed twice")
            exceptions[vulnerability] = entry
    return exceptions, errors


def main():
    image = sys.argv[1]
    exceptions, errors = {}, []
    if len(sys.argv) > 2:  # noqa: PLR2004 - see the usage above
        exceptions, errors = read_exceptions(pathlib.Path(sys.argv[2]), datetime.datetime.now(datetime.UTC).date())

    results = trivy("image", image, "/var/run/docker.sock:/var/run/docker.sock")
    if packages := rock_packages(image):
        results += scan_rock(packages)
    count = sum(len(result.get("Packages") or []) for result in results)
    if count == 0:
        errors.append("the scan found no package, so its result means nothing")

    found = set()
    for finding in (f for result in results for f in result.get("Vulnerabilities") or []):
        identifier, fixed = finding["VulnerabilityID"], finding.get("FixedVersion")
        found.add(identifier)
        entry = exceptions.get(identifier)
        description = f"{identifier} {finding['Severity']} {finding['PkgName']} {finding['InstalledVersion']}"
        if entry is None:
            errors.append(f"{description}: not listed" + (f", fixed in {fixed}" if fixed else ", no fixed version"))
        elif fixed and not entry.get("waiting_for_image"):
            errors.append(f"{description}: a fixed version exists, {fixed}")

    print(f"{image}: {count} packages, {len(found)} vulnerabilities, {len(exceptions)} exceptions")
    if unused := sorted(exceptions.keys() - found):
        print(f"Exceptions that can be removed: {' '.join(unused)}")
    for error in sorted(set(errors)):
        print(f"- {error}", file=sys.stderr)
    sys.exit(bool(errors))


main()
