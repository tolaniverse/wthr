# wthr

Weather in your terminal, powered by [wttr.in](https://wttr.in) and [Open-Meteo](https://open-meteo.com).

Current conditions come from wttr.in; forecasts, history and place lookup come from Open-Meteo.

> Early development. See [PROJECT.md](PROJECT.md) for the roadmap.

## Install

```sh
go install github.com/tolaniverse/wthr/cmd/wthr@latest
```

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

## Development

```sh
go test ./...
go run ./cmd/wthr -c Lagos
```

Commits follow [Conventional Commits](https://www.conventionalcommits.org): pushes to
`main` will be versioned and released automatically from `feat:` / `fix:` / `feat!:` commits.
