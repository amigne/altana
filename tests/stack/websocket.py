"""Opens a WebSocket on the remote browser, and prints the answer, then the seconds until it is closed.

Usage: websocket.py ADDRESS HOST SESSION_COOKIE [LIMIT]
"""

import socket
import ssl
import sys
import time

address, host, cookie, limit = [*sys.argv[1:], "60"][:4]
context = ssl.create_default_context()
context.check_hostname = False
context.verify_mode = ssl.CERT_NONE  # The certificate of the test is self-signed.
connection = context.wrap_socket(socket.create_connection((address, 443), 10), server_hostname=host)
connection.sendall(
    f"GET /browser/api/websockets HTTP/1.1\r\nHost: {host}\r\nOrigin: https://{host}\r\n"
    f"Cookie: authelia_session={cookie}\r\nConnection: Upgrade\r\nUpgrade: websocket\r\n"
    "Sec-WebSocket-Version: 13\r\nSec-WebSocket-Key: AAAAAAAAAAAAAAAAAAAAAA==\r\n\r\n".encode()
)
print(connection.recv(4096).split(b" ")[1].decode(), flush=True)
start = time.monotonic()
try:
    while time.monotonic() - start < float(limit):
        connection.settimeout(max(0.1, float(limit) - (time.monotonic() - start)))
        if not connection.recv(65536):
            break
except (TimeoutError, ConnectionError, ssl.SSLError):
    pass
print(int(time.monotonic() - start))
