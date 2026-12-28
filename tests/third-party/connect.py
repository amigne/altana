"""Usage: connect.py ADDRESS PORT. Prints "open" or "closed"."""

import socket
import sys

try:
    socket.create_connection((sys.argv[1], int(sys.argv[2])), 2).close()
    print("open")
except OSError:
    print("closed")
