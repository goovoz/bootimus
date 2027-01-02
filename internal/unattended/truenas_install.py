import base64
import json
import os
import socket
import struct
import sys
import time


class Installer:
    def __init__(self, port=8080):
        deadline = time.monotonic() + 120
        while True:
            try:
                self.socket = socket.create_connection(("127.0.0.1", port), timeout=10)
                break
            except OSError:
                if time.monotonic() > deadline:
                    raise RuntimeError("The TrueNAS installer did not start")
                time.sleep(1)
        self.socket.settimeout(3600)
        self.stream = self.socket.makefile("rb")
        key = base64.b64encode(os.urandom(16)).decode()
        self.socket.sendall(
            f"GET /ws HTTP/1.1\r\nHost: 127.0.0.1:{port}\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n"
            f"Sec-WebSocket-Key: {key}\r\nSec-WebSocket-Version: 13\r\n\r\n".encode()
        )
        if b" 101 " not in self.stream.readline():
            raise RuntimeError("The TrueNAS installer refused the connection")
        while self.stream.readline() not in (b"\r\n", b""):
            pass
        self.last = 0

    def send(self, kind, payload):
        size = len(payload)
        if size < 126:
            header = struct.pack("!BB", 0x80 | kind, 0x80 | size)
        elif size < 65536:
            header = struct.pack("!BBH", 0x80 | kind, 0x80 | 126, size)
        else:
            header = struct.pack("!BBQ", 0x80 | kind, 0x80 | 127, size)
        mask = os.urandom(4)
        self.socket.sendall(header + mask + bytes(byte ^ mask[i % 4] for i, byte in enumerate(payload)))

    def exactly(self, size):
        data = self.stream.read(size)
        if len(data) != size:
            raise RuntimeError("The TrueNAS installer closed the connection")
        return data

    def message(self):
        content = b""
        while True:
            first, size = self.exactly(2)
            kind, size = first & 0x0F, size & 0x7F
            if size == 126:
                size, = struct.unpack("!H", self.exactly(2))
            elif size == 127:
                size, = struct.unpack("!Q", self.exactly(8))
            payload = self.exactly(size)
            if kind == 8:
                raise RuntimeError("The TrueNAS installer closed the connection")
            if kind == 9:
                self.send(10, payload)
            elif kind in (0, 1, 2):
                content += payload
                if first & 0x80:
                    return json.loads(content)

    def call(self, method, *params):
        self.last += 1
        self.send(1, json.dumps({"jsonrpc": "2.0", "id": self.last, "method": method, "params": list(params)}).encode())
        while True:
            message = self.message()
            if message.get("method") == "installation_progress":
                for step in message.get("params") or []:
                    print(f"[{int(step['progress'] * 100)}%] {step['message']}", flush=True)
            elif message.get("id") == self.last:
                if message.get("error"):
                    raise RuntimeError(message["error"].get("message") or "The TrueNAS installer stopped with an error")
                return message.get("result")


def install(disk, login):
    installer = Installer()
    disks = {entry["name"]: entry for entry in installer.call("list_disks")}
    if disk not in disks:
        raise RuntimeError(f"Nothing was erased. TrueNAS cannot be installed on {disk}")
    others = [
        name for name, entry in disks.items()
        if name != disk and any(member["pool"] == "boot-pool" for member in entry.get("zfs_members") or [])
    ]
    if others:
        raise RuntimeError(f"Nothing was erased. Another TrueNAS system is on {' and '.join(others)}, so remove or erase it first")
    installer.call("install", {
        "disks": [disk],
        "set_pmbr": not installer.call("system_info")["efi"],
        "authentication": login,
    })


def main():
    disk, login, result = sys.argv[1:]
    try:
        with open(login) as file:
            install(os.path.basename(disk), json.load(file))
        outcome = "installed"
    except Exception as error:
        outcome = " ".join(str(error).split())[:400] or "The TrueNAS installer stopped with an error"
        print(outcome, flush=True)
    with open(result, "w") as file:
        file.write(outcome)


main()
