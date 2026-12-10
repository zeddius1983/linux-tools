# homelab

Install Linux apps into [Distrobox](https://distrobox.it/) containers and use them as if they were installed normally — same entry in your application menu, same command on your `PATH` — while the host stays clean. Each app is one directory in `apps/`, and one command sets it up.

![The homelab dashboard: category tabs, the app table, and the selected app's README beside it](docs/images/dashboard.png)

## Quick start

You need [Distrobox](https://distrobox.it/#installation) and [Podman](https://podman.io/docs/installation) on the host (Docker works too).

```bash
curl -fsSL https://raw.githubusercontent.com/zeddius1983/homelab/main/install.sh | bash
source ~/.bashrc     # or ~/.zshrc
tools                # open the dashboard
```

That installs the latest release into `~/.local/share/homelab` and puts
`homelab` on your `PATH`. `homelab update` moves you to the next release;
`homelab update --version v2026.09.1` installs (or goes back to) a specific one.

Prefer a clone — which is what you want if you plan to add an app:

```bash
git clone https://github.com/zeddius1983/homelab.git
cd homelab
./homelab.sh install   # symlink `homelab` into ~/.local/bin, add shell completion, build the dashboard
source ~/.bashrc     # or ~/.zshrc
tools
```

Move with `↑`/`↓`, switch category with `tab`, press **⏎** to install the selected app, and `?` for the full key list. Prefer the command line? `homelab setup claude-code` does the same thing.

Click a web link in the app's README panel to open it in your default browser.

The first setup of an app pulls a base image and builds it, so give it a few minutes. When it finishes, the app is in your application menu and its commands are on your `PATH` — `claude`, `codex`, `nvtop`, whatever that app exports.

## What a setup looks like

Apps with choices ask them first. Nothing is built, removed or installed until you confirm on the last screen.

**1. Pick what goes in the box.** Ticked is what will be there when the run finishes — unticking something already installed removes it.

![A wizard page with a checklist of development tools](docs/images/wizard-tools.png)

**2. Pick a version, and see what changed.** Release pickers list the upstream releases with their dates and show the selected release's GitHub notes beside them (`PgDn`/`PgUp` scrolls).

![A wizard page listing FastFlowLM releases with the selected release's notes beside them](docs/images/wizard-release.png)

**…and see when there is a newer one.** Once an app with a release picker is installed, the dashboard checks in the background (cached for six hours) whether the picker now offers a newer version. If it does, the app's IMAGE column shows `↑`, the footer shows `v1.2.0 → v1.4.0`, and the side panel opens on the release notes of every version in between instead of the README (`n` switches between the two). Versions are compared only within the track you installed from: a stable install isn't offered alphas, and `master`/`nightly` installs aren't compared at all.

**3. Review, then go.** The last screen spells out what will be added, what will be removed, and the command it is about to run.

![The review screen listing three tools to install before the run starts](docs/images/wizard-review.png)

## Apps

`homelab setup <name>` installs any of these. Names linked below have their own docs page with usage, storage paths and GPU notes.

Each docs page opens with compatibility badges saying which distros that app has
actually been run on — the distro's logo, then the verdict. They show as badges
here on GitHub and as coloured pills in the dashboard's README panel:

<p>
  <img alt="Ubuntu: tested" src="https://img.shields.io/badge/Ubuntu-tested-brightgreen?logo=ubuntu&logoColor=E95420">
  <img alt="Linux Mint: tested" src="https://img.shields.io/badge/Linux_Mint-tested-brightgreen?logo=linuxmint&logoColor=87CF3E">
  <img alt="CachyOS: tested" src="https://img.shields.io/badge/CachyOS-tested-brightgreen?logo=cachyos&logoColor=00C2A0">
  <img alt="CachyOS: untested" src="https://img.shields.io/badge/CachyOS-untested-lightgrey?logo=cachyos&logoColor=00C2A0">
</p>

Most apps here are developed and tested on **Ubuntu-family** hosts, Linux Mint in
particular. New integrations awaiting hardware testing carry grey badges until
they have been run on the corresponding distro. A green **CachyOS** badge means the
app has also been exercised on an Arch-family host; a grey one means it has not —
it may well work, but nothing is promised. Nothing is deliberately Ubuntu-only, so
reports from other distros are welcome.

### AI / LLM

| App | What it is |
|---|---|
| [`chatgpt`](apps/chatgpt/README.md) | OpenAI's ChatGPT desktop app (preview), with Codex built in |
| [`comfyui`](apps/comfyui/README.md) | Node-based UI for image and video generation (AMD or NVIDIA) |
| [`fastflowlm`](apps/fastflowlm/README.md) | LLM runtime for the AMD Ryzen AI NPU |
| [`llama-cpp`](apps/llama-cpp/README.md) | llama.cpp inference engine (ROCm 7.2, ROCm 10 or NVIDIA CUDA, plus Vulkan) |
| [`lmstudio`](apps/lmstudio/README.md) | LM Studio desktop app (AMD or NVIDIA) |
| [`loom`](apps/loom/README.md) | AMD Loom: compiler, runtime and `loom-serve` model server for AMD GPUs, XDNA 2 NPUs and Vulkan |
| [`openclaw`](apps/openclaw/README.md) | Personal AI agent — a gateway daemon and its CLI, or a node paired to someone else's gateway |
| [`project-maya`](apps/project-maya/README.md) | Local LLM inference with browser chat and compatible APIs (AMD or NVIDIA) |
| [`strata`](apps/strata/README.md) | Strata: Qwen3.8-Flash-Next (125B MoE) on one GPU plus RAM, OpenAI/Anthropic API |
| [`unsloth`](apps/unsloth/README.md) | LLM fine-tuning on ROCm |
| [`vllm`](apps/vllm/README.md) | OpenAI-compatible LLM inference server (AMD or NVIDIA) |

### Benchmarks

| App | What it is |
|---|---|
| [`terminal-bench`](apps/terminal-bench/README.md) | Terminal-Bench 4.1 evaluation suite via Harbor (`tbench`, `harbor`) for local and remote LLMs |

### Development

| App | What it is |
|---|---|
| [`claude-code`](apps/claude-code/README.md) | Anthropic's Claude Code CLI |
| [`codex-cli`](apps/codex-cli/README.md) | OpenAI Codex CLI |
| [`copilot-cli`](apps/copilot-cli/README.md) | GitHub Copilot CLI |
| [`copilot-app`](apps/copilot-app/README.md) | GitHub Copilot desktop app: agent sessions across your repositories |
| [`opencode`](apps/opencode/README.md) | OpenCode agent CLI, with a release picker and automatic detection of local LLM servers |
| [`pi`](apps/pi/README.md) | Pi: minimal, extensible coding agent (TypeScript extensions), with a release picker |
| [`orca`](apps/orca/README.md) | Orca desktop IDE: a fleet of coding agents in parallel worktrees, with a release picker |
| [`antigravity-cli`](apps/antigravity-cli/README.md) | Google Antigravity CLI (`agy`), with a release picker |
| [`antigravity-app`](apps/antigravity-app/README.md) | Google Antigravity desktop app (2.0), with a release picker |
| [`dev-toolbox`](apps/dev-toolbox/README.md) | Node, Python, Go, Rust, JVM toolchains and language servers, pick-and-mix |
| [`jetbrains-toolbox`](apps/jetbrains-toolbox/README.md) | JetBrains Toolbox app |

### System

| App | What it is |
|---|---|
| [`amdgpu_top`](apps/amdgpu_top/README.md) | AMD GPU monitor |
| [`corefreq`](apps/corefreq/README.md) | CPU monitor with a kernel module built against your host kernel |
| [`gpu-unlock`](apps/gpu-unlock/README.md) | Container-built NVIDIA tensor unlock, `gpu_unlock` on/off control and bundled PyTorch benchmarks |
| [`gputaskman`](apps/gputaskman/README.md) | GPU task manager: per-process VRAM, engine load and LLM breakdown, run on the host |
| [`memtest_vulkan`](apps/memtest_vulkan/README.md) | GPU memory stress test (Vulkan) |
| [`nvtop`](apps/nvtop/README.md) | GPU process monitor |
| [`nvbandwidth`](apps/nvbandwidth/README.md) | NVIDIA GPU/NVLink bandwidth test |
| [`nvidia-p2p-driver`](apps/nvidia-p2p-driver/README.md) | NVIDIA GeForce peer-to-peer module |
| [`nvidia-cdi-service`](apps/nvidia-cdi-service/README.md) | Regenerates the NVIDIA CDI spec on the host *(host install, no container)* |
| [`nvidia-acs-service`](apps/nvidia-acs-service/README.md) | Disables PCIe ACS for GPU peer-to-peer *(host install, no container)* |

### Browsers, chat and shell

| App | What it is |
|---|---|
| [`chrome`](apps/chrome/README.md) | Google Chrome |
| [`telegram`](apps/telegram/README.md) | Telegram Desktop |
| [`shell-toolbox`](apps/shell-toolbox/README.md) | Zsh, Starship and friends *(host install, no container)* |

## Everyday commands

```bash
tools                # dashboard (same as ./homelab.sh)
homelab setup <app>    # install, or reinstall from scratch
homelab help <app>     # the app's setup parameters (GPU, release, tools...)
homelab setup comfyui COMFY_GPU=nvidia COMFY_REF=v0.39.0   # answer them up front
homelab list           # what is built, what is running
homelab enter <app>    # shell inside the app's container
homelab rm <app>       # remove the container and its shortcuts (the built image is kept)

homelab update         # move to the newest release
homelab update --check # is there a newer one? changes nothing
homelab version        # what is installed, and where it came from
```

There is also `homelab build`, `homelab create` and `homelab export` when you want a single step of a setup — `homelab export` is the one to rerun after changing what an app exposes to the host. `make setup-<app>` and friends wrap the same commands.

## Good to know

- **Rerunning `homelab setup <app>` is how you update or reconfigure it.** It removes the old image and box first, so it is a rebuild, not a repair. Answers you gave the wizard last time are asked again — that is how you switch a GPU backend or move to a newer release.
- **Your home directory is shared with every container.** Config and data written to `~/` are still there after a rebuild, and are visible to the host. Anything inside the container's own filesystem is not.
- **App windows may not appear in the menu until you log out and back in**, the first time.
- **Setup stops if container initialization or command export fails.** After fixing the reported problem, `homelab export <app>` retries the exports.
- **`homelab rm <app>` keeps the image**, so putting the app back is fast. To reclaim the disk, remove the image with `podman rmi homelab/<app>:latest`.
- **A container is a normal Distrobox**, named `<app>-box`: `distrobox enter comfyui-box` works exactly as you would expect.
- **No Go, no dashboard, no problem.** `homelab.sh install` builds the dashboard with host Go if you have it, otherwise in a throwaway container, and skips it harmlessly if neither is available. Every action is still there as `homelab <command> <app>` (see `homelab help`).
- **Updates are versioned, and reversible.** Each release unpacks into its own
  directory under `~/.local/share/homelab/versions/`, with `current`
  pointing at the one in use, so `homelab update --version <tag>` goes back to a
  release you already have without downloading anything. The last three are
  kept. Nothing you own lives in there — wizard answers are in
  `~/.cache/homelab` — so pruning an old version loses nothing.
- **A clone and a release install can coexist.** Exactly one of them owns
  `~/.local/bin/homelab`; `./homelab.sh install --dev` hands it to the clone, and
  re-running `install.sh` hands it back.
- The dashboard's full key reference lives in [`tui/README.md`](tui/README.md).
- Releasing a new version is one tag push — see [`docs/releasing.md`](docs/releasing.md).

## Adding your own app

Create `apps/<name>/` with four files — no registration step, `homelab` discovers it:

| File | What it is |
|---|---|
| `Dockerfile` | the image, usually a base image plus a package install |
| `exports` | what to put on the host: `bin:mytool`, `gui:myapp:My App`, one per line |
| `description` | the short label the dashboard shows |
| `README.md` | usage docs, rendered in the dashboard beside the app table |

Then `homelab setup <name>`. Optional extras — a bundled icon, extra container flags, a setup wizard, a host-only installer — are documented with the export types, base-image choices and known pitfalls in [`AGENTS.md`](AGENTS.md); the dashboard's own design notes are in [`tui/README.md`](tui/README.md) and [`docs/tui-migration.md`](docs/tui-migration.md).

Screenshots in this README are generated by [`scripts/screenshots.sh`](scripts/screenshots.sh), which renders them from the dashboard itself.
