# antigravity-app

<p>
  <img alt="Ubuntu: tested" src="https://img.shields.io/badge/-tested-brightgreen?logo=ubuntu&logoColor=E95420">
  <img alt="Linux Mint: tested" src="https://img.shields.io/badge/-tested-brightgreen?logo=linuxmint&logoColor=87CF3E">
  <img alt="CachyOS: untested" src="https://img.shields.io/badge/-untested-lightgrey?logo=cachyos&logoColor=00C2A0">
</p>

Google's Antigravity desktop application (Antigravity 2.0), an Electron app for
orchestrating parallel AI agents across projects. Packaged from Google's official
Linux release tarballs in an `ubuntu:24.04` Distrobox container with a release
version picker and dashboard update notifications.

## Install

```bash
homelab setup antigravity-app
homelab setup antigravity-app AGY_APP_RELEASE=2.39.0   # pin a specific release
```

## What you get

| Entry | What it does |
|---|---|
| **Antigravity App** (menu) | Launches the Antigravity desktop app |
| `antigravity-app` (host `PATH`) | Launches the desktop app from a terminal |

```bash
antigravity-app          # launch the Antigravity desktop app
```

## Persistent storage

`$HOME` is shared with the host, so sign-in state, settings, skills, rules, and
conversations survive rebuilds:

- `~/.config/Antigravity/` — Electron application state
- `~/.gemini/antigravity/` — shared skills, rules, plugins, and conversations

## Notes

- Supports `amd64` (`linux-x64`) and `arm64` (`linux-arm`) architectures.
- The launcher passes `--no-sandbox` because rootless Podman containers cannot
  use Electron's SUID `chrome-sandbox`.
- Electron apps escape the container cgroup over the session bus; `homelab setup`
  and `homelab rm` stop lingering processes automatically via `stop_box_processes`.
- Rebuild with `homelab setup antigravity-app` (or select a new version in the
  dashboard) to upgrade cleanly.
