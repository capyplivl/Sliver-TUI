# sliver-tui

Terminal UI for [Sliver](https://github.com/BishopFox/sliver) C2 (v1.7.9).

## Build & run

```sh
go build -o sliver-tui .
./sliver-tui -config /path/operator.cfg
```

Without `-config` it loads the first `*.cfg` in `~/.sliver-client/configs`. Full-screen TUI; needs a real terminal and reachability to the operator gRPC endpoint.

## Features

Seven tabs: **Sessions · Beacons · Jobs · Implants · Loot · Operators · Events**

- Sessions: info, run a command, remote `ls`
- Beacons: task history
- Jobs: start a listener (mtls/https/dns/wg), kill
- Implants: build list + builder (OS/arch/format, beacon, obfuscate/evasion/debug, C2, save to disk)
- Loot / Operators: listing
- Events: live server event log + toasts, auto-refresh every 5s

## Keys

| Key | Action |
|---|---|
| `1`–`7`, `tab`, `h`/`l` | switch tab |
| `j`/`k`, arrows | move |
| `enter` | session detail / beacon tasks |
| `x` | run a command (session detail) |
| `l` | remote ls (session detail) |
| `i` | session info |
| `n` | new: build implant / start listener |
| `K` | kill job |
| `r` | refresh |
| `/` | filter table |
| `:` | command palette |
| `?` | help |
| `esc` | back |
| `q`, `ctrl+c` | quit |
