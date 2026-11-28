#!/usr/bin/env python3
"""Teste e2e da home AniBr por pty, offline.

Uso:
  tests/home_e2e.py keys    # Enter no primeiro resultado
  tests/home_e2e.py mouse   # clique no primeiro resultado
"""

import fcntl
import os
import pty
import re
import select
import struct
import subprocess
import sys
import tempfile
import termios
import time

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
MODE = sys.argv[1] if len(sys.argv) > 1 else "keys"
TIMEOUT = 30


def strip_ansi(data: bytes) -> str:
    return re.sub(rb"\x1b\[[0-9;?]*[a-zA-Z]", b"", data).decode("utf-8", "replace")


def main() -> int:
    tmp = tempfile.mkdtemp(prefix="anibr-home-")
    env = dict(os.environ)
    env["ANIBR_HOME_SOURCE"] = os.path.join(ROOT, "tests", "fixtures", "home-search.html")
    env["ANIBR_HOME_WATCH_SOURCE"] = os.path.join(ROOT, "tests", "fixtures", "watch.html")
    env["ANIBR_HOME_MASTER_SOURCE"] = os.path.join(ROOT, "tests", "fixtures", "master.m3u8")
    env["XDG_CONFIG_HOME"] = os.path.join(tmp, "config")
    env["ANIBR_ANI"] = os.path.join(ROOT, "tests", "bin", "ani-cli-stub")
    env["ANIBR_ANI_CLI"] = os.path.join(ROOT, "tests", "bin", "ani-cli-stub")
    env["ANIBR_MPV"] = os.path.join(ROOT, "tests", "bin", "mpv-stub")
    env.pop("ANIBR_HOME_CURL", None)

    master, slave = pty.openpty()
    fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 30, 100, 0, 0))

    def preexec() -> None:
        os.setsid()
        fcntl.ioctl(slave, termios.TIOCSCTTY, 0)

    proc = subprocess.Popen(
        [os.path.join(ROOT, "bin", "anibr")],
        stdin=slave, stdout=slave, stderr=slave, env=env, preexec_fn=preexec,
    )
    os.close(slave)

    seen = b""
    answered = False

    def pump(timeout: float) -> bool:
        nonlocal seen, answered
        ready, _, _ = select.select([master], [], [], timeout)
        if not ready:
            return False
        try:
            chunk = os.read(master, 65536)
        except OSError:
            return False
        if not chunk:
            return False
        seen += chunk
        if not answered and b"\x1b]11;?" in seen:
            os.write(master, b"\x1b]11;rgb:0000/0000/0000\x1b\\\n")
            answered = True
        return True

    def wait_for(needle: str, timeout: int = TIMEOUT) -> bool:
        deadline = time.time() + timeout
        while time.time() < deadline:
            if needle.encode() in seen:
                return True
            pump(0.2)
            if proc.poll() is not None:
                return needle.encode() in seen
        return False

    ok = True
    if not wait_for("English A"):
        print("  FALHA home não renderizou")
        ok = False
    else:
        print("  ok   home renderizou")
        if MODE == "mouse":
            # Primeira linha da lista: x=5, y=6 (0-based; SGR é 1-based).
            os.write(master, b"\x1b[<0;6;7M\x1b[<0;6;7m")
            print("  ok   clique enviado")
        else:
            os.write(master, b"\r")
            print("  ok   Enter enviado")

        if wait_for("Áudio") and wait_for("Portuguese"):
            print("  ok   detalhe abriu")
        else:
            print("  FALHA detalhe não abriu")
            ok = False

        seen = b""
        os.write(master, b"\x1b")
        if not wait_for("Populares"):
            print("  FALHA não voltou para a home")
            ok = False
        os.write(master, b"q")
        try:
            rc = proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            proc.kill()
            rc = "TIMEOUT"
        print(f"  {'ok  ' if rc == 0 else 'FALHA'} saída (rc={rc})")
        ok = ok and rc == 0

    if not ok:
        print("--- tela ---")
        print(strip_ansi(seen)[-1500:])
        proc.kill()
    print("\nHOME E2E OK" if ok else "\nHOME E2E FALHOU")
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main())
