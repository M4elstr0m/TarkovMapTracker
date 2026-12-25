# Tarkov Map Tracker — localhost browser / Linux fork companion

This directory is a clean-room backend + Wails-v3 browser bridge that serves the **original TarkovMapTracker Wails frontend 1:1 in a browser** on Windows or Linux. The upstream GitHub repository only ships a compiled `TarkovMapTracker.exe`; the UI assets are embedded inside it and are served here unchanged.

The goal: keep using the app on Windows if you want, but also run the same UI as a localhost web app on Linux. For the Moonlight setup, Windows watches the game's screenshots and pushes coordinates to the Linux instance over HTTP; the Linux browser opens the map on `http://127.0.0.1:17321/`.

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

### Windows only (same as the original, in a browser)

```powershell
tmt-windows.exe --watch "C:\Users\YOU\Documents\Escape from Tarkov\Screenshots"
```

Opens `http://127.0.0.1:17321/`. The original `TarkovMapTracker.exe` still works as before.

### Linux with local / mounted screenshots

```bash
./tmt-linux --watch "/mnt/windows/Escape from Tarkov/Screenshots" --map interchange
```

The watcher accepts either `…\Escape from Tarkov\Screenshots` or its parent `…\Escape from Tarkov` folder. It only reads PNG filenames (Tarkov writes `x, y, z_qx, qy, qz, qw_time (n).png` into the filename); image contents are never opened or uploaded.

## Moonlight / two-machine setup (Windows host + Linux client)

Moonlight does not forward host `localhost` to the client. Use one of these transports:

### A. Windows pushes to Linux over the LAN (simplest)

Windows host (game + watcher only; no UI):

```powershell
tmt-windows.exe --no-server --watch "C:\Users\YOU\Documents\Escape from Tarkov\Screenshots" ^
  --push http://192.168.1.50:17321 --token CHANGE_ME
```

Linux client (Moonlight + map UI):

```bash
./tmt-linux --no-watch --listen 0.0.0.0:17321 --token CHANGE_ME
```

Open `http://127.0.0.1:17321/` on Linux. Select the map in the UI; the Linux process owns the map selection. Allow TCP 17321 in Windows Firewall (or restrict the rule to the Linux IP). Without `--token`, anyone on the LAN can post fake positions to `/api/ingest`.

### B. Keep the Linux endpoint on loopback only (SSH reverse tunnel)

On Linux, with an SSH server on the Windows host:

```bash
ssh -N -R 17321:127.0.0.1:17321 YOU@WINDOWS_HOST
```

Then run the Linux app bound to loopback and the Windows watcher pushing to its own `127.0.0.1`:

```bash
# Linux
./tmt-linux --no-watch --listen 127.0.0.1:17321 --token CHANGE_ME
```

```powershell
# Windows
tmt-windows.exe --no-server --watch "C:\Users\YOU\Documents\Escape from Tarkov\Screenshots" ^
  --push http://127.0.0.1:17321 --token CHANGE_ME
```

The OpenSSH reverse tunnel forwards Windows `127.0.0.1:17321` to the Linux app's `127.0.0.1:17321`. This is the literal "data over localhost" variant.

### C. Shared screenshots folder (no Windows process)

Mount the Windows screenshots folder over SMB on Linux and run only the Linux app with `--watch`. No network API is involved.

### Windows + Linux on the same machine (VM/WSL)

- WSL2: run the Linux app in WSL and Windows pushes to `http://127.0.0.1:17321` (WSL localhost forwarding), or simply `--watch /mnt/c/Users/YOU/Documents/Escape from Tarkov/Screenshots`.
- VM with port forwarding: forward host `127.0.0.1:17321` to guest `17321` and push from the guest to `http://127.0.0.1:17321`.

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--listen` | `127.0.0.1:17321` | UI/API listen address; use `0.0.0.0:17321` for LAN push |
| `--watch` | saved config | Screenshots directory (or its parent `Escape from Tarkov`) |
| `--map` | saved config | Initial map name (e.g. `customs`, `interchange`, `woods`) |
| `--push` | off | Forward each new screenshot filename to another instance (`http://host:17321`) |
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

## License / fork caveat

Upstream `TarkovMapTracker` is licensed **CC BY-NC-ND 4.0** (NoDerivatives) and publishes no source code. This fork:

- reuses the frontend assets extracted from the user's own `TarkovMapTracker.exe` for personal, noncommercial, local use;
- implements a new backend and browser bridge in this directory;
- uses map assets from [the-hideout/tarkov-dev-svg-maps](https://github.com/the-hideout/tarkov-dev-svg-maps) (CC BY-NC-SA 4.0) and POI data from tarkov.dev.

Because the upstream license is NoDerivatives and the source is unavailable, **do not submit this as an upstream PR or redistribute a modified package without M4elstr0m's permission**. If you want to contribute upstream, the clean path is to ask the author to open-source the backend (or publish just the binding layer) first. Not affiliated with Battlestate Games; use at your own risk, same as upstream.
