# tandem-cpp

<p>
  <img alt="Ubuntu: tested" src="https://img.shields.io/badge/-tested-brightgreen?logo=ubuntu&logoColor=E95420">
  <img alt="Linux Mint: tested" src="https://img.shields.io/badge/-tested-brightgreen?logo=linuxmint&logoColor=87CF3E">
  <img alt="CachyOS: untested" src="https://img.shields.io/badge/-untested-lightgrey?logo=cachyos&logoColor=00C2A0">
</p>

[tandem.cpp](https://github.com/ewhacc/tandem.cpp) is a patch set for llama.cpp
that runs **mixture-of-experts (MoE) models larger than your GPU**, and larger than
your RAM too. The most-used experts sit in a VRAM cache. The CPU computes a share of
the experts that miss the cache, and the rest are uploaded from RAM or read from the
SSD. It works with any MoE model llama.cpp supports, for one user at a time, and
serves llama.cpp's OpenAI-compatible API.

It pays off on a **discrete GPU with less VRAM than the model** (upstream measures
16–32 GB NVIDIA cards with 32–128 GB of RAM). On an APU such as Strix Halo, the GPU
and the CPU share the same memory, so there is nothing to cache across. Use
[`llama-cpp`](../llama-cpp/README.md) there. If a model fits in VRAM, plain llama.cpp
is faster too. For Qwen3.8-Flash-Next with the model fully in RAM, also compare
[`strata`](../strata/README.md).

The box builds upstream's patch on the llama.cpp commit it targets (`BASE_COMMIT`,
read from the chosen tag), so it stays separate from the `llama-cpp` box. Both can be
installed side by side.

## Install

```bash
tools setup tandem-cpp
```

Two setup questions, both also available as command-line parameters
(`tools help tandem-cpp` lists them):

| Parameter | Values | Default |
|---|---|---|
| `TANDEM_GPU` | `cuda13` (NVIDIA CUDA 13.4, CDI `nvidia.com/gpu=all`), `rocm` (ROCm 7.2.4, `/dev/kfd` + `/dev/dri`) | `cuda13` |
| `TANDEM_REF` | `latest`, or a tag such as `v0.5.2` | `latest` |

```bash
tools setup tandem-cpp TANDEM_REF=v0.5.2
tools setup tandem-cpp TANDEM_GPU=rocm
```

- **NVIDIA** is upstream's tuned target. The host needs a driver that supports
  CUDA 13 (580 or newer) and a CDI spec (`nvidia-ctk cdi generate`), as for the
  other NVIDIA boxes.
- **AMD (ROCm)** builds and works, but upstream has tuned it less and tested it on
  one RX 7900 XTX. Upstream's `tandem-run` launcher does not support it.
- The build compiles llama.cpp from source (10–30 minutes, longer for ROCm's
  11-architecture list). The CPU code is built for **this PC's CPU**, because tandem
  computes part of every token on the CPU. An image built here may not start on an
  older CPU.

## Exported commands

| Command | What it does |
|---|---|
| `tandem-server` | the patched `llama-server` (all of llama.cpp's flags, plus tandem's) |
| `tandem-run` | upstream's launcher: detects the GPU, RAM and CPU, picks the flags, calibrates once, then runs `tandem-server` in the foreground. **NVIDIA only.** |

### tandem-run (NVIDIA)

```bash
tandem-run --model qwen3.8                    # built-in entry: Qwen3.8-Flash-Next IQ3_S + MTP head
tandem-run --model gpt-oss-120b               # built-in entry: gpt-oss-120b + EAGLE3 draft
tandem-run --model ~/models/any-moe.gguf      # any other MoE GGUF, generic rules
tandem-run --model qwen3.8 --dry-run          # print the plan and the exact command only
```

It prints each flag with a one-line reason, then `URL: http://127.0.0.1:8080/`
once the OpenAI-compatible API is ready at `/v1`. For the built-in entries it shows
the `hf download` commands and sizes and asks before downloading (`--yes` accepts).
`hf` is installed in the box. `--host 0.0.0.0` and `--port` change where it listens.

### tandem-server

Any MoE model whose experts do not fit in VRAM:

```bash
tandem-server -m model.gguf -ngl 99 -cmoe --moe-cache-mib auto -lm none -np 1 -c 16384
```

- `-cmoe` keeps every expert in host RAM. `--moe-cache-mib auto` gives the VRAM
  left over to the expert cache.
- `-lm none` loads the weights into RAM. **Leave it out when the model is bigger than
  your RAM**: the file then stays mapped and the rest is read from the SSD.
- `-np 1 -c 16384`: one conversation with a 16k context. The KV cache comes out of
  the expert cache's VRAM, so set `-c` to what you need.
- On ROCm, the device is `ROCm0` where upstream's examples say `CUDA0`.
- The startup line `failed to fit params ... abort` is expected with `-ngl 99`.

Qwen3.8-Flash-Next with its MTP head (upstream's recommended setup):

```bash
hf download ISTA-DASLab/Qwen3.8-Flash-Next-GSQ-RCO-GGUF --include 'IQ3_S/*' --local-dir ~/models
hf download ewhacc/qwen38-mtp-outq4_K-expsq4_K --include '*.gguf' --local-dir ~/models

LLAMA_MTP_DRAFT_VOCAB=100000 tandem-server \
  -m ~/models/IQ3_S/Qwen3.8-Flash-Next-GSQ-RCO-IQ3_S-00001-of-00002.gguf \
  -ngl 99 -cmoe --moe-cache-mib auto -lm none -np 1 -c 16384 \
  --spec-type draft-mtp -md ~/models/qwen38-mtp-outq4_K-expsq4_K.gguf \
  --spec-draft-n-max 3 --spec-draft-sampling probabilistic \
  -bs -ot '^token_embd\.weight=CUDA0'
```

`hf` runs inside the box. From the host, use `distrobox enter tandem-cpp-box -- hf ...`,
or any `hf` you already have.

## Tuning

Upstream's docs are in the box under `/opt/tandem-cpp/share/` (`README.md`,
`CHANGELOG.md`, `docs/tuning.md`, `docs/results.md`), and online in the
[repository](https://github.com/ewhacc/tandem.cpp). A few environment variables
worth knowing:

| Variable | Effect |
|---|---|
| `LLAMA_MOE_HOT_SAVE=hot.txt` / `LLAMA_MOE_HOT_LIST=hot.txt` | save the experts a session used, and preload them into VRAM at the next start (warm start) |
| `LLAMA_MOE_CPU=0.2` | a fixed CPU/upload split, which makes greedy output repeatable |
| `LLAMA_MOE_SHARE_TUNE=0` | turn off the self-tuning split |
| `LLAMA_MOE_TAIL_SKIP=7` | faster, **approximate** (what `tandem-run --fast` sets) |
| `LLAMA_MOE_NO_DEFAULTS=1` | turn off all of tandem's defaults |

## Storage

All in your shared `$HOME`, so it survives `tools setup` and `tools rm`:

| Path | What |
|---|---|
| `~/.cache/tandem/` | `tandem-run`'s calibration and the split tuner's `share-tune.tsv` |
| `~/tandem-models/` | `tandem-run`'s default download folder (`--models-dir` changes it) |
| `~/.cache/huggingface/` | `hf`'s cache and login token |

## Notes

- **Pinned memory.** tandem keeps experts in pinned host RAM through the CUDA/HIP
  driver calls (`cudaMallocHost`, `cudaHostRegister`). These are not limited by the
  shell's `ulimit -l`, so the box needs no `--ulimit` flag.
- **`--assume-ram-gib` / `--assume-cores`** (`tandem-run`'s emulation of a smaller PC)
  wrap the server in `systemd-run --user`, which is not available inside the box.
  The normal launch path does not use it.
- **One runtime per install.** Switching between CUDA and ROCm is a full
  `tools setup tandem-cpp TANDEM_GPU=...`.
- **Releases.** tandem.cpp publishes git tags only, without GitHub Release pages, so
  the setup picker shows no release notes. They are in `CHANGELOG.md`.
