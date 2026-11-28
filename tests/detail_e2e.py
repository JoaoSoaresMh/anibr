#!/usr/bin/env python3
"""Teste e2e do detalhe (episódios/idiomas/player) por pty, offline.

Home -> Enter no primeiro resultado -> detalhe -> Enter para tocar.
Verifica os argumentos entregues ao player falso.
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
TIMEOUT = 30


def main() -> int:
    tmp = tempfile.mkdtemp(prefix="ani-detail-")
    mpv_log = os.path.join(tmp, "mpv.log")
    env = dict(os.environ)
    env["ANIBR_HOME_SOURCE"] = os.path.join(ROOT, "tests", "fixtures", "home-search.html")
    env["ANIBR_HOME_WATCH_SOURCE"] = os.path.join(ROOT, "tests", "fixtures", "watch.html")
    env["ANIBR_HOME_MASTER_SOURCE"] = os.path.join(ROOT, "tests", "fixtures", "master.m3u8")
    env["XDG_CONFIG_HOME"] = os.path.join(tmp, "config")
    env["ANIBR_MPV"] = os.path.join(ROOT, "tests", "bin", "mpv-stub")
    env["ANIBR_MPV_LOG"] = mpv_log
    env["ANIBR_ANI"] = os.path.join(ROOT, "tests", "bin", "ani-cli-stub")
    env["ANIBR_ANI_CLI"] = os.path.join(ROOT, "tests", "bin", "ani-cli-stub")
    env.pop("ANIBR_HOME_CURL", None)

    master, slave = pty.openpty()
    fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 32, 110, 0, 0))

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
        return False

    ok = True
    if not wait_for("English A"):
        print("  FALHA home não renderizou")
        ok = False
    else:
        print("  ok   home renderizou")
        os.write(master, b"\r")
        if wait_for("Áudio") and wait_for("Portuguese"):
            print("  ok   detalhe com áudio/legenda")
        else:
            print("  FALHA detalhe não abriu")
            ok = False

        if ok:
            os.write(master, b"\r")
            deadline = time.time() + 10
            while time.time() < deadline:
                if os.path.exists(mpv_log) and os.path.getsize(mpv_log) > 0:
                    break
                pump(0.2)
            log = open(mpv_log, encoding="utf-8").read() if os.path.exists(mpv_log) else ""
            checks = [
                ("--alang=por", "áudio português"),
                ("--sub-file=", "legenda PT-BR baixada"),
                ("ani-sub-", "arquivo temporário de legenda"),
                ("--referrer=https://dub.example/", "referrer do provedor"),
                ("https://dub.example/master.m3u8", "URL do stream"),
                ("--force-media-title=English A Episode 1", "título do episódio"),
            ]
            for needle, label in checks:
                if needle in log:
                    print(f"  ok   {label}")
                else:
                    print(f"  FALHA {label}: {needle!r}")
                    ok = False

            wait_for("de volta ao detalhe", 10)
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
        print(re.sub(rb"\x1b\[[0-9;?]*[a-zA-Z]", b"", seen).decode("utf-8", "replace")[-2000:])
        proc.kill()
    print("\nDETAIL E2E OK" if ok else "\nDETAIL E2E FALHOU")
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main())
