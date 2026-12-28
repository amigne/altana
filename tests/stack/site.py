"""A website for the remote browser of the tests."""

import base64
import hashlib
import http.server
import pathlib
import ssl
import struct
import threading
import time
import urllib.parse


class Handler(http.server.BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def do_GET(self):
        url = urllib.parse.urlsplit(self.path)
        query = dict(urllib.parse.parse_qsl(url.query))
        name = pathlib.PurePosixPath(url.path).name
        if url.path.startswith("/download/"):
            self.download(name, int(query.get("size", 1000)), "stall" in query)
        elif url.path == "/echo":
            self.echo()
        elif url.path == "/cookies":
            self.answer((self.headers["Cookie"] or "").encode(), content_type="text/plain")
        elif url.path == "/set-cookies":
            cookies = ("lasting=1; Max-Age=86400", "session=1")
            self.answer(b"set", *(("Set-Cookie", cookie) for cookie in cookies))
        elif url.path == "/form":
            self.answer(
                b"<!doctype html><title>Form</title><form method=post enctype=multipart/form-data>"
                b"<style>html { background: #0f0 }"
                b"input { position: fixed; inset: 0; width: 100%; height: 100% }</style>"
                b"<input type=file name=file onchange=form.submit()></form>"
            )
        else:
            self.answer(b"<!doctype html><title>Test site</title><h1>Test site</h1>")

    def do_POST(self):
        """Returns what a form sent."""
        self.answer(self.rfile.read(int(self.headers["Content-Length"])), content_type="text/plain")

    def answer(self, body, *headers, content_type="text/html"):
        self.send_response(200)
        self.send_header("Content-Type", content_type)
        self.send_header("Content-Length", str(len(body)))
        for header in headers:
            self.send_header(*header)
        self.end_headers()
        self.wfile.write(body)

    def download(self, name, size, stall):
        """Sends a file, or only its first half and then nothing."""
        self.send_response(200)
        self.send_header("Content-Type", "application/octet-stream")
        self.send_header("Content-Disposition", f'attachment; filename="{name}"')
        self.send_header("Content-Length", str(size))
        self.end_headers()
        block = b"0123456789abcdef" * 4096
        end = size // 2 if stall else 0
        while size > end:
            self.wfile.write(block[: size - end])
            size -= len(block)
        if stall:
            time.sleep(300)

    def echo(self):
        """Accepts a WebSocket, and sends the first short text message back."""
        key = self.headers["Sec-WebSocket-Key"] + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
        self.send_response(101)
        self.send_header("Upgrade", "websocket")
        self.send_header("Connection", "Upgrade")
        self.send_header("Sec-WebSocket-Accept", base64.b64encode(hashlib.sha1(key.encode()).digest()).decode())  # noqa: S324
        self.end_headers()
        _, length, mask = struct.unpack(">BB4s", self.rfile.read(6))
        data = bytes(byte ^ mask[i % 4] for i, byte in enumerate(self.rfile.read(length & 127)))
        self.wfile.write(bytes([0x81, len(data)]) + data)
        self.close_connection = True

    def log_message(self, *_):
        pass


def serve(port, context=None):
    server = http.server.ThreadingHTTPServer(("", port), Handler)
    if context:
        server.socket = context.wrap_socket(server.socket, server_side=True)
    server.serve_forever()


tls = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
tls.load_cert_chain("/site.crt", "/site.key")
threading.Thread(target=serve, args=(443, tls)).start()
serve(80)
