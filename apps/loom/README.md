# loom

<p>
  <img alt="Ubuntu: untested" src="https://img.shields.io/badge/-untested-lightgrey?logo=ubuntu&logoColor=E95420">
  <img alt="Linux Mint: tested" src="https://img.shields.io/badge/-tested-brightgreen?logo=linuxmint&logoColor=87CF3E">
  <img alt="CachyOS: untested" src="https://img.shields.io/badge/-untested-lightgrey?logo=cachyos&logoColor=00C2A0">
</p>

[Loom](https://rocm.github.io/hrx-system/loom/) (from AMD's
[ROCm/hrx-system](https://github.com/ROCm/hrx-system)) is a language, JIT
compiler and runtime for CPUs, AMD GPUs and AMD NPUs. Its `loom-serve`
inference server hosts several models at once behind OpenAI-compatible HTTP
endpoints and a browser chat page. The SDK needs no ROCm or LLVM install. It
reaches AMD GPUs and XDNA 2 NPUs through its own `libamdf` and the kernel
drivers, and other GPUs through Vulkan 1.3.

Loom is a tech preview: interfaces and target coverage still change between
releases. See the [target guide](https://rocm.github.io/hrx-system/loom/targets/)
for supported GPUs. RDNA 3, 3.5 and 4 and CDNA 3 and 4 are the main native
targets. Older GPUs (GCN, RDNA 1/2) can only use Vulkan.

## Install

```bash
homelab setup loom                         # AMD GPU, latest release
homelab setup loom LOOM_DEVICES=npu         # also pass the XDNA 2 NPU through
homelab setup loom LOOM_REF=v0.2.0          # pin a release
```

`homelab help loom` lists the parameters. The interactive setup asks the same two
questions:

- **Devices**: `gpu` (default) passes `/dev/kfd` and `/dev/dri` through for the
  `amdgpu`, `vulkan` and CPU (`task`) devices. `npu` also passes
  `/dev/accel/accel0` through for `xdna`. Pick `npu` only if that device exists
  on the host, because the box can't be created without it.
- **Release**: recent GitHub releases of `ROCm/hrx-system`, with their notes.
  Setup downloads the release's Linux SDK wheel, checks it against the
  release's `SHA256SUMS`, and installs it with Hugging Face support.

The host needs the `amdgpu` kernel driver, plus `amdxdna` for the NPU (in-tree
on recent kernels). Your user must be in the `render` and `video` groups.

## Commands

| Command | What it does |
|---|---|
| `loom-serve` | Model server (HTTP API and browser chat) |
| `loom-fetch` | Download models from the Loom catalog or Hugging Face |
| `loom-run` | Run programs; list drivers and devices |
| `loom-benchmark` | Benchmark programs and models |
| `loom-compile`, `loom-link`, `loom-check`, `loom-test` | Compiler and test tools |
| `amdf-info` | Show the AMD GPUs and NPUs that `libamdf` sees, with their targets |
| `loom-hf` | The box's Hugging Face CLI (`hf`), renamed so it can't shadow another `hf` |

Other SDK tools (`loom-opt`, `loom-format`, `loom-lint`, and more) are in the box:
`distrobox enter loom-box -- loom-opt --help`.

## Check your devices

```bash
amdf-info                          # GPU and NPU targets, e.g. gfx1151, strix_halo
loom-run --list_drivers
loom-run --list_devices=amdgpu     # or xdna / vulkan
```

## Fetch and serve a model

```bash
loom-fetch                         # interactive catalog picker
loom-fetch --list --json           # the catalog for this SDK release
loom-fetch huggingface:loom-fun/unsloth-Qwen3-0.6B-loom:chat \
    --output="$HOME/loom-models/qwen3"
loom-serve --device=amdgpu --model="$HOME/loom-models/qwen3"
```

Then open the dashboard at <http://127.0.0.1:8080/>, or call the API:

```bash
curl http://127.0.0.1:8080/v1/models
curl http://127.0.0.1:8080/v1/chat/completions -H 'Content-Type: application/json' \
  -d '{"model":"Qwen/Qwen3-0.6B","messages":[{"role":"user","content":"Hello"}]}'
```

More community models are listed at <https://huggingface.co/loom-fun/models>.
For gated models, sign in first with `loom-hf auth login` or set `HF_TOKEN`.

Server notes:

- `--device` is required. Use `amdgpu`, `amdgpu://0`, `xdna://0`, `vulkan` or
  `task` (CPU). A server with no `--model` starts empty.
- It listens on `127.0.0.1:8080` by default, the same port as several other apps
  here. Use `--listen=127.0.0.1:8081` to change it. It has no authentication,
  so keep it on loopback.
- Pass absolute paths to `--model`. `--model` runs inside the box, which has
  your home directory and `/tmp`, but not every host path.

## Run a model on the NPU

Install with `LOOM_DEVICES=npu` so the box can reach `/dev/accel/accel0`. A
model runs on the NPU only if its package includes NPU code. As of v0.3.0 the
loom-fun chat models don't: they load with `--device=xdna://0`, but the first
request fails with `target_mismatch`. The SDK catalog's NPU model is
**Qwen3-Embedding-0.6B**, which turns text into vectors for search and
similarity:

```bash
loom-fetch --model=Qwen/Qwen3-Embedding-0.6B --preset=embedding \
    --output="$HOME/loom-models/qwen3-embedding"
loom-serve --model="$HOME/loom-models/qwen3-embedding/model.json" \
    '--device=xdna://0?columns=8' --pool_backing=fixed --listen=127.0.0.1:8081

curl http://127.0.0.1:8081/v1/embeddings -H 'Content-Type: application/json' \
  -d '{"model":"Qwen/Qwen3-Embedding-0.6B","input":["The cat sat on the mat."]}'
```

The NPU needs `--pool_backing=fixed`. Without it, `loom-serve` fails with
`no native memory route supports the complete pool scope`. `/v1/models` stays
empty until the model has loaded. `/v1/status` shows it as `preparing` until then.

## Storage

| Path | Contents |
|---|---|
| `--output` directory (default `./<model id>`) | The model package: `model.json`, Loom programs, links to weights |
| `~/.cache/huggingface/` | Downloaded weights, shared with other Hugging Face tools |
| `~/.cache/loom/` | Loom's own cache |

All of these are in your home directory, so they survive box rebuilds. Re-run
`homelab setup loom` to update the SDK.

## Not included

`loom-serve-sandbox` is in the box but is not exported. It needs bubblewrap and
unprivileged user namespaces, which the image doesn't include and which haven't
been tried inside a rootless Podman box.
