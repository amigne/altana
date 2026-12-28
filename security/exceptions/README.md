# Accepted vulnerabilities of third-party images

Each file lists the accepted vulnerabilities of one image. `scripts/image_scan.py` refuses every other finding of medium severity or higher.

```yaml
exceptions:
  - reason: Debian has not published a fix. The library only handles trusted files here.
    expires: 2027-01-31
    vulnerabilities:
      - CVE-2026-0001
```

- `reason` says why the vulnerability is accepted. `expires` is at most 90 days ahead. Review the entry then: update the image, or extend the date in a pull request.
- A finding for which a fixed version exists is refused. `waiting_for_image: true` lifts this for an entry when the fix exists in a library, but the publisher has not released an image that contains it.
- An image in which the scanner finds no package is refused, because the result would mean nothing.
- Exceptions never apply to Altana's own code or to its direct dependencies.
