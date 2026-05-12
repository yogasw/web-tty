# web-tty

Embeddable browser terminal for Go apps. Wraps [gotty](https://github.com/sorenisanerd/gotty) with a Go HTTP handler + a [templ](https://templ.guide) widget you can drop into your own page.

- **Spawn / Stop / Kill** controls with a status indicator
- **Reconnect-loop detection** so a flaky backend doesn't spin the iframe forever
- **Dark / Light / Auto** themes
- **Embeddable** — mount the handler under any prefix, drop the widget into any layout
- Structured logging via `log/slog`

## Requirements

- Go 1.25+
- `gotty` binary on `PATH` (the library spawns it as a subprocess)
- `templ` only needed if you regenerate templates — `terminal_templ.go` is committed

```bash
go install github.com/sorenisanerd/gotty@latest
```

## Install

Pastikan project kamu sudah menjadi Go module. Jika belum, inisialisasi dulu:

```bash
go mod init your-module-name
```

Lalu tambahkan library ini:

```bash
go get github.com/yogasw/web-tty
```

> **Note:** `go get` hanya bisa dijalankan di dalam Go module (direktori yang punya `go.mod`).
> Jika kamu mendapat error _"go.mod file not found"_, jalankan `go mod init` terlebih dahulu.

## Usage

### As a library

```go
package main

import (
	"net/http"

	webtty "github.com/yogasw/web-tty"
)

func main() {
	tty := webtty.New(webtty.Config{
		Prefix: "/tty",   // where you'll mount the handler
		Shell:  "bash",   // default
	})

	// Mount the backend (start/stop/kill/status/ws-proxy)
	http.Handle("/tty/", tty.Handler())

	// Serve the full-page UI at /
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		webtty.TerminalPage("/tty", "dark").Render(r.Context(), w)
	})

	http.ListenAndServe(":8080", nil)
}
```

### Embedded in your own templ layout

The widget is just a `<div>` + scoped styles + script — drop it anywhere.

```templ
package mypage

import webtty "github.com/yogasw/web-tty"

templ DevToolsPage() {
	<!DOCTYPE html>
	<html>
	<body>
		<header>... your app header ...</header>
		<section style="height: 60vh">
			@webtty.TerminalWidget("/tools/tty", "auto")
		</section>
	</body>
	</html>
}
```

Then mount the handler at the matching prefix:

```go
tty := webtty.New(webtty.Config{Prefix: "/tools/tty"})
mux.Handle("/tools/tty/", tty.Handler())
```

### Standalone (Docker)

```bash
git clone https://github.com/yogasw/web-tty.git
cd web-tty
docker build -t web-tty .
docker run -p 8080:8080 web-tty
```

Open <http://localhost:8080>. Append `?theme=light` or `?theme=auto` to switch.

## Configuration

```go
type Config struct {
	Shell     string       // shell to spawn, default "bash"
	GottyBin  string       // path to gotty binary, default "gotty"
	GottyPort int          // gotty listen port, default 8081
	GottyAddr string       // gotty listen addr, default "127.0.0.1"
	Prefix    string       // URL prefix this handler is mounted at, e.g. "/tty"
	Logger    *slog.Logger // defaults to slog.Default()
}
```

## Themes

Both `TerminalPage` and `TerminalWidget` take a theme string:

| Value    | Behavior                                |
|----------|-----------------------------------------|
| `"dark"` | Dark chrome (default)                   |
| `"light"`| Light chrome                            |
| `"auto"` | Follows `prefers-color-scheme` from OS  |

Theme controls the wrapper (header, buttons, status, placeholder). The terminal contents themselves are rendered by gotty/xterm.js — change those via a gotty config file if needed.

## HTTP endpoints

All under your mount prefix (e.g. `/tty`):

| Method | Path        | Purpose                                    |
|--------|-------------|--------------------------------------------|
| POST   | `/start`    | Spawn gotty, blocks until it's ready       |
| POST   | `/stop`     | Stop the gotty process                     |
| POST   | `/kill`     | Same as stop (separate route for UI clarity) |
| GET    | `/status`   | `running` or `stopped`                     |
| GET/WS | `/...`      | Reverse proxy / WebSocket proxy to gotty   |

## JavaScript controls

The widget exposes two globals so you can wire the buttons from your own UI if you like:

```javascript
wttyToggle();  // start if stopped, stop if running
wttyKill();    // kill current session
```

## How it works

1. Library spawns `gotty bash` on `127.0.0.1:8081` with `--reconnect`
2. Your app exposes `/tty/*` which proxies HTTP and WebSocket (with subprotocol forwarding) to gotty
3. The widget iframe loads `/tty/`, gotty's xterm.js connects via WebSocket, and you have a terminal
4. If the WS keeps dropping, the widget detects the iframe-reload storm and stops at 3 attempts so the browser doesn't hammer the backend

## License

MIT
