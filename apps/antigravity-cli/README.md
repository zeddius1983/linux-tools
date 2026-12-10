# antigravity-cli

<p>
  <img alt="Ubuntu: tested" src="https://img.shields.io/badge/-tested-brightgreen?logo=ubuntu&logoColor=E95420">
  <img alt="Linux Mint: tested" src="https://img.shields.io/badge/-tested-brightgreen?logo=linuxmint&logoColor=87CF3E">
  <img alt="CachyOS: untested" src="https://img.shields.io/badge/-untested-lightgrey?logo=cachyos&logoColor=00C2A0">
</p>

Google's Antigravity CLI (`agy`), installed from official GitHub Releases
(`google-antigravity/antigravity-cli`) in an `ubuntu:24.04` Distrobox container.
Includes a release version picker with release notes and update notifications in
the dashboard, plus `gh`, `git`, and `jq`.

## Install

```bash
homelab setup antigravity-cli
homelab setup antigravity-cli AGY_CLI_RELEASE=1.5.26               # pin a specific release
homelab setup antigravity-cli STATUSLINE=statusline                # enable Gruvbox Powerline status line
```

## Optional integrations

The setup wizard (`01-statusline.packages`, or `STATUSLINE=statusline`) can
install a Gruvbox Dark Powerline status line into `~/.gemini/antigravity-cli/`:

- Installs `~/.gemini/antigravity-cli/statusline.sh` (host OS icon, directory,
  git status, cached GitHub PR status as a clickable OSC 8 link, model,
  agent/mode, context window, cache hit rate, separate `5h` and `7d` quota
  remaining + reset countdowns matching `claude-code` and `codex-cli`, and
  clock).
- Sets `statusLine` in `~/.gemini/antigravity-cli/settings.json` (backing up any
  existing custom script or `statusLine` config first).
- Untick it in the wizard (or pass `STATUSLINE=none`) to remove it cleanly.

If you previously installed the legacy `antigravity` box, `homelab setup antigravity-cli`
automatically removes the obsolete `antigravity-box` and its image while keeping
your shared `$HOME` configuration intact.

## What you get

| Entry | What it does |
|---|---|
| `agy` (host `PATH`) | The Antigravity CLI |
| **Antigravity CLI** (menu) | Opens `agy` in a terminal window |

```bash
agy                      # interactive session in the current directory
agy --version            # print installed CLI version
agy -r <conversation>    # resume a previous conversation
```

## Persistent storage

`$HOME` is shared with the host, so configuration, credentials, skills, and
conversation state survive rebuilds:

- `~/.gemini/antigravity-cli/settings.json` — CLI settings
- `~/.gemini/antigravity/` — shared skills, rules, plugins, and conversation data

## Notes

- Supports `amd64` (`x64`) and `arm64` architectures.
- Commands `agy` runs execute inside `antigravity-cli-box`, not on the host.
- Rebuild with `homelab setup antigravity-cli` (or select a new version in the
  dashboard) to upgrade cleanly.
