# AniBr

**English** | [Português](README.pt-BR.md)

AniBr is a terminal UI for [ani-cli](https://github.com/pystardust/ani-cli). It adds a home screen for search, current-season anime, and history, then a detail screen where you choose the episode, audio language, and subtitles. ani-cli still fetches Miruro and starts the player.

The command is `anibr`.

## What it does

- Home with four tabs: Continue, Popular, New, and Genres.
- Search by title and filter by genre.
- Sort the loaded list by popularity, title, score, or year.
- New tab with the current season, newest release first.
- Detail screen with episodes, audio languages, subtitles, and Play.
- Keyboard and mouse.
- PT-BR audio when the source has it. PT-BR subtitles when they exist.
- Fallback to ani-cli with `f` when a title cannot be resolved.

AniBr calls the installed `ani-cli` through `ANI_CLI_MENU`. It does not modify `/usr/bin/ani-cli`, so `paru -Syu` does not wipe the UI.

## Requirements

- Linux. I test on Arch Linux with kitty and fish.
- [ani-cli](https://github.com/pystardust/ani-cli) 5.2.
- `mpv`.
- `curl-impersonate`. The Miruro pages block plain curl.
- Go 1.24 or newer to build. The repository does not ship binaries.
- `fzf` only for the prototype menu and the shell contract tests.

## Install

```bash
git clone https://github.com/JoaoSoaresMh/anibr.git
cd anibr
./install.sh
```

`install.sh` builds `bin/anibr-menu` and `bin/anibr-home`, then links `anibr` and `anibr-menu` into `~/.local/bin`. Keep that directory on your `PATH`. The installer removes old `ani` and `ani-menu` symlinks when they point to this repository.

Without Go, the installer falls back to `src/anibr-menu.sh`, the fzf prototype.

## Use

```bash
anibr                       # home
anibr "frieren"             # direct title search
anibr --genre               # pick a genre in the UI
anibr --genre "Slice of Life"
anibr -c                    # continue from ani-cli history
anibr -e 5-8 "frieren"      # episode range
anibr -d "frieren"          # download instead of playing
```

`anibr` with no arguments opens the UI. With arguments, it passes them to ani-cli. The direct `--dub` flag keeps ani-cli's behavior; use the detail screen for language selection.

## Home keys

| Key | Action |
|---|---|
| `/` or `i` | focus the search field |
| `↑` `↓` or `j` `k` | move |
| `Tab`, `Shift+Tab`, `1` `2` `3` `4` | switch tabs |
| `o` | cycle sort order (fixed on New) |
| `l` | toggle the language preference |
| `Enter` | open the selected title |
| `r` | reload |
| `?` | help |
| `q` or `Esc` | quit |

Mouse: click selects, clicking the selected row opens it, and the wheel scrolls.

## Detail keys

| Key | Action |
|---|---|
| `↑` `↓` or `j` `k` | choose an episode |
| `a` | cycle audio |
| `s` | cycle subtitles |
| `Enter` | play |
| `f` | open the current title in ani-cli |
| `r` | reload the watch page |
| `Esc` | back to home |

The detail screen reads audio languages from the HLS master and subtitles from the watch page. It shows what Miruro has, including the case where a recent release has no sources yet.

## Players

AniBr opens episodes with mpv through `src/anibr-mpv`. If you prefer Celluloid, the repository includes `src/anibr-celluloid`. It translates the mpv options used by the detail screen (`referrer`, headers, subtitle, audio language, title) to Celluloid's `--mpv-*` flags and keeps the HLS extension workaround.

```bash
export ANIBR_MPV="$PWD/src/anibr-celluloid"
anibr
```

On fish:

```fish
set -gx ANIBR_MPV "$PWD/src/anibr-celluloid"
```

The wrapper falls back to mpv when Celluloid is not installed. Continue and the `f` fallback still use `src/anibr-mpv`.

## Language behavior

Default choices:

1. Audio: PT-BR when the source advertises it. Otherwise the original Japanese.
2. Subtitles: PT-BR, then English, then off.

The preference is saved in `~/.config/anibr/config.json`. The installer-era config at `~/.config/ani-cli-ui/config.json` is read once and migrated.

Examples from the current Miruro catalog:

- Frieren has Portuguese, English, Spanish, French, German, Italian, and Japanese audio. It also has Brazilian Portuguese subtitles.
- Jujutsu Kaisen has Japanese, English, and German audio. It has Portuguese subtitles.
- Naruto and One Piece did not expose Portuguese audio in my checks. They do have Portuguese subtitles.

The detail screen lists only tracks the source provides. It does not filter the catalog by language.

## New releases

The New tab calculates the current season from the date, requests that season from Miruro, then uses AniList start dates to sort the titles from newest to oldest. It hides titles that have not started yet.

The Miruro page holds 24 titles. If AniList is unavailable, the tab keeps Miruro's order and shows a note in the footer. A title can appear here before Miruro has streams for it; the detail screen reports that and `f` tries ani-cli.

## Known limits

- 24 results per fetch. Cursor pagination is not wired into the UI yet.
- PT-BR audio depends on the source.
- The hand-off and fallback use the displayed title. Duplicate titles can resolve to another entry.
- Miruro markup changes can break the parser. The detail screen offers `f` as a fallback.
- The exact-title path can miss titles with a literal `+`.
- The detail screen downloads subtitles to a temporary file and removes it when the player exits.

## Tests

```bash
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

Network tests are optional and need Miruro, Cloudflare access, and an installed ani-cli:

```bash
./tests/smoke.sh naruto
./tests/e2e.py naruto
./tests/genre_e2e.py Sci-Fi
```

The offline tests use fixtures for search, watch pages, and HLS masters. `go test ./...` covers the Miruro parser, AniList dates, the menu contract, and the home/detail models. The pty tests exercise the real keyboard and mouse paths.

On Arch, this confirms the package still owns its files:

```bash
pacman -Qkk ani-cli
```

## Project layout

```text
cmd/anibr-home/      home and detail entry point
cmd/anibr-menu/      ANI_CLI_MENU adapter
internal/miruro/     search, watch page, streams, subtitles
internal/anilist/    start dates for the New tab
internal/store/      history and configuration
internal/ui/         Bubble Tea models, theme, menu, home, detail
src/anibr-menu.sh    fzf prototype and contract oracle
src/anibr-mpv        mpv wrapper with extension_picky
src/anibr-celluloid  optional Celluloid bridge for the detail screen
src/anibr-genres     genre helper
tests/               fixtures, contract, player, pty tests
docs/                project notes in Portuguese
```

## Credits

- [ani-cli](https://github.com/pystardust/ani-cli) handles Miruro scraping, the menu contract, and playback.
- Miruro provides the catalog.
- AniList provides start dates for the New tab.
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lip Gloss](https://github.com/charmbracelet/lipgloss) power the UI.

Some Miruro parsing was adapted from ani-cli. ani-cli is GPL-3.0, so AniBr is GPL-3.0.

## Contributing

Open an issue before a large change. Run `go test ./...` and the offline scripts above. Keep `tests/contract.sh` passing. Do not edit `/usr/bin/ani-cli`; the wrapper exists so package updates do not break your install.

## License

GPL-3.0. See [LICENSE](LICENSE).
