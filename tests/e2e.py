#!/usr/bin/env python3
"""Teste de integração ponta a ponta da TUI, dirigido por um pty.

Fluxo real: bin/anibr -> ani-cli -> TUI em Go -> player falso -> pós-episódio.
Requer rede (Miruro/Cloudflare) e não substitui os testes offline.

Uso: tests/e2e.py [consulta]   (padrão: naruto)
"""

import fcntl
import os
import pty
import re
import select
import struct
import subprocess
import sys
import termios
import time

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
QUERY = sys.argv[1] if len(sys.argv) > 1 else "naruto"
PLAYER_LOG = os.path.join(ROOT, "tests", ".e2e-player.log")
OUT_LOG = os.path.join(ROOT, "tests", ".e2e-out.log")
TIMEOUT = 90


def strip_ansi(data: bytes) -> str:
    return re.sub(rb"\x1b\[[0-9;?]*[a-zA-Z]", b"", data).decode("utf-8", "replace")


def main() -> int:
    for path in (PLAYER_LOG, OUT_LOG):
        if os.path.exists(path):
            os.remove(path)

    master, slave = pty.openpty()
    fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 32, 110, 0, 0))

    env = dict(os.environ)
    env["PATH"] = os.path.join(ROOT, "tests", "bin") + os.pathsep + env["PATH"]
    env["ANI_CLI_PLAYER"] = "mpv"
    env["ANIBR_SMOKE_PLAYER_LOG"] = PLAYER_LOG
    env.pop("ANI_CLI_MENU", None)

    def preexec() -> None:
        os.setsid()
        fcntl.ioctl(slave, termios.TIOCSCTTY, 0)

    out = open(OUT_LOG, "wb")
    proc = subprocess.Popen(
        [os.path.join(ROOT, "bin", "anibr"), QUERY],
        stdin=subprocess.PIPE,
        stdout=out,
        stderr=out,
        env=env,
        preexec_fn=preexec,
    )
    proc.stdin.close()

    seen = b""

    def wait_for(needle: str, timeout: int = TIMEOUT) -> bool:
        nonlocal seen
        deadline = time.time() + timeout
        target = needle.encode()
        while time.time() < deadline:
            ready, _, _ = select.select([master], [], [], 0.3)
            if ready:
                try:
                    chunk = os.read(master, 65536)
                except OSError:
                    break
                if not chunk:
                    break
                seen += chunk
            if target in seen:
                return True
            if proc.poll() is not None:
                return False
        return False

    ok = True
    stages = [
        ("Animes", "\r", "lista de animes"),
        ("Episódios", "\r", "lista de episódios"),
        ("Pós-episódio", "quit\r", "menu pós-episódio"),
    ]
    for needle, keys, label in stages:
        if not wait_for(needle):
            print(f"  FALHA tela: {label}")
            ok = False
            break
        print(f"  ok   tela: {label}")
        time.sleep(0.4)
        os.write(master, keys.encode())

    if ok:
        try:
            rc = proc.wait(timeout=40)
        except subprocess.TimeoutExpired:
            proc.kill()
            rc = "TIMEOUT"
        print(f"  {'ok  ' if rc == 0 else 'FALHA'} saída limpa (rc={rc})")
        ok = ok and rc == 0
    else:
        proc.kill()

    out.close()
    player = open(PLAYER_LOG).read() if os.path.exists(PLAYER_LOG) else ""
    for needle in ("force-media-title", "referrer=", ".m3u8"):
        good = needle in player
        print(f"  {'ok  ' if good else 'FALHA'} player: {needle}")
        ok = ok and good

    if not ok:
        print("\n--- stdout/erro do anibr ---")
        print(strip_ansi(open(OUT_LOG, "rb").read())[-1200:])
        print("--- tty ---")
        print(strip_ansi(seen)[-1200:])

    for path in (PLAYER_LOG, OUT_LOG):
        if os.path.exists(path):
            os.remove(path)

    print("\nE2E OK" if ok else "\nE2E FALHOU")
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main())
