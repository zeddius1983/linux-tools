# claude-code

<p>
  <img alt="Ubuntu: tested" src="https://img.shields.io/badge/-tested-brightgreen?logo=ubuntu&logoColor=E95420">
  <img alt="Linux Mint: tested" src="https://img.shields.io/badge/-tested-brightgreen?logo=linuxmint&logoColor=87CF3E">
  <img alt="CachyOS: untested" src="https://img.shields.io/badge/-untested-lightgrey?logo=cachyos&logoColor=00C2A0">
</p>

[Claude Code](https://docs.claude.com/en/docs/claude-code/overview), Anthropic's terminal AI coding assistant, packaged as a Distrobox container.

Installed from the **official native-binary install script** (`https://claude.ai/install.sh`) at image-build time, so each rebuild pulls the latest `claude` release — typically several patch versions ahead of the APT channel.

## Install

```bash
homelab setup claude-code
```

The setup questions can also be answered on the command line, which asks
nothing and runs straight through. `homelab help claude-code` lists the parameters
and their choices; any you leave out take their defaults:

```bash
homelab setup claude-code STATUSLINE=statusline
```

Build time: ~1–2 minutes (downloads the ~240 MB native binary).

During an interactive `homelab setup`, a wizard offers **optional integrations** (see [Status line](#status-line-optional)). Skip it and you get the plain CLI; the wizard is skipped entirely on non-interactive/CLI-piped setups.

## Commands

| Export | Type | Description |
|---|---|---|
| `claude` | `bin` | The Claude Code CLI on the host `PATH` |
| `Claude Code` | `desktop` | Terminal launcher in your app menu |

The container also bundles `git`, `gh` (GitHub CLI), `jq`, `curl`, and `node`/`npx` (Node.js 22 LTS) so Claude Code can run common operations — and launch npx-based MCP servers like [context7](https://github.com/upstash/context7) — without needing extra host tools.

## MCP servers

`npx` is available inside the container, so MCP servers distributed as npx packages work out of the box. For example, to add context7:

```bash
claude mcp add context7 -- npx -y @upstash/context7-mcp
```

The MCP config is written to `~/.claude.json` on the host (shared `$HOME`), and `npx` resolves the server from the container's Node.js install at runtime.

## Status line (optional)

The setup wizard can install a Powerline-style status line into your Claude Code
config, styled after a [starship](https://starship.rs/) prompt using the
**gruvbox dark** palette — rounded end caps, powerline arrows between segments,
24-bit color.

Left group:

| Segment | Shows |
|---|---|
| OS | Glyph for the **host** distro (not the container — see pitfalls) |
| Directory | Path with parent components shortened to one character |
| Git | Branch, `●N` tracked changes, `?N` untracked, `⇡N`/`⇣N` ahead/behind. Turns orange only for *tracked* changes; a clean-but-untracked tree stays green |
| Pull request | `#N` for the open PR on this branch, colored by review state (green approved, red changes-requested, yellow pending). A ctrl-clickable link in terminals that support OSC 8 |

Right group:

| Segment | Shows |
|---|---|
| Model | e.g. `Opus 5` |
| Agent | Subagent name, when running under one |
| Context | Tokens used / window size / percent, green→yellow→red |
| Cache | Hit rate with read/write token counts |
| 5h / 7d | Rate-limit remaining plus a countdown to reset |
| Host | `user@host`, only over SSH or as root |
| Clock | Current time |

Segments with no data are omitted rather than rendered empty.

Enable it by ticking **statusline** in the wizard during `homelab setup claude-code`,
or apply it directly:

```bash
distrobox enter claude-code-box -- claude-code-install --tools statusline
```

What it does (all in the shared `~/.claude/`, so it applies on the host too):

- copies the bundled script to `~/.claude/statusline.sh`
- sets `.statusLine` in `~/.claude/settings.json` to `bash $HOME/.claude/statusline.sh`
  (merged in with `jq` — your other settings are preserved)

If you already have a status line configured, nothing is lost: an existing
`~/.claude/statusline.sh` is copied to `statusline.sh.bak-<timestamp>` if it differs,
and if `settings.json` already points at a *different* status line, the whole file is
backed up to `settings.json.bak-<timestamp>` before we change `.statusLine`.

Untick it (or run `claude-code-install --tools ""`) to remove it again — the script
is deleted and the `.statusLine` entry is dropped, but only if it still points at
our command, so a hand-rolled status line of your own is left alone.

**Font requirement:** the bar uses Nerd Font / Powerline glyphs, so your terminal
must be using a [Nerd Font](https://www.nerdfonts.com/) for the icons to render.
The rounded end caps are  (U+E0B6) and  (U+E0B4); if those show as boxes but
the arrows don't, your font ships the base Powerline set without the extras.

**Changing the palette:** the colors live in one block near the top of
`~/.claude/statusline.sh`, as `R;G;B` triples copied from gruvbox dark. Swap those
values for another palette and every segment follows. Edits there survive until
the next `--tools statusline` run, which backs up your version to
`statusline.sh.bak-<timestamp>` before replacing it.

## Usage

```bash
# Start an interactive session in the current directory
claude

# Continue the last conversation in this dir
claude --continue

# Non-interactive one-shot
claude -p "Explain what this repo does"

# Pick a different model
claude --model claude-sonnet-4-7

# Show version (handy after a rebuild)
claude --version
```

Full options: `claude --help`.

## Config and state

Distrobox shares `$HOME` with the host, so all Claude Code state lives where you'd expect it on the host:

```
~/.claude/                 # config, MCP servers, projects, sessions
~/.claude.json             # main settings file
```

Anything written by `claude` from inside the container shows up on the host immediately, and vice versa. You can read/edit settings outside the container with your normal editor.

## Updating

Rebuild the image to pick up a newer `claude`:

```bash
homelab setup claude-code
```

`setup` is idempotent — it removes the existing box and image first, then rebuilds from scratch. The install script always fetches the latest release.

`claude install latest` from inside the container is **not** the right path here: that writes a binary to `$HOME/.local/share/claude/versions/...` on the host, but the host's `bin:claude` wrapper always invokes the container's `/usr/bin/claude` — so the update would be invisible to the exported command. Use `homelab setup claude-code` instead.

## Shell access

```bash
homelab enter claude-code           # via homelab
distrobox enter claude-code-box   # directly via distrobox
```

Inside the box, `claude` is at `/usr/bin/claude`, and your `$HOME` is the same as on the host.

## Notes

- The APT channel (`downloads.claude.ai/claude-code/apt/stable`) was previously used here but lags the install script by many patch versions; we switched to the install script for that reason.
- Claude Code itself ships as a self-contained native binary and does **not** require Node.js. Node.js 22 LTS is bundled separately solely to provide `npx` for npx-based MCP servers.
