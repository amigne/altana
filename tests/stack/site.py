"""A website for the remote browser of the tests."""

import http.server
import pathlib
import urllib.parse

PORT = 80


class Handler(http.server.BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def do_GET(self):
        url = urllib.parse.urlsplit(self.path)
        query = dict(urllib.parse.parse_qsl(url.query))
        name = pathlib.PurePosixPath(url.path).name
        if url.path.startswith("/download/"):
            self.download(name, int(query.get("size", 1000)))
        elif url.path == "/cookies":
            self.answer((self.headers["Cookie"] or "").encode(), content_type="text/plain")
        elif url.path == "/set-cookies":
            cookies = ("lasting=1; Max-Age=86400", "session=1")
            self.answer(b"set", *(("Set-Cookie", cookie) for cookie in cookies))
        else:
            self.answer(b"<!doctype html><title>Test site</title><h1>Test site</h1>")

    def answer(self, body, *headers, content_type="text/html"):
        self.send_response(200)
        self.send_header("Content-Type", content_type)
        self.send_header("Content-Length", str(len(body)))
        for header in headers:
            self.send_header(*header)
        self.end_headers()
        self.wfile.write(body)

    def download(self, name, size):
        self.send_response(200)
        self.send_header("Content-Type", "application/octet-stream")
        self.send_header("Content-Disposition", f'attachment; filename="{name}"')
        self.send_header("Content-Length", str(size))
        self.end_headers()
        block = b"0123456789abcdef" * 4096
        while size > 0:
            self.wfile.write(block[:size])
            size -= len(block)

    def log_message(self, *_):
        pass


http.server.ThreadingHTTPServer(("", PORT), Handler).serve_forever()
