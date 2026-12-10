# project-maya

<p>
  <img alt="Ubuntu: untested" src="https://img.shields.io/badge/-untested-lightgrey?logo=ubuntu&logoColor=E95420">
  <img alt="Linux Mint: tested" src="https://img.shields.io/badge/-tested-brightgreen?logo=linuxmint&logoColor=87CF3E">
  <img alt="CachyOS: untested" src="https://img.shields.io/badge/-untested-lightgrey?logo=cachyos&logoColor=00C2A0">
</p>

Project Maya runs supported large language models on local GPUs. It includes a
browser dashboard for chat and model management, plus OpenAI- and
Anthropic-compatible APIs.

## Install

```bash
homelab setup project-maya                              # AMD ROCm, latest release
homelab setup project-maya MAYA_GPU=cuda                 # NVIDIA CUDA via CDI
homelab setup project-maya MAYA_REF=v1.1.93              # pin an upstream release
```

The AMD variant includes ROCm 7.2.4 and needs host access to `/dev/kfd` and
`/dev/dri`. It uses Podman with crun to preserve your host device groups.
The NVIDIA variant includes CUDA 12.9 and needs a compatible host driver and
an NVIDIA CDI device spec. Model and GPU compatibility vary by backend.
See [Maya's setup guide](https://github.com/mw00/project-maya/blob/main/docs/SETUP.md)
and [AMD GPU notes](https://github.com/mw00/project-maya/blob/main/docs/AMD_MAYA.md).

## Run

```bash
project-maya --check                        # check GPU and toolchain access
project-maya                                # choose a model on first run
project-maya --port 8081                    # use another port if 8080 is busy
project-maya --setup --models-dir /path/to/models  # choose a different model directory
```

You can also launch **Project Maya** from your application menu. First launch
guides you through model selection, compiles the engine for your GPU, and asks
before downloading weights. Check the selected model's disk and memory needs
before downloading. Open <http://127.0.0.1:8080> once Maya starts. Press
Ctrl+C in the terminal to stop it.

Maya keeps its configs, compiled engines and logs under
`$XDG_DATA_HOME/project-maya/hip` or `$XDG_DATA_HOME/project-maya/cuda`
(default `XDG_DATA_HOME` is `~/.local/share`). The default model directory,
`project-maya/Maya-data/models` under the same data root, is shared by both GPU
variants. This data survives box rebuilds and removal. Re-run
`homelab setup project-maya` to update Maya.
