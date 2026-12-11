# sliver-tui

A fast, full-screen terminal UI for operating a [Sliver](https://github.com/BishopFox/sliver)
C2 server over its mTLS gRPC operator API. Built because the stock multiplayer
console is line-oriented; this gives you a live dashboard of sessions, beacons,
jobs and builds with vim-style navigation.

Targets Sliver **v1.7.9**.

## Features

- **Tabs** (`1`–`7` / `tab`): Sessions, Beacons, Jobs, Implants, Loot, Operators, Events
- **Live events** streamed from the server as toasts and into an event log
- **Auto-refresh** every 5s plus on every server event
- **Sessions**: info panel, run a command (`x`), remote `ls` (`l`)
- **Beacons**: task history with state
- **Jobs**: start `mtls` / `https` / `dns` / `wg` listeners (`n`), kill (`K`)
- **Implants**: build list and a generate form (`n`)
- **Command palette** (`:`) and per-table filter (`/`)
- **Help overlay** (`?`)

## Build

```sh
go build -o sliver-tui .
```

## Run

By default it loads the first `*.cfg` in `~/.sliver-client/configs`:

```sh
./sliver-tui
```

Or point it at an operator config explicitly:

```sh
./sliver-tui -config /path/to/operator.cfg
```

The config is a standard Sliver operator profile (from
`sliver-server operator --name <op> --lhost <host> --save <file>`), containing
the mTLS certificate material and auth token.

## Keys

| Key | Action |
|-----|--------|
| `1`–`7`, `tab`, `h`/`l` | switch tab |
| `↑`/`↓`, `j`/`k` | move selection |
| `enter` | open session detail / beacon tasks |
| `x` | execute command (session detail) |
| `l` | remote `ls` (session detail) |
| `i` | session info (session detail) |
| `n` | new: generate implant / start listener |
| `K` | kill selected job |
| `r` | refresh now |
| `/` | filter current table |
| `:` | command palette |
| `?` | help |
| `esc` | back / cancel |
| `q`, `ctrl+c` | quit |

## Layout

- `internal/client` — gRPC/mTLS wrapper over the Sliver operator API
- `internal/tui` — Bubble Tea model, views and forms
- `main.go` — config discovery and startup

See [DESIGN.md](DESIGN.md) for architecture notes.
