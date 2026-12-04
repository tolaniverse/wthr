# wthr

Weather in your terminal, powered by [wttr.in](https://wttr.in) and [Open-Meteo](https://open-meteo.com).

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
