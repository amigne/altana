"""Test DNS server for the zone "test". Every answer has a lifetime of 0.

Usage: dns.py PUBLIC4 PRIVATE4 [PUBLIC6 PRIVATE6]
"""

import collections
import ipaddress
import socket
import struct
import sys

PUBLIC, PRIVATE = sys.argv[1], sys.argv[2]
PUBLIC6, PRIVATE6 = [*sys.argv[3:5], "", ""][:2]
A, AAAA = 1, 28
RECORDS = {
    "public": [PUBLIC],
    "private": [PRIVATE],
    "mixed": [PUBLIC, PRIVATE],
    "mixed-reversed": [PRIVATE, PUBLIC],
    **{name: [PUBLIC] for name in ("www.public", "notpublic", "tree", "www.tree", "a.b.tree", "nottree")},
    "public6": [PUBLIC6],
    "private6": [PRIVATE6],
    "mixed6": [PUBLIC, PRIVATE6],
}
queries = collections.Counter()


def addresses(name):
    label = name.removesuffix(".test")
    if label.startswith("rebind"):
        # Public, then private, then public again...
        return [[PUBLIC], [PRIVATE]][queries[name] % 2]
    if label.startswith("late"):
        # No answer at first, then private.
        return [] if queries[name] % 2 == 0 else [PRIVATE]
    if label.startswith("ip-"):
        # "ip-0a000001" is 10.0.0.1. Longer names are IPv6 addresses.
        return [str(ipaddress.ip_address(bytes.fromhex(label[3:])))]
    return RECORDS.get(label, [])


def answer(query):
    labels, position = [], 12
    while length := query[position]:
        labels.append(query[position + 1 : position + 1 + length].decode().lower())
        position += length + 1
    kind = struct.unpack(">H", query[position + 1 : position + 3])[0]
    name = ".".join(labels)
    found = [ipaddress.ip_address(a) for a in addresses(name) if a]
    if kind == A:
        queries[name] += 1
    found = [a for a in found if kind == {4: A, 6: AAAA}[a.version]]
    reply = query[:2] + b"\x81\x80" + struct.pack(">4H", 1, len(found), 0, 0) + query[12 : position + 5]
    for address in found:
        reply += struct.pack(">HHHIH", 0xC00C, kind, 1, 0, len(address.packed)) + address.packed
    return reply


server = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
server.bind(("0.0.0.0", 53))  # noqa: S104 - runs in a test container
while True:
    data, client = server.recvfrom(1500)
    server.sendto(answer(data), client)
