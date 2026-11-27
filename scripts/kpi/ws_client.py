#!/usr/bin/env python3
"""Cliente WebSocket mínimo (solo biblioteca estándar) que se conecta al canal de
alertas de Sentinel a través de nginx (TLS + Basic Auth + Origin) y registra cada
alerta con su instante de recepción. Uso: ws_client.py <salida.jsonl> <segundos>"""
import base64, json, os, socket, ssl, struct, sys, time

HOST, PORT, PATH = "localhost", 8443, "/api/alerts/ws"
ROOT = os.environ.get("SENTINEL_ROOT", os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))))
USER = os.environ.get("SMOKE_ADMIN_USER", "soc-local")
PASS = open(os.path.join(ROOT, "config/.admin_pass")).read().strip()  # no se imprime

out_path, duration = sys.argv[1], float(sys.argv[2])
ctx = ssl.create_default_context()
ctx.check_hostname = False
ctx.verify_mode = ssl.CERT_NONE  # certificado autofirmado del laboratorio

raw = socket.create_connection((HOST, PORT), timeout=10)
s = ctx.wrap_socket(raw, server_hostname=HOST)
key = base64.b64encode(os.urandom(16)).decode()
auth = base64.b64encode(f"{USER}:{PASS}".encode()).decode()
req = (f"GET {PATH} HTTP/1.1\r\nHost: {HOST}:{PORT}\r\nUpgrade: websocket\r\n"
       f"Connection: Upgrade\r\nSec-WebSocket-Key: {key}\r\nSec-WebSocket-Version: 13\r\n"
       f"Origin: https://{HOST}:{PORT}\r\nAuthorization: Basic {auth}\r\n\r\n")
s.sendall(req.encode())
resp = b""
while b"\r\n\r\n" not in resp:
    resp += s.recv(1)
status = resp.split(b"\r\n", 1)[0].decode()
print(f"[ws] handshake: {status}", flush=True)
if " 101 " not in status + " ":
    sys.exit(2)

def recv_exact(n):
    buf = b""
    while len(buf) < n:
        chunk = s.recv(n - len(buf))
        if not chunk:
            raise ConnectionError("cerrado")
        buf += chunk
    return buf

def send_frame(opcode, payload=b""):
    mask = os.urandom(4)
    hdr = bytes([0x80 | opcode, 0x80 | len(payload)]) + mask
    s.sendall(hdr + bytes(b ^ mask[i % 4] for i, b in enumerate(payload)))

s.settimeout(1.0)
end = time.time() + duration
n = 0
with open(out_path, "a", encoding="utf-8") as out:
    while time.time() < end:
        try:
            b1, b2 = recv_exact(2)
        except socket.timeout:
            continue
        t_recv = time.time()
        s.settimeout(None)
        opcode, ln = b1 & 0x0F, b2 & 0x7F
        if ln == 126:
            ln = struct.unpack(">H", recv_exact(2))[0]
        elif ln == 127:
            ln = struct.unpack(">Q", recv_exact(8))[0]
        payload = recv_exact(ln)
        s.settimeout(1.0)
        if opcode == 0x9:
            send_frame(0xA, payload)
        elif opcode == 0x8:
            print("[ws] cierre del servidor", flush=True)
            break
        elif opcode == 0x1:
            out.write(json.dumps({"t_recv": t_recv, "alert": json.loads(payload)}) + "\n")
            out.flush()
            n += 1
print(f"[ws] alertas registradas: {n}", flush=True)
