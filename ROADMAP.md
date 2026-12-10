# Roadmap

Tracks apps packaged (or to be packaged) as Distrobox containers.

Priority order within each section: highest first.

## AI / LLM Tools

- [x] `vllm` — high-throughput OpenAI-compatible LLM inference server (setup-time GPU picker selecting both the upstream image and passthrough: AMD ROCm, or NVIDIA CUDA via CDI; plus a release picker over upstream vLLM releases, with `latest` and `nightly`)
- [x] `chatgpt` — OpenAI ChatGPT desktop app for Linux (preview); official `.deb`, whose postinst adds OpenAI's APT repo so the box updates with `apt upgrade`
- [ ] `open-webui` — web UI for local LLMs; works with Ollama and OpenAI-compatible APIs (https://docs.openwebui.com/)
- [ ] `ollama` — local LLM runtime (GPU-accelerated)
- [x] `lmstudio` — LM Studio local model runner (setup-time GPU runtime picker: AMD ROCm/Vulkan, or NVIDIA CUDA via CDI `--device nvidia.com/gpu=all`)
- [x] `comfyui` — node-based UI for generative AI image workflows (setup-time GPU picker selecting both the PyTorch base image and passthrough: AMD ROCm, or NVIDIA CUDA via CDI; plus a release picker over upstream ComfyUI tags)
- [ ] `aider` — AI pair programmer CLI
- [ ] `sgpt` — ShellGPT: AI shell assistant; OpenAI + Ollama backends (https://github.com/TheR1D/shell_gpt)
- [x] `unsloth` — fast LLM fine-tuning (https://unsloth.ai/docs)
- [x] `llama-cpp` — llama.cpp LLM inference engine (setup-time GPU runtime picker: ROCm 7.2, ROCm 10.0, or NVIDIA CUDA via CDI — Vulkan built into every variant; `--device` selection, release picker with Release (`latest` + `vX.Y.Z`) and Build (`nightly` + `b####`) views switched by `[`/`]`, `llama` dispatcher). Renamed back from `llama-cpp-rocm` when CUDA was added
- [x] `project-maya` — local LLM inference with browser chat and OpenAI- and Anthropic-compatible APIs, ROCm/CUDA and release pickers, and persistent models and settings
- [x] `strata` — Strata local LLM server for Qwen3.8-Flash-Next (125B MoE; busiest experts on the GPU, the rest in RAM), OpenAI/Anthropic/Responses API + web chat; packages the upstream Terminal (signed install.sh at build time), engine fetched per card into shared `$HOME` (`hip-halo` on Strix Halo); GPU passthrough picker (AMD / NVIDIA CDI) and release picker
  - [ ] desktop app: `gui:` export of the per-GPU Tauri AppImage (`--appimage-extract-and-run`)
- [x] `fastflowlm` — Ollama-style LLM runtime running fully on the AMD Ryzen AI NPU (XDNA2); XRT userspace from the lemonade PPA, release-picker wizard, `flm-doctor` host prerequisite check
- [x] `loom` — AMD Loom (ROCm/hrx-system): compiler, runtime and `loom-serve` inference server with a native AMD GPU (libamdf, no ROCm), XDNA 2 NPU, Vulkan and CPU backends; checksum-verified SDK wheel from GitHub releases with a release picker, and a GPU / GPU + NPU device picker
- [x] `openclaw` — personal AI assistant CLI + gateway; routes across AI providers, persistent memory, messaging integrations (release-picker wizard; `openclaw-service [gateway|node]` runs either role as a host systemd user unit, driven by `systemctl --user` straight from the box, so one box can be the mesh's gateway or a paired node)
- [x] `terminal-bench` — Terminal-Bench 4 evaluation suite via Harbor (`harbor`) + local-model runner (`tbench`); release picker over `harbor-framework/harbor`, bundles `podman-remote` and Docker Compose V2 so task sandboxes run on the host's rootless `podman.socket` without host Compose dependencies

## Development Tools

- [x] `dev-toolbox` — containerized development runtimes, CLI tools, and language servers
- [x] `claude-code` — Anthropic Claude Code CLI
- [x] `codex-cli` — OpenAI Codex CLI (latest/recent stable release picker, cache-safe rebuilds, optional built-in and tmux gruvbox status lines)
- [x] `copilot-cli` — GitHub Copilot CLI
- [x] `copilot-app` — GitHub Copilot desktop app (Tauri); official `.deb` from `github/app`'s latest release, rebuilt on every setup; shares `~/.copilot/` with `copilot-cli`
- [x] `antigravity-cli` — Google Antigravity CLI (`agy`), with a GitHub Releases version picker (`google-antigravity/antigravity-cli`); replaces legacy `antigravity` via `renamed-from`
- [x] `antigravity-app` — Google Antigravity desktop app (2.0, Electron), with a release picker over Google's auto-updater feed and `gui:`/`bin:` exports
- [x] `dev-toolbox` SDKMAN/Java support — project JDK management moved out of `jetbrains-toolbox`
- [x] `jetbrains-toolbox` — JetBrains Toolbox app
- [x] `orca` — ADE for driving a fleet of parallel coding agents (Claude Code, Codex, opencode, Copilot), each in its own git worktree (https://github.com/stablyai/orca); official `.deb` with a release picker (`tag-match|` filters out the repo's Android pre-releases), `app:` + `bin:orca-ide` (CLI) exports, `gh` in the image
  - [x] Host terminals by default: the launcher sets `SHELL` to `orca-host-shell` (host login shell; `orca-host-zsh`/`-bash` for a fixed one), which Orca's Custom shell setting still overrides
  - [x] Repair host-invisible bridge PTYs with a host `script` PTY, preventing CachyOS login startup's `ttyname error` while preserving noninteractive commands.
  - Orca launches agent CLIs, and the already-exported ones reach it fine: `distrobox-export --bin` wrappers carry a branch for exactly this — from inside a *different* box they re-dispatch through `distrobox-host-exec`, which lands back on the host wrapper and enters the right box. Verified with `distrobox enter chrome-box -- ~/.local/bin/codex --version`, which prints `codex-cli 0.153.4`. So Orca needs neither the agents baked into its own image nor `host-only` status on that account.
  - What it does inherit is the `distrobox-host-exec` prerequisite chain already documented in AGENTS.md: `flatpak` on the host, and `curl`/`wget` in the Orca image so `host-spawn` can bootstrap. Both fail silently when missing, so check them first if agents don't launch.
- [x] `opencode` — AI coding agent CLI (https://opencode.ai/docs); release picker over published `anomalyco/opencode` releases; a bundled plugin lists running llama.cpp, FastFlowLM, Loom and other local servers as providers with their advertised context sizes
- [x] `pi` — minimal, extensible coding agent (https://pi.dev); npm install on NodeSource Node 24, release picker over published `earendil-works/pi` releases, launcher pinned to the box's own Node
- [ ] `cursor` — AI-powered code editor (Electron)
- [ ] `windsurf` — Codeium Windsurf editor
- [ ] `zed` — fast collaborative editor (GPU-rendered)
- [ ] `markitdown` — Microsoft CLI to convert Office/PDF/HTML to Markdown (https://github.com/microsoft/markitdown)
- [ ] `scrapling` — Python web scraping with anti-bot evasion (https://github.com/D4Vinci/Scrapling)

## System Monitoring / Hardware

- [x] `amdgpu_top` — AMD GPU usage monitor
- [x] `corefreq` — CPU frequency / perf monitor (kernel module build)
- [x] `gpu-unlock` — Zagitta's NVIDIA tensor throughput unlock (Arch/Ubuntu build containers, exported `gpu_unlock` install/on/off/status, bundled CUDA PyTorch benchmark with saved before/after comparisons; validated on CachyOS/Limine with an RTX 3080 across on/off reboots: ~1.7× FP16/BF16/TF32 GEMM, 1.52× llama.cpp BF16 prefill, 1.50× ComfyUI SDXL; Ubuntu/Mint pending)
  - Review fixes: root-owned firmware/license installation, verified privileged snapshots, persisted initramfs backend with explicit selection on ambiguous hosts, independent removal, temporary-build cleanup and actionable objtool dependency errors.
  - CachyOS/Limine: ignore compatibility-only update-initramfs wrappers, detect active Limine generator hooks, regenerate through the Limine entrypoint, and preflight before compilation/sudo.
- [x] `gputaskman` — GPU task manager (release picker; the box carries the release and runs it on the host, where the per-process data is readable; `homelab rm` deletes the host copy)
- [x] `nvtop` — GPU process monitor (NVIDIA / AMD), Fedora package + GPU picker (default passthrough / NVIDIA CDI)
- [x] `nvbandwidth` — NVIDIA GPU memory-bandwidth / NVLink benchmark (CUDA build container + CDI passthrough)
- [x] `nvidia-cdi-service` — host-only boot service; regenerates the CDI spec each boot to match installed GPUs
- [x] `nvidia-acs-service` — host-only boot service; clears PCIe ACS redirect for switch-local GPU P2P (renumber-proof)
- [x] `nvidia-p2p-driver` — build/install the aikitoria GeForce-P2P-patched nvidia module (corefreq-style build container, Arch/Ubuntu)
- [x] `memtest_vulkan` — Vulkan-compute GPU memory stress test (upstream prebuilt binary pinned to v0.5.0; GPU passthrough picker: default /dev/dri or NVIDIA CDI)
- [ ] `btop` — modern resource monitor

## Browsers / Web

- [x] `chrome` — Google Chrome
- [ ] `brave` — Brave browser
- [ ] `firefox-dev` — Firefox Developer Edition

## Communication

- [x] `telegram` — Telegram desktop client

## Shell / Terminal

- [x] `shell-toolbox` — Zsh shell exported to the host, with optional utilities: fzf, bat, glow, ripgrep, eza, zoxide, fd, delta

## Tooling / Infrastructure

- [x] **Report export failures accurately** — initialize Distroboxes with visible diagnostics and fail setup on initialization, missing-command or export errors instead of reporting success.

- [x] **Releases and distribution** — installable without cloning: a GitHub Release per CalVer tag (`vYYYY.MM.N`), an `install.sh` that unpacks it into `~/.local/share/homelab/versions/<ver>/` behind a `current` symlink, and `homelab update [--version <tag>] [--check]` to move between versions (a rollback to a version still on disk is a symlink flip, no download). Release assets carry no version in their names so `/releases/latest/download/` and a pinned tag are the same URL shape and nothing needs the rate-limited API; the version travels as the tree's `VERSION` file, which also marks a release install. CI covers shellcheck, the Go dashboard, an `apps/` contract linter (`scripts/lint-apps.sh`, a ratchet over the AGENTS.md rules) and an end-to-end install/upgrade/rollback smoke test. Docs: [`docs/releasing.md`](docs/releasing.md).
  - Done (Oct 2026): the linter's grandfather lists are both empty. Every app has a `README.md` (`LEGACY_NO_README`) and a fully-qualified `FROM` (`LEGACY_UNQUALIFIED_FROM`), so `scripts/lint-apps.sh --strict` passes. The empty lists stay in the script as the place to grandfather a rule added later.

- [x] Replace the host TUI (`whiptail`) with a **Go dashboard** modelled on [`gh-dash`](https://github.com/dlvhdr/gh-dash): category tabs, an app table, and a README info panel. Built on Bubble Tea v2 / Lip Gloss v2 / Glamour — *not* `huh`, which is a form library and cannot express tabs plus a table plus a sidebar (gh-dash uses no huh either, and huh still depends on Bubble Tea v1). The bash `cmd_*` backend (`lib/commands.sh`) is untouched: actions suspend the dashboard with `tea.ExecProcess` so podman output streams normally, then it resumes. Wizard pages are native too: answers are collected in Go and handed to bash through a state file, so `whiptail` is no longer reached from the dashboard. `homelab install` builds the binary through a ladder — existing binary, else host Go, else a throwaway `golang:1.25-alpine` container with a named volume for the module cache, else skip and keep whiptail — so Go never becomes a dependency of using homelab. `homelab` opens the dashboard; whiptail is gone entirely (the `lib/tui.sh` menu, its `LT_NO_GO_TUI` fallback, and the wizard dialogs; the command line takes wizard answers as `homelab setup <app> KEY=value`, listed by `homelab help <app>`), and apps with an `unmaintained` marker are greyed out. Remaining: multi-app select. Design doc: [`docs/tui-migration.md`](docs/tui-migration.md).

- [x] **Clickable README links** — HTTP and HTTPS links in the dashboard open in the host's default browser.

- [x] **Update check for release-picker apps** (Oct 2026) — every app with a `.buildarg` page records the version it actually installed (`/usr/share/homelab/release` in the image, read back by `record_install` into `~/.local/state/homelab/installed/<app>`), and the dashboard compares it in the background against the versions its own picker offers: `↑` in the IMAGE column, `installed → latest` in the footer, and `n` toggling the info panel to the notes of every newer release. Images built before this show no state until rebuilt.
  - [ ] **Upgrade shortcut** — a `u` key that opens the wizard with the record's saved answers (`ARGS`, `VARIANT`) prefilled and the release set to the newest, so an upgrade keeps the GPU/statusline choices. The record already stores them; `.packages` selections are not recorded yet.
  - [ ] **`homelab outdated`** — the same answer on the command line, without the dashboard (needs the picker's version lists from bash: `releases|` via `github_curl`, `items-cmd` as is).

- [ ] **CUDA 13 variant for `llama-cpp`** — a fourth item in the runtime wizard, beside `cuda12` rather than replacing it, the way `rocm10` sits beside `rocm`. That is what the `cuda12` naming was for: the values are stack + major version, so two CUDA majors can be offered at once.
  - What it takes: `CUDA 13|cuda13` in `apps/llama-cpp/wizard/00-gpu.runtime`, a `toolchain-cuda13`/`runtime-cuda13` stage pair over `nvidia/cuda:13.3.1-devel-ubuntu24.04` and `:13.3.1-runtime-ubuntu24.04` (both pullable as of 18 Sep 2026; a `ubuntu26.04` pair exists too), `create_flags.cuda13` (a copy of `create_flags.cuda12` — the CDI device does not change), one more branch in the Dockerfile's cmake `case`, and the value list in `TestLlamaCppRuntimePage`.
  - Why it is worth having both: CUDA 13 raises the minimum driver (r580+) and drops the older compute capabilities, so a host that runs the `cuda12` build may not run this one. Confirm the exact dropped architectures against NVIDIA's release notes before writing them into the README — the claim that Maxwell/Pascal/Volta are gone in 13.x is from memory, not checked.
  - Note upstream still defaults its own `.devops/cuda.Dockerfile` to `CUDA_VERSION=12.8.1`, so CUDA 13 is less travelled ground for llama.cpp than 12 is. The host compiler stays gcc-14.
  - Untestable here: this dev host has no NVIDIA GPU, so a CUDA 13 variant can be build-verified locally and needs a real NVIDIA machine to confirm — the same split as `cuda12`, which was build-verified here and then run on a separate 3080 host.

- [ ] **Cloned apps** — a second instance of one app under its own name, so two variants can coexist: `vllm` on ROCm in `vllm-box` and `vllm-cuda` on CUDA in `vllm-cuda-box`, or two vLLM releases side by side. Today `box_name`/`image_name` are derived from the app directory name, so an app is exactly one box and one image — switching `comfyui` or `vllm` between AMD and NVIDIA is a full rebuild, and running both at once is impossible.
  - Sketch: `apps/<clone>/clone-of` naming the parent app (one line, same shape as `renamed-from`), plus the saved wizard answers that make it a clone. `lib/wizard.sh` already re-hydrates a flat `KEY=value` state file (`HL_WIZARD_STATE`, written by the Go front-end), so a clone is close to "an app directory plus a checked-in wizard state file" rather than a new subsystem. `homelab clone <app> <name>` would write it.
  - The refactor it needs is separating the *app source directory* from the *instance name*: ~17 `$APPS_DIR/$app/...` lookups in bash and ~7 in `tui/`, all reachable behind one resolver.
  - Two wrinkles worth deciding up front: `bin:` exports collide in `~/.local/bin` (a clone of `vllm` would overwrite `~/.local/bin/vllm` with a wrapper pointing at the other box), so clones need an export naming rule — desktop entries are already safe, being named `<box>-<name>.desktop`; and two servers of the same app default to the same port, which makes the saved state the natural home for a per-instance port too.

- [ ] **ROCm 10.0 migration** — ROCm 10.0 (27 Aug 2026) is the first major version since 7.x, built end to end on TheRock with a ~6-week cadence, and lists gfx1151 (Ryzen AI Max+ 395 / Radeon 8060S) as officially supported. It names Unsloth support on Ryzen AI MAX and ComfyUI tuning for Radeon/Ryzen as release features. What was pullable on 13 Sep 2026, per app:
  - [x] `llama-cpp` — `rocm/dev-ubuntu-24.04:10.0.0-full` is now the **ROCm 10.0** choice in the setup wizard, next to ROCm 7.2 (still the default) and CUDA. The feared `-DGGML_HIP_ROCWMMA_FATTN=ON` breakage was moot — upstream had already removed the option. Short `llama-bench` runs (Qwen3.5-9B IQ2_XXS) show no regression against 7.2, but two ROCm 10 runs differed from each other by ~13%, as much as ROCm 10 differed from 7.2 — so no speed-up is established. Needed before flipping the default: repeated benchmarks on real model sizes, and some mileage on the ROCm 10 box now installed. The image registers no ROCm libs with ld.so — any other app moving to it will hit the same silent "no ROCm device" failure (see `apps/llama-cpp/.memory.md`).
  - `unsloth` — `rocm/pytorch:rocm10.0_ubuntu24.04_py3.13_pytorch_release_2.13.0` (20.5 GB). The app with the strongest reason to move, since Ryzen AI MAX support is a headline ROCm 10 feature.
  - `comfyui` — same image. Hold: the jump to Python 3.13 and torch 2.13 is what breaks custom nodes, and no ROCm 10 feature is missed meanwhile.
  - `vllm` — only `vllm/vllm-openai-rocm:nightly-rocm100` (no stable `vX.Y.Z-rocm100` tag), or AMD's `rocm/vllm:rocm10.0.0_ubuntu24.04_py3.14_pytorch_2.12.0_vllm_0.27.0`, which pins an older vLLM than the 0.29.0 currently installed. Adding `extra|nightly-rocm100` to the release wizard would make it a one-rebuild A/B.
  - Re-test the Strix Halo env vars baked into `vllm-serve` (`HSA_ENABLE_SDMA=0` and friends) on the first ROCm 10 box — they may no longer be needed.

## Misc / Fun
