# sliver-tui — design

A terminal UI for driving a Sliver C2 server. The stock multiplayer console is
line-oriented; this is a full-screen, keyboard-driven dashboard over the same
gRPC operator API.

## Stack
- Go
- Bubble Tea (Elm-style TUI runtime) + Bubbles widgets + Lip Gloss styling
- Sliver's own protobuf/gRPC client bindings (v1.7.9) and mTLS transport

## Architecture
- `internal/client` — thin wrapper over `rpcpb.SliverRPCClient`. Every call owns
  its context/timeout; the UI never touches gRPC directly. The event stream is
  relayed onto a channel.
- `internal/tui` — one root `Model` with a `mode` state machine. List tabs share
  a single table widget rebuilt on tab switch / data refresh. Overlays (help,
  palette, forms) render on top.
- `main.go` — config discovery, connect, launch.

## Data flow
- A 5s tick plus every server event triggers a background refresh command.
- All RPCs run inside `tea.Cmd` goroutines and return as messages, so the render
  loop never blocks on the network.

## Feature map
- Tabs: Sessions, Beacons, Jobs, Implants, Loot, Operators, Events.
- Sessions: info panel, execute, remote `ls`.
- Beacons: task history.
- Jobs: start mtls/https/dns/wg listeners, kill.
- Implants: build list, generate form.
- Global: command palette, per-table filter, live event toasts, help overlay.
