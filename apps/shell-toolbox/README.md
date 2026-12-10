# shell-toolbox

<p>
  <img alt="Ubuntu: tested" src="https://img.shields.io/badge/-tested-brightgreen?logo=ubuntu&logoColor=E95420">
  <img alt="Linux Mint: tested" src="https://img.shields.io/badge/-tested-brightgreen?logo=linuxmint&logoColor=87CF3E">
  <img alt="CachyOS: untested" src="https://img.shields.io/badge/-untested-lightgrey?logo=cachyos&logoColor=00C2A0">
</p>

A **host-only** installer for Zsh and a curated set of modern shell utilities.

Unlike every other app in this repo, nothing runs inside the container at runtime — the Distrobox box is used purely as a portable download/build environment. Zsh is installed on the host via its package manager; all utilities land in `~/.local/bin` as static musl binaries; configuration is written under `~/.config/zsh/`.

## Install

```bash
homelab setup shell-toolbox
```

The setup questions can also be answered on the command line, which asks
nothing and runs straight through. `homelab help shell-toolbox` lists the parameters
and their choices; any you leave out take their defaults:

```bash
homelab setup shell-toolbox TOOLS=fzf,bat,eza,zoxide
```

The interactive wizard (`wizard/00-tools.packages`) lets you pick which tools to install. Re-running is idempotent: deselected tools are removed, selected ones are (re)installed, and the managed config is regenerated.

When upgrading from `zsh-box`, setup automatically removes the obsolete
`zsh-box-box` container and image. Host-installed tools and shared-home data are
preserved, and the installer migrates the managed `.zshrc` source line.

You can also call the installer directly from inside the box:

```bash
shell-toolbox-install --tools "fzf bat eza zoxide starship"
```

After install, set Zsh as your default shell and open a new terminal:

```bash
chsh -s $(which zsh)
```

## Config layout

Configuration is split into a **tool-owned** part and a **user-owned** part so re-runs never clobber your edits:

| Path | Owner | Behavior |
|---|---|---|
| `~/.config/zsh/shell-toolbox.zsh` | **shell-toolbox** | Fully regenerated on every run. Carries a `DO NOT EDIT` header. Holds core options, history, completion, keybindings, plugin sourcing, the `conf.d` loader, and the prompt. |
| `~/.zshrc` | **you** | Written **once** as a thin loader that `source`s `shell-toolbox.zsh`, then never overwritten. Add your own customizations below the source line — they survive re-runs. |
| `~/.config/zsh/conf.d/NN-tool.zsh` | **shell-toolbox** | Per-tool init snippets (aliases, env, `eval "$(tool init zsh)"`), sourced in order by the glob loop in `shell-toolbox.zsh`. Removed automatically when a tool is deselected. |

If you already had a `~/.zshrc` that predates this layout, the installer backs it up to `~/.zshrc.bak.YYYYMMDD-HHMMSS` and appends the single `source` line rather than overwriting your file.

## Storage paths

| Path | Contents |
|---|---|
| `~/.local/bin/` | Tool binaries (`fzf`, `bat`, `eza`, `rg`, `fd`, `delta`, …) |
| `~/.local/share/zsh/plugins/` | `zsh-syntax-highlighting`, `zsh-autosuggestions` (cloned, no plugin manager) |
| `~/.local/share/zsh/completions/` | Generated tool completions (e.g. `_zellij`), autoloaded via `$fpath` |
| `~/.config/zsh/` | `shell-toolbox.zsh` + `conf.d/` fragments |
| `~/.config/starship.toml` | Starship prompt config (`gruvbox-rainbow` preset; written only if absent) |
| `~/.local/state/zsh/history` | Command history |
| `~/.cache/zsh/` | `compinit` dump |

## Included tools

Shell plugins: `zsh-syntax-highlighting`, `zsh-autosuggestions`.

Utilities: `fzf`, `bat`, `eza`, `ripgrep` (`rg`), `fd`, `delta`, `zoxide`, `atuin`, `starship`, `glow`, `tealdeer` (`tldr`), `yazi`, `lazygit`, `ov`, `dust`, `zellij`, `direnv`.

All utilities are downloaded as static musl binaries from their GitHub release pages, so they run on any Linux host regardless of glibc version.

## Notes

- **Host package manager** is used only for Zsh itself (apt / dnf / pacman / zypper, auto-detected from `/etc/os-release`) so the shell registers in `/etc/shells` and `chsh` works.
- **No plugin manager** — plugins are plain `git clone`s sourced directly.
- Re-run `homelab setup shell-toolbox` (or `shell-toolbox-install --tools "…"`) any time to add/remove tools or pull updated binaries.
- `zsh-install` remains available as a compatibility alias for the renamed installer.
- **GitHub rate limit**: the installer resolves the latest releases through the GitHub API, which allows 60 anonymous requests per hour per address. With `GITHUB_TOKEN` or `GH_TOKEN` set on the host (e.g. `export GH_TOKEN=$(gh auth token)` in `~/.zshrc`) it authenticates and gets 5000/hour; the variable passes into the box through `distrobox enter`. The token needs no permissions.
