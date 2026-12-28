"""Test web server. Usage: web.py PORT... Each answer names the local address and port of the connection."""

import http.server
import socket
import sys
import threading


class Server(http.server.ThreadingHTTPServer):
    address_family = socket.AF_INET6 if socket.has_ipv6 else socket.AF_INET

    def server_bind(self):
        if self.address_family == socket.AF_INET6:
            self.socket.setsockopt(socket.IPPROTO_IPV6, socket.IPV6_V6ONLY, 0)
        super().server_bind()


class Handler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == "/redirect-to-private":
            self.send_response(302)
            self.send_header("Location", "http://private.test/")
            self.send_header("Content-Length", "0")
            self.end_headers()
            return
        address, port = self.connection.getsockname()[:2]
        body = f"reached {address.removeprefix('::ffff:')} {port}\n".encode()
        self.send_response(200)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, format, *args):
        pass


def make_server(port):
    try:
        return Server(("::", port), Handler)
    except OSError:
        # The kernel has no IPv6.
        Server.address_family = socket.AF_INET
        return Server(("0.0.0.0", port), Handler)  # noqa: S104 - runs for the duration of a test


for port in sys.argv[1:]:
    threading.Thread(target=make_server(int(port)).serve_forever).start()
