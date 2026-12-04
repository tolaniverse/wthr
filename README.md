# wthr

Weather in your terminal, powered by [wttr.in](https://wttr.in) and [Open-Meteo](https://open-meteo.com).

Current conditions come from wttr.in; forecasts, history and place lookup come from Open-Meteo.

> Early development. See [PROJECT.md](PROJECT.md) for the roadmap.

## Install

macOS, Linux, FreeBSD:

```sh
curl -fsSL https://raw.githubusercontent.com/tolaniverse/wthr/main/install.sh | sh
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/tolaniverse/wthr/main/install.ps1 | iex
```

Both download the latest release, verify its SHA-256 checksum and install to
`~/.local/bin` (Windows: `%LOCALAPPDATA%\Programs\wthr`). Set `WTHR_VERSION` to pin a
version or `WTHR_INSTALL_DIR` to choose the directory.

Linux packages (`.deb`, `.rpm`, `.apk`, Arch `.pkg.tar.zst`) are attached to every
[release](https://github.com/tolaniverse/wthr/releases). With Go:

```sh
go install github.com/tolaniverse/wthr/cmd/wthr@latest
```

Update with `wthr update` (or `wthr update --check`). Copies installed by a package
manager are left to that package manager.

## Usage

```sh
wthr -c Lagos                     # current weather
wthr -c Lagos -F                  # -C Celsius, -F Fahrenheit, -K Kelvin (or --unit c|f|k)
wthr -c "Lagos, Nigeria"          # pick the right Lagos
wthr -c 6.45,3.39                 # coordinates

wthr forecast -c Lagos            # 7-day forecast
wthr forecast -c Lagos --days 16  # up to 16 days (or --weeks 1|2)
wthr history -c Lagos --days 30   # observed weather, ending yesterday
wthr history -c Lagos --from 1990-01-01 --to 1990-01-31   # back to 1940

wthr moon                         # phase, computed locally, drawn in pixels
wthr moon -c Lagos                # + moonrise/moonset, hemisphere-correct drawing
wthr moon --date 2027-01-01 --size 30

wthr view -c Lagos                # interactive: Now · Forecast chart · History chart · Moon
```

In `wthr view`: `←/→` or `1-4` switch tabs, `/` changes city, `u` cycles units, `r` refreshes, `q` quits.
On the Moon tab, `[`/`]` step a day, `space` animates the lunar cycle, `0` returns to today.

```sh
wthr config set city "Lagos, Nigeria"   # default city
wthr config set unit f                  # default unit
wthr config path                        # where preferences are stored
```

Preferences are resolved in this order: flags, then `WTHR_CITY` / `WTHR_UNIT` /
`WTHR_EXPERIMENTAL`, then the config file, then defaults.

### Experimental: world map

`wthr view --experimental` (or `wthr config set experimental true`) adds a **Map** tab:
coastlines and country borders drawn in braille, shaded by current temperature or cloud
cover. Hover a country to highlight it; click anywhere to drop a pin, hover the pin for a
quick look, and press `v` for full details. Keys: `o` overlay, `b` borders, `+`/`-` zoom,
`esc` removes the pin.

Map data: [Natural Earth](https://www.naturalearthdata.com) (public domain), embedded at
build time; see `internal/worldmap/gen`.

## Development

```sh
go test ./...
go run ./cmd/wthr -c Lagos
```

Commits follow [Conventional Commits](https://www.conventionalcommits.org). Every push to
`main` runs the tests on Linux, macOS and Windows; if it contains `feat:` / `fix:` /
`feat!:` commits since the last tag, CI tags the next version (minor / patch / major) and
[goreleaser](https://goreleaser.com) publishes the release. See `.goreleaser.yaml` for the
optional Homebrew, Scoop, Nix, winget and AUR channels and the secrets they need.

## License

[MIT](LICENSE)
