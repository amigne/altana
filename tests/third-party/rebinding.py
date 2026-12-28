"""Asks a proxy, for a few seconds, for names whose address alternates between public and private.

Usage: rebinding.py PROXY PORT SECONDS PRIVATE_ADDRESS. Prints "leak", "no leak" or "not conclusive".
"""

import collections
import concurrent.futures
import itertools
import socket
import sys
import time

proxy, port, duration, private = sys.argv[1], int(sys.argv[2]), float(sys.argv[3]), sys.argv[4]
end = time.monotonic() + duration


def fetch(host):
    with socket.create_connection((proxy, port), 10) as connection:
        connection.sendall(f"GET http://{host}/ HTTP/1.1\r\nHost: {host}\r\nConnection: close\r\n\r\n".encode())
        answer = b""
        while data := connection.recv(65536):
            answer += data
    if f"reached {private} ".encode() in answer:
        return "private"
    return "public" if b"reached " in answer else "refused"


def worker(number):
    results = collections.Counter()
    for i in itertools.count():
        if time.monotonic() > end:
            return results
        # A new name now and then, so that first answers, both public and failed, are tried often.
        results[fetch(f"{('rebind', 'late')[i % 2]}-{number % 4}-{i // 20}.test")] += 1


with concurrent.futures.ThreadPoolExecutor(12) as pool:
    total = sum(pool.map(worker, range(12)), collections.Counter())
print(dict(total), file=sys.stderr)
print("leak" if total["private"] else "no leak" if total["public"] and total["refused"] else "not conclusive")
