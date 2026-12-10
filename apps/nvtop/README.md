# nvtop

<p>
  <img alt="Ubuntu: tested" src="https://img.shields.io/badge/-tested-brightgreen?logo=ubuntu&logoColor=E95420">
  <img alt="Linux Mint: tested" src="https://img.shields.io/badge/-tested-brightgreen?logo=linuxmint&logoColor=87CF3E">
  <img alt="CachyOS: tested" src="https://img.shields.io/badge/-tested-brightgreen?logo=cachyos&logoColor=00C2A0">
</p>

[nvtop](https://github.com/Syllo/nvtop) — an `htop`-like TUI for GPUs. It shows
per-GPU utilisation, memory, temperature, power, clocks and a scrolling history
graph, plus a live per-process table of who is using the GPU. It is
**multi-vendor**: NVIDIA, AMD (amdgpu), Intel, and more, all in one view.

Packaged from Fedora's `nvtop` package (every backend enabled). AMD/Intel
monitoring works through the `/dev/dri` + `/sys` access Distrobox exposes by
default; NVIDIA monitoring uses NVML from the host driver, injected at runtime
via [CDI](https://github.com/cncf-tags/container-device-interface).

## Install

```bash
homelab setup nvtop
```

The setup questions can also be answered on the command line, which asks
nothing and runs straight through. `homelab help nvtop` lists the parameters
and their choices; any you leave out take their defaults:

```bash
homelab setup nvtop NVTOP_GPU=nvidia
```

Setup asks which GPU passthrough to use:

| Choice | What it does | Host prerequisite |
|---|---|---|
| **AMD / Intel** (default) | No extra flags — the `/dev/dri` + `/sys` access Distrobox gives every box is enough | none |
| **NVIDIA (CDI)** | Adds `--device nvidia.com/gpu=all` so the host driver's NVML is injected | `/etc/cdi/nvidia.yaml` (below) |

Run non-interactively (scripts, `HL_SKIP_WIZARD`) and you get the **AMD / Intel**
default, which works on every host.

### NVIDIA only: generate the host CDI spec (one-time)

Required before picking **NVIDIA (CDI)**; re-run after every driver update:

```bash
sudo pacman -S nvidia-container-toolkit          # CachyOS / Arch
sudo nvidia-ctk cdi generate --output=/etc/cdi/nvidia.yaml
```

Without it, the box is created fine but fails to **start**, and every export
lookup then reports `cannot find 'nvtop' inside container`. The real error only
shows on `distrobox enter nvtop-box`:

```
Error: unable to start container "…": setting up CDI devices:
unresolvable CDI devices nvidia.com/gpu=all
```

Fix by generating the spec (no rebuild needed — podman re-reads it on every
start), or re-run `homelab setup nvtop` and choose **AMD / Intel**. Do **not** use
`distrobox create --nvidia` on this host — it hangs in a driver-remount loop.

## Usage

Launch the TUI (also available from your app menu as **nvtop**):

```bash
nvtop
```

Useful keys inside nvtop:

| Key | Action |
|---|---|
| `F2` / `Setup` | Options menu (choose visible columns, colours, chart layout) |
| `F6` / `Sort` | Pick the process-table sort column |
| `F9` / `Kill` | Send a signal to the selected process |
| `F10` / `Quit` (or `q`) | Exit |
| `+` / `-` | Expand / collapse a GPU's process list |
| `↑` / `↓` | Move the process-table selection |

Useful flags (`nvtop -h` for the full list):

| Flag | Purpose |
|---|---|
| `-d N`, `--delay N` | Refresh every N tenths of a second (e.g. `-d 5` = 0.5 s) |
| `-C`, `--no-color` | Monochrome output |
| `-p`, `--no-plot` | Hide the history graphs |
| `-r`, `--reverse-abs` | Reverse the process sort order |
| `-s`, `--gpu-select` | Comma-separated list of GPU ids to show |

## Notes

- **Multi-vendor in one view.** Unlike `nvidia-smi` / `amdgpu_top`, nvtop shows
  every detected GPU side by side. This box's sibling apps `amdgpu_top` and
  `nvbandwidth` remain useful for vendor-specific deep dives.
- **NVIDIA support is via NVML dlopen.** nvtop loads `libnvidia-ml.so.1` at
  runtime; it comes from the host driver through CDI. If nvtop starts but shows
  no NVIDIA GPU, confirm you chose **NVIDIA (CDI)** at setup and that the CDI
  spec exists and matches the current driver (regenerate with `nvidia-ctk cdi
  generate` after a driver update).
- No persistent storage — nvtop is stateless; its config (if you save one from
  the Setup menu) lives under `~/.config/nvtop/` on the shared home.
