#!/usr/bin/env python3
"""Teste e2e do modo gênero, dirigido por um pty.

Uso:
  tests/genre_e2e.py Sci-Fi          # anibr --genre Sci-Fi -e 1
  tests/genre_e2e.py --picker Sci-Fi # anibr --genre -e 1, digita o gênero

Requer rede (Miruro/Cloudflare) e não substitui tests/genres.sh.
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
PICKER = "--picker" in sys.argv[1:]
ARGS = [a for a in sys.argv[1:] if a != "--picker"]
GENRE = ARGS[0] if ARGS else "Sci-Fi"
PLAYER_LOG = os.path.join(ROOT, "tests", ".genre-player.log")
OUT_LOG = os.path.join(ROOT, "tests", ".genre-out.log")
TIMEOUT = 120


def strip_ansi(data: bytes) -> str:
    return re.sub(rb"\x1b\[[0-9;?]*[a-zA-Z]", b"", data).decode("utf-8", "replace")


def first_title() -> str:
    out = subprocess.run(
        [os.path.join(ROOT, "src", "anibr-genres"), "search", GENRE],
        capture_output=True, text=True, check=True,
    ).stdout.strip().splitlines()
    if not out:
        raise SystemExit(f"gênero {GENRE!r} não retornou resultados")
    fields = out[0].split("\t", 1)
    if len(fields) != 2:
        raise SystemExit(f"linha inesperada: {out[0]!r}")
    return fields[1]


def main() -> int:
    expected = first_title()
    print(f"gênero: {GENRE} | primeiro título: {expected}")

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
    env.pop("ANI_CLI_EXACT", None)

    argv = [os.path.join(ROOT, "bin", "anibr"), "--genre"]
    if not PICKER:
        argv.append(GENRE)
    argv += ["-e", "1"]

    def preexec() -> None:
        os.setsid()
        fcntl.ioctl(slave, termios.TIOCSCTTY, 0)

    out = open(OUT_LOG, "wb")
    proc = subprocess.Popen(argv, stdin=subprocess.PIPE, stdout=out, stderr=out, env=env, preexec_fn=preexec)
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
    steps = []
    if PICKER:
        steps.append(("Gêneros", GENRE + "\r", "seletor de gêneros"))
    steps += [
        ("Animes", "\r", "lista de animes"),
        ("Pós-episódio", "quit\r", "pós-episódio"),
    ]
    for needle, keys, label in steps:
        if not wait_for(needle):
            print(f"  FALHA tela: {label}")
            ok = False
            break
        print(f"  ok   tela: {label}")
        time.sleep(0.4)
        os.write(master, keys.encode())

    if ok:
        try:
            rc = proc.wait(timeout=60)
        except subprocess.TimeoutExpired:
            proc.kill()
            rc = "TIMEOUT"
        print(f"  {'ok  ' if rc == 0 else 'FALHA'} saída limpa (rc={rc})")
        ok = ok and rc == 0
    else:
        proc.kill()

    out.close()
    player = open(PLAYER_LOG).read() if os.path.exists(PLAYER_LOG) else ""
    want = f"{expected} Episode 1"
    good = want in player
    print(f"  {'ok  ' if good else 'FALHA'} player: {want}")
    ok = ok and good

    if not ok:
        print("\n--- stdout/erro ---")
        print(strip_ansi(open(OUT_LOG, "rb").read())[-1000:])
        print("--- tty ---")
        print(strip_ansi(seen)[-1000:])

    for path in (PLAYER_LOG, OUT_LOG):
        if os.path.exists(path):
            os.remove(path)
    print("\nGENRE E2E OK" if ok else "\nGENRE E2E FALHOU")
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main())
