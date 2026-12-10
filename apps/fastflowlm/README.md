# fastflowlm

<p>
  <img alt="Ubuntu: tested" src="https://img.shields.io/badge/-tested-brightgreen?logo=ubuntu&logoColor=E95420">
  <img alt="Linux Mint: tested" src="https://img.shields.io/badge/-tested-brightgreen?logo=linuxmint&logoColor=87CF3E">
  <img alt="CachyOS: untested" src="https://img.shields.io/badge/-untested-lightgrey?logo=cachyos&logoColor=00C2A0">
</p>

[FastFlowLM](https://github.com/FastFlowLM/FastFlowLM) (FLM) — an Ollama-style LLM
runtime that executes **entirely on the AMD Ryzen™ AI NPU (XDNA2)**. No GPU, no CPU
inference load. Supports text, vision, audio, embedding and MoE models with context
windows up to 256k tokens.

Requires an **XDNA2** NPU: Ryzen AI 300-series (Strix / Strix Halo / Kraken Point),
400-series (Gorgon Point), or Z2 Extreme. Ryzen AI 7000 / 8000 / 200-series have
XDNA1 and are **not** supported.

## Install

```bash
homelab setup fastflowlm
```

The setup questions can also be answered on the command line, which asks
nothing and runs straight through. `homelab help fastflowlm` lists the parameters
and their choices; any you leave out take their defaults:

```bash
homelab setup fastflowlm FLM_REF=v1.0.7
```

The interactive setup shows a release picker (last 10 GitHub releases), with
each release's date and notes shown beside the list — `PgDn`/`PgUp` scrolls
them. The non-interactive CLI installs the latest release.

## Host prerequisites

The container ships only the **XRT userspace**. Everything below the driver line is
host-side and cannot be provided by a container:

| Requirement | How to satisfy it |
|---|---|
| `amdxdna` kernel driver | In-tree on kernel **7.0+**; below that install `amdxdna-dkms` |
| NPU firmware 1.1.0.0+ | Ships in `linux-firmware` / `linux-firmware-other` |
| **IOMMU enabled** | The driver binds the process address space via IOMMU SVA. `amd_iommu=off` on the kernel command line makes every open of the NPU fail with `SVA bind device failed, ret -19` — the device probes and `/dev/accel/accel0` exists, but nothing can use it. |
| memlock rlimit | See [memlock](#memlock) below — small models are fine at distro defaults, large ones are not |
| Group membership | Your host user must be in the group owning `/dev/accel/accel0` (usually `render`) |

Run `flm-doctor` to check all of these at once — it reads the host kernel, driver,
IOMMU and firmware state from inside the box and reports what is missing.

### memlock

Models pin weights, KV cache and activations so the NPU can DMA from them, and
pinned pages can't be paged out. FLM raises its own *soft* limit at startup, but
it can never exceed the *hard* limit — so on a distro default where soft equals
hard, it has nowhere to go and prints:

```
[Linux]  Warning: could not raise memlock limit to 33890 MB
```

Requirements scale with the model. Small models fit under a typical 15–16 GB
default; `qwen3.6-moe:35b-a3b` asks for **33.1 GB**.

**The warning is not fatal, and in most cases nothing breaks.** FLM logs it and
carries on without pinning: a `qwen3.6-moe:35b-a3b` session measured 24.5 GB RSS
with `VmLck: 16 kB` — essentially nothing locked. It works because the NPU reaches
memory through **IOMMU SVA**: the device walks the process's own page tables via a
PASID, so it addresses ordinary pageable memory and needs no pre-pinned DMA
buffers. Pinning is an optimization on this path, not a requirement.

It matters when pages can actually be evicted. On a host with **no swap**,
anonymous pages cannot be paged out at all, so `mlock` buys close to nothing and
raising the limit is cosmetic. With swap enabled and real memory pressure, an
evicted page the NPU is about to touch costs an IOMMU page-fault stall — that is
the case the limit protects against.

To raise the ceiling, add a drop-in — this is a *ceiling*, not a reservation,
so nothing is preallocated and an idle system consumes nothing:

```
# /etc/security/limits.d/30-npu-memlock.conf
*    soft    memlock    67108864     # 64 GiB
*    hard    memlock    67108864
```

64 GiB matches the NPU's own `<50%`-of-DRAM addressing ceiling on a 128 GB host,
so it costs no capability while still capping the blast radius of a runaway
process — preferable to `unlimited`, which lets one process pin all of RAM.
Scale the number to your machine.

Two things that make this not take effect:

- **`pam_limits` must be in your login path.** It is often present only in
  `/etc/pam.d/login` (console), while the display manager ignores it. Check your
  DM's file — e.g. `grep pam_limits /etc/pam.d/lightdm` — then log out and back
  in (or reboot) and confirm with `ulimit -Hl`.
- **Recreate the box afterwards.** Podman captures rlimits when the container is
  *created*, so an existing box keeps the old ceiling:
  `homelab rm fastflowlm && homelab create fastflowlm && homelab export fastflowlm`
  (seconds — the image is not rebuilt).

`create_flags` deliberately carries no `--ulimit memlock`: rootless Podman cannot
request more than the host's hard limit, so hardcoding one would make the
container fail to start on any host that hasn't raised it. Inheritance is the
portable path.

## Exported commands

| Command | Purpose |
|---|---|
| `flm` | The FastFlowLM CLI |
| `flm-doctor` | Host + container NPU prerequisite check (see above) |
| `xrt-smi` | AMD XRT device query — `xrt-smi examine` lists the NPU |

### Usage

```bash
flm-doctor                      # check the whole stack first

flm list                        # list available models
flm pull llama3.2:1b            # download a model
flm run llama3.2:1b             # interactive chat in the terminal
flm serve llama3.2:1b           # OpenAI-compatible server on port 52625
flm validate                    # NPU/firmware/memlock check (FLM's own)
```

Inside a chat session: `/verbose` toggles performance reporting, `/bye` exits.

`flm serve` listens on **port 52625**. Distrobox uses host networking, so the server
is reachable at `http://localhost:52625/v1` from the host and any other app on it.

## Storage

| Path | Contents |
|---|---|
| `~/.config/flm/` | Downloaded models (default) |
| `/opt/fastflowlm/share/flm/xclbins/` | NPU kernel binaries (in-image, per model family) |

Models live under the shared `$HOME`, so they survive `homelab setup` rebuilds and are
visible from the host. Override the location with `FLM_MODEL_PATH`.

Model downloads come from HuggingFace. If a download is corrupted, re-fetch with
`flm pull <model> --force`.

## Notes

- `FLM_DISABLE_UPDATE_CHECK=1` disables the startup version check.
- `flm validate` uses the DRM device directly while `flm run` goes through XRT — a
  passing validate does not guarantee XRT can open device index 0. If `flm run` fails
  with `No such device with index '0'`, check `xrt-smi examine` first.
- The box is created with `--device /dev/accel/accel0`, so the device must exist on
  the host **before** `homelab create` / `homelab setup` runs.
