# Wthr

A simple cli application to display weather. It is built on top of the [wttr.in](https://wttr.in) APIs.

## Features

- view weather for a particular city
- forecast for days
- display temperature based on users preferences e.g wthr --city Lagos -(f | c | k) fahrenheit, celsius or kelvin
- A lightweight job or server that pulls daily weather updates and have a guide for the user to setup notifications with [hark](https://ryan.ceo/blog/building-hark-interactive-agent-workflows)

## Nice-To-Have

- a pixel maps and area coverage of the weather on a particular location
- a pixel view of moon cycle

## Cli codex

```sh
# wthr check for a location
wthr -c Lagos

# wthr check with a particular temp
wthr -c Lagas -f

# wthr forecast
wthr -c Lagos -(days | weeks | months) 3

# wthr moon cycle
wthr moon -c Lagos

# wthr view map | charts | historicals | moon cycle animated TUI
wthr view

# wthr toggle experimental feature
wthr --experimental

# wthr update
wthr update
```

## Tech Stack & Libraries

- jj
- Golang
- bubbletea
- spf13 + charm.land/fang
- bloomfc for chat

Tests are minimal and no flaky tests.

## Versioning

- 0 . 0 . 0
  |   |   |
  |   |   |_____patches
  |   |______minor release
  |_____major realase

CI JOB uses goreleaser

main branch is trigger for CI JOB.
install.sh needs to be added
with curl to raw.githubusercontent url

support for windows, linux(nix, debian, aur, freebsd) and macos
