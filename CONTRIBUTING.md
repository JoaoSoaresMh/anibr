# Contributing

Thanks for taking a look. AniBr is a wrapper around ani-cli, so most changes live in the UI and the Miruro parser. The installed `/usr/bin/ani-cli` stays untouched.

## Before you start

Open an issue for a large change. Small fixes and test improvements can go straight to a pull request.

Tell me what you ran, what you expected, and what happened. For UI bugs, a screenshot or the relevant part of the screen helps. For parser bugs, include the Miruro URL and the HTML error if you have it.

## Setup

You need Go 1.24 or newer, `ani-cli`, `mpv`, and `curl-impersonate`.

```bash
git clone <repository-url> anibr
cd anibr
./build.sh
./tests/contract.sh
```

The module path in `go.mod` is a placeholder until the repository gets its final GitHub URL. Change `github.com/yourname/anibr` in `go.mod` and the imports if you fork it.

## Tests

Run these before opening a pull request:

```bash
gofmt -w cmd internal
go test ./...
go vet ./...
./build.sh
./tests/contract.sh
./tests/player.sh
./tests/genres.sh
./tests/home_e2e.py keys
./tests/home_e2e.py mouse
./tests/detail_e2e.py
```

Network tests are optional. They need Miruro and Cloudflare access:

```bash
./tests/smoke.sh naruto
./tests/e2e.py naruto
./tests/genre_e2e.py Sci-Fi
```

The offline tests use fixtures, so they should pass without a browser or a working Miruro session.

## Code notes

- `internal/miruro` parses HTML that Miruro changes without notice. Add a fixture when you touch the parser.
- `src/anibr-mpv` must keep `mpv` in its filename. ani-cli selects the player branch with `*mpv*`.
- The menu contract in `docs/06-Testes/Contrato do Menu.md` explains the stdin/stdout rules. Keep `tests/contract.sh` passing.
- Do not edit `/usr/bin/ani-cli` or call `ani-cli -U`. The wrapper is there so package updates do not remove your UI.
- The public README is in English and Portuguese. Keep them in separate files and link them at the top.

## License

By contributing, you agree that your changes are released under GPL-3.0.
