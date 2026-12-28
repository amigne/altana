"""Prints the TOTP code of a secret (RFC 6238). Usage: totp.py BASE32_SECRET [OFFSET].

A server also accepts the previous code (-1) and the next one (1). Each works once.
"""

import base64
import hmac
import struct
import sys
import time

offset = int([*sys.argv, "0"][2])
key = base64.b32decode(sys.argv[1] + "=" * (-len(sys.argv[1]) % 8))
digest = hmac.digest(key, struct.pack(">Q", int(time.time()) // 30 + offset), "sha1")
start = digest[-1] & 15
print(f"{(struct.unpack('>I', digest[start : start + 4])[0] & 0x7FFFFFFF) % 1000000:06}")
