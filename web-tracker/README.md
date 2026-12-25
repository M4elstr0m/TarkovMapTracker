# Tarkov Map Tracker — localhost browser / Linux fork companion

This directory is a clean-room backend + Wails-v3 browser bridge that serves the **original TarkovMapTracker Wails frontend 1:1 in a browser** on Windows or Linux. The upstream GitHub repository only ships a compiled `TarkovMapTracker.exe`; the UI assets are embedded inside it and are served here unchanged.

The goal: keep using the app on Windows if you want, but also run the same UI as a local web app on Linux. For the Moonlight setup, Windows watches the game's screenshots and Tarkov game logs, pushing map switches and coordinates to the Linux instance over the LAN or localhost; the Linux browser opens the map on the printed local URL (default `http://127.0.0.1:17321/`).

## Security model: router-local only, no UPnP

"Local" means loopback or the private network behind your router — never the public internet.

- Without `--browser`, the executable launches the regular `TarkovMapTracker.exe` UI and starts no server. With `--browser`, the browser app's default `--listen` is `0.0.0.0:17321` so another device on your LAN can reach the map UI. Wildcard (`0.0.0.0`, `::`), loopback, and private LAN listen addresses are accepted; public literals and hostnames are rejected.
- `--push` targets are restricted to loopback/private LAN addresses. Redirects are not followed, and URL credentials are rejected.
- The HTTP server rejects requests whose remote address, `Host` header, or `Origin` header is not loopback/private LAN. This blocks public traffic even if the router has an accidental port forward, and blocks browser DNS-rebinding/CSRF. If you want the strictest bind, pass `--listen 127.0.0.1:17321` or `--listen 192.168.1.50:17321`.
- There is **no UPnP, NAT-PMP, IGD discovery, port mapping, or firewall configuration code**. The app never asks the router to open a port and never configures your router.
- For a cross-router or untrusted network, use an SSH tunnel or a shared mounted folder; never port-forward the app on your router.

## Why 1:1 browser rendering works

The Wails v3 frontend runtime included in the app bundle already knows how to talk to a backend over plain HTTP:

- Binding calls `POST /wails/runtime` with `{object, method, args}` (e.g. `methodID` for `FetchConfig`, `FetchCurrentMapPOIs`, …).
- Backend events are delivered through `window._wails.dispatchWailsEvent`.

`web/index.html` is the original HTML with one injected script, `web/wails-shim.js`, which:

1. sets the Wails environment object the native window normally injects;
2. pumps `/wails/events` (SSE) into `window._wails.dispatchWailsEvent`;
3. paints the native window's `#1a1a1a` background and gives `.map-view` the size its wrapper expects.

All frontend JS/CSS/SVG/PNG files under `web/assets/` are byte-for-byte copies of the assets extracted from `TarkovMapTracker.exe`. The Go backend implements the upstream `backend/client.App` binding method IDs (FNV-1a hashes of `github.com/M4elstr0m/TarkovMapTracker/backend/client.App.<Method>`), so no frontend code was rewritten.

## Build

Go 1.22+; standard library only.

```bash
cd web-tracker
go build -o tmt-linux .
GOOS=windows GOARCH=amd64 go build -o tmt-windows.exe .
```

## Run

### Default mode on Windows (regular TarkovMapTracker.exe UI)

With no flags, `tmt-windows.exe` launches the original `TarkovMapTracker.exe` placed beside it (or in the current/parent directory) and exits. Browser-only flags require `--browser`.

### Browser app on Windows (`--browser`)

```powershell
tmt-windows.exe --browser --watch "C:\Users\YOU\Documents\Escape from Tarkov\Screenshots"
```

Opens the original Wails frontend in a browser tab (the app prints the exact URL). With `--browser` the default listen is `0.0.0.0:17321`; pass `--listen 127.0.0.1:17321` for localhost only.

### Browser app on Linux (`--browser`)

```bash
./tmt-linux --browser --watch "/mnt/windows/Escape from Tarkov/Screenshots" --map interchange
```

The watcher accepts either `…\Escape from Tarkov\Screenshots` or its parent `…\Escape from Tarkov` folder. It only reads PNG filenames (Tarkov writes `x, y, z_qx, qy, qz, qw_time (n).png` into the filename); image contents are never opened or uploaded.

### Browser/LAN mode (`--browser`)

Without `--browser`, the executable launches the regular `TarkovMapTracker.exe` desktop UI (Windows only). Pass `--browser` to enable the browser/LAN app built here:

- serves the original Wails UI in a browser tab;
- default listen becomes `0.0.0.0:17321` (still loopback/private-LAN only, no UPnP);
- game-log map auto-detection is enabled (and may be disabled with `--no-logs`);
- screenshot watching, manual map selection, push, and the web UI work as described below.

### Automatic map detection (Tarkov game logs, `--browser` only)

With `--browser`, the app tails Tarkov's newest `Logs\log_*\application.log` and switches the active map automatically when the game reports a raid location:

- Windows auto-discovers the Logs folder like other companion tools: environment `TARKOV_LOGS_PATH`, Uninstall registry `InstallLocation\Logs`, `%LOCALAPPDATA%\Battlestate Games\...\Logs`, Documents, standard Battlestate/Steam install paths, and other fixed drives.
- Linux/mounted logs: pass `--logs "/path/to/EFT/Logs"` or set `TARKOV_LOGS_PATH` (can be the Logs root, a `log_*` folder, or `application.log`).
- Picks the newest `application*.log` across all `log_*` directories by file modification time (including rotated `application_000.log` and non-zero-padded folder times such as `log_2026.12.25_7-47-45_...`). `--logs` may point to the `Logs` root, a specific `log_*` session folder, or `application.log`.
- Recognizes Tarkov's timestamp-prefixed log filenames such as `2026.12.25_7-47-45_1.3.5.1.49322 application_000.log` as well as plain `application.log`.
- Parses any map `Location:` value in the application log (such as `TRACE-NetworkGameCreate ... Location: bigmap` or `LocationLoaded ... Location: Interchange`) and PvE `[Transit] ... Locations:bigmap -> woods` (last entry is the current map).
- Internal IDs map to the bundled UI maps: `bigmap`→customs, `factory4_day`/`factory4_night`→factory, `shopping_mall`→interchange, `laboratory`/`labs`→labs, `rezervbase`→reserve, `tarkovstreets`/`city`→streets, `sandbox`/`sandbox_high`→groundzero, plus shoreline, lighthouse, woods, labyrinth, terminal.
- In Windows→Linux push mode the detected map is pushed before the screenshot, and `/api/ingest` accepts map-only `{"map":"customs"}` updates.
- Disable with `--no-logs` if you prefer manual map selection.

## Moonlight / two-machine setup (Windows host + Linux client, same router)

Moonlight does not forward host `localhost` to the client, and this app is not reachable from outside your router. Use one of these LAN-local transports:

### A. Windows pushes to Linux over the private LAN (simplest)

Linux client (Moonlight + map UI). With `--browser`, the default listen address is `0.0.0.0:17321`; use the Linux machine's private LAN IP from the Windows side, for example `192.168.1.50`:

```bash
./tmt-linux --browser --no-watch --no-logs --token CHANGE_ME
```

Windows host (game + watcher only; no UI):

```powershell
tmt-windows.exe --browser --no-server --watch "C:\Users\YOU\Documents\Escape from Tarkov\Screenshots" ^
  --push http://192.168.1.50:17321 --token CHANGE_ME
```

Open `http://192.168.1.50:17321/` on Linux (the app prints the exact URL). The Linux process owns the map; map switches are detected from Tarkov's game logs on Windows and pushed automatically. The connection stays inside the private LAN; the app never uses UPnP and rejects public remote addresses and public Host/Origin headers. If the Linux host has a local firewall, allow TCP 17321 only from your LAN/Windows host. Windows may prompt to allow the app on Private networks — allow Private only, never Public.

### B. SSH local port forwarding (loopback only)

If you do not want the app listening on a LAN address at all, run this on the Windows host and keep the Linux app on loopback:

```powershell
ssh -N -L 17321:127.0.0.1:17321 YOU@LINUX_HOST
```

```bash
# Linux
./tmt-linux --no-watch --listen 127.0.0.1:17321 --token CHANGE_ME
```

```powershell
# Windows
tmt-windows.exe --no-server --watch "C:\Users\YOU\Documents\Escape from Tarkov\Screenshots" ^
  --push http://127.0.0.1:17321 --token CHANGE_ME
```

### C. Shared screenshots folder (no Windows process)

Mount the Windows screenshots folder over SMB on Linux and run only the Linux app with `--watch`. No network API is involved.

### Windows + Linux on the same machine (VM/WSL)

- WSL2: run the Linux app in WSL and Windows pushes to `http://127.0.0.1:17321` (WSL localhost forwarding), or simply `--watch /mnt/c/Users/YOU/Documents/Escape from Tarkov/Screenshots`.
- VM with private/loopback port forwarding: forward host `127.0.0.1:17321` to guest `127.0.0.1:17321` and push from the guest to `http://127.0.0.1:17321`.

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--browser` | off | Launch the browser/LAN app instead of the regular `TarkovMapTracker.exe` UI; defaults to listen `0.0.0.0:17321` and game-log map auto-detection |
| `--listen` | `0.0.0.0:17321` (with `--browser`) | UI/API listen address: wildcard, loopback or private LAN IP (e.g. `0.0.0.0:17321`, `127.0.0.1:17321`, `192.168.1.50:17321`); public values rejected |
| `--watch` | saved config | Screenshots directory (or its parent `Escape from Tarkov`) |
| `--map` | saved config | Initial map name (e.g. `customs`, `interchange`, `woods`) |
| `--logs` | `$TARKOV_LOGS_PATH` / auto on Windows | Tarkov Logs directory or `application.log` for automatic map detection (`--browser` only) |
| `--no-logs` | off | Disable automatic map detection from Tarkov game logs (`--browser` only) |
| `--push` | off | Forward each new screenshot/map update to another loopback/private LAN instance (`http://127.0.0.1:17321` or `http://192.168.1.50:17321`) |
| `--token` | `$TMT_TOKEN` | Require `X-TMT-Token` / `?token=` on `/api/ingest`; also used by `--push` |
| `--data-dir` | user config dir | Where `config.json` and `pins.json` live |
| `--poll` | `250ms` | Screenshot folder poll interval |
| `--no-open` | off | Do not launch a browser on startup |
| `--no-server` | off | Watcher only; requires `--push` |
| `--no-watch` | off | Server only; do not watch the screenshots folder |
| `--version` | — | Print version |

Default data locations:

- Linux: `~/.config/tarkov-map-tracker/` (`$XDG_CONFIG_HOME` respected)
- Windows: `%AppData%\tarkov-map-tracker\`

## HTTP endpoints

| Endpoint | Purpose |
| --- | --- |
| `GET /` | Original frontend (index.html + `/wails-shim.js` injected) |
| `GET /assets/*` | Original frontend assets (maps, icons, bundle, CSS) |
| `POST /wails/runtime` | Wails v3 binding calls (`object=0, method=0` → binding dispatch) |
| `GET /wails/events` | SSE stream of `{name, data}` Wails events |
| `POST /api/ingest` | Push a screenshot filename or explicit `{x,y,z,qx,qy,qz,qw,time,map}` |
| `GET /healthz` | `ok` |

## Behaviour notes

- **Coordinate math** matches the original backend: screenshot filename parser, quaternion yaw, map bounds and the per-map `coordinates_rotation` (90/180/270) projection. Example from the upstream Interchange screenshot: world `(7.86, -27.57)` on an 800×600 map views projects to pixel `(459.02, 287.47)` with heading rotation `-74.71°`; this matches the original's formula.
- **Events emitted**: `tmt:map:player-change`, `tmt:map:time-change`, `tmt:map:map-change`, `tmt:map:fetch-pois`.
- **Custom pins** use the original ping panel (world coordinates as on tarkov.dev), persisted in `pins.json`, and are returned from `FetchCurrentMapPOIs` as POIs of type `custom`.
- **Auto update popup** is disabled (`is_latest: true`) because this build is not an official release.
- **OS actions** (`Open screenshots folder`, `Open logs folder`, `Open URL`) open on the machine running the server (`explorer.exe`, `open`, `xdg-open`). In headless environments they log and return success.
- **Clearing preferences on exit** is honoured when the process exits cleanly (Ctrl+C / shutdown binding).
- **Single player only**: upstream's friendly-player fields are accepted in config but only the self player is produced.
- **Screenshot watching** polls the folder (works on local disks, SMB/NFS mounts and Wine prefixes). The newest existing Tarkov screenshot is loaded on startup, like the original's last-modified-file scan.
- **Router-local networking**: with `--browser`, the default listener is `0.0.0.0:17321` for LAN reachability, while push validation restricts targets to loopback/private LAN and request handling rejects public remote/Host/Origin values; no UPnP/NAT-PMP/IGD/port-mapping libraries or calls exist in this codebase. Cross-machine Moonlight setups use the private LAN, an SSH loopback tunnel, or a shared folder — never a router port forward.

## License / fork caveat

Upstream `TarkovMapTracker` is licensed **CC BY-NC-ND 4.0** (NoDerivatives) and publishes no source code. This fork:

- reuses the frontend assets extracted from the user's own `TarkovMapTracker.exe` for personal, noncommercial, local use;
- implements a new backend and browser bridge in this directory;
- uses map assets from [the-hideout/tarkov-dev-svg-maps](https://github.com/the-hideout/tarkov-dev-svg-maps) (CC BY-NC-SA 4.0) and POI data from tarkov.dev.

Because the upstream license is NoDerivatives and the source is unavailable, **do not submit this as an upstream PR or redistribute a modified package without M4elstr0m's permission**. If you want to contribute upstream, the clean path is to ask the author to open-source the backend (or publish just the binding layer) first. Not affiliated with Battlestate Games; use at your own risk, same as upstream.
