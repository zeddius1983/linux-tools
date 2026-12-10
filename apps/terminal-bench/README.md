# terminal-bench

<p>
  <img alt="Ubuntu: tested" src="https://img.shields.io/badge/-tested-brightgreen?logo=ubuntu&logoColor=E95420">
  <img alt="Linux Mint: tested" src="https://img.shields.io/badge/-tested-brightgreen?logo=linuxmint&logoColor=87CF3E">
  <img alt="CachyOS: untested" src="https://img.shields.io/badge/-untested-lightgrey?logo=cachyos&logoColor=00C2A0">
</p>

[Terminal-Bench 4](https://www.tbench.ai/) evaluation suite packaged with the [Harbor](https://github.com/harbor-framework/harbor) harness (`harbor`) and a convenience runner (`tbench`) tailored for testing local OpenAI-compatible LLM servers (`llama-server`, `vllm`, LM Studio, Strata, FastFlowLM).

Task sandboxes run on the host's rootless Podman daemon via `podman.socket` using bundled `podman-remote` + Docker Compose V2 — nothing extra needs to be installed on the host.

## Install

```bash
homelab setup terminal-bench
```

To pin a specific Harbor release:

```bash
homelab setup terminal-bench HARBOR_RELEASE=v0.28.0
```

## Exported commands

- `tbench` — local-model-friendly Terminal-Bench 4 runner wrapping `harbor run`
- `harbor` — full upstream Harbor CLI (`harbor run`, `harbor datasets`, `harbor jobs`, etc.)

## Testing local models

Start your local OpenAI-compatible server first (for example `llama-server`, `vllm serve`, LM Studio, Strata, or FastFlowLM), then verify `tbench` sees it:

```bash
tbench --list-models
tbench --list-tasks
```

Run a single task as a quick smoke test (auto-detects the running server, loaded model, and context window):

```bash
tbench -l 1
```

Or specify the server, model, context window, task filter (`-t`, supports globs), and concurrency explicitly:

```bash
# llama-server on :8080 with 64k context, running 1 task
tbench --url http://localhost:8080/v1 --context 65536 -l 1

# Filter by task name / glob pattern
tbench --url http://localhost:8080/v1 -t '*git*'

# vLLM on :8000 running 4 tasks concurrently across Terminal-Bench 4.1
tbench --url http://localhost:8000/v1 -m Qwen/Qwen3-Coder-30B-A3B-Instruct -n 4

# Preview the exact `harbor run` command without running it
tbench --dry-run
```

By default, `tbench` runs:
- **Dataset:** `terminal-bench/terminal-bench@4.1.0` (override with `-d terminal-bench/terminal-bench@4.0.0` or `-d terminal-bench/terminal-bench@latest`)
- **Agent:** `terminus-2` (Harbor's model-agnostic terminal agent — runs in the box and talks directly to `localhost`, so task containers do not need host networking)
- **Environment:** `podman` (auto-switches to `docker` if `/var/run/docker.sock` is present without a Podman socket)
- **Concurrency:** `1` (safe default for a single local GPU; raise with `-n` if your server supports continuous batching)

Pass any additional Harbor flags after `--`:

```bash
tbench --url http://localhost:8080/v1 -- --max-retries 1
```

## Using `harbor` directly

```bash
# Browse available datasets / versions
harbor datasets list

# Run Terminal-Bench 4.1 directly with Podman
OPENAI_API_BASE=http://localhost:8080/v1 OPENAI_API_KEY=local \
  harbor run \
    -d terminal-bench/terminal-bench@4.1.0 \
    -e podman \
    -a terminus-2 \
    -m openai/my-model \
    --ak api_base=http://localhost:8080/v1 \
    -n 1
```

## Host prerequisite (Podman socket)

Rootless Podman's user API socket must be active on the host:

```bash
systemctl --user enable --now podman.socket
```

`tbench` and `harbor` will attempt to start `podman.socket` automatically if it is inactive, and will print the command above if the socket is unavailable.

## Persistent storage

- `~/.cache/harbor` — downloaded Terminal-Bench datasets and Harbor cache
- `./jobs` — per-run trial outputs, agent transcripts, recordings, and verifier scores (override with `tbench -o <dir>`)

## Notes

- **Context length:** Multi-turn terminal tasks use substantial context. Serve your local model with at least 32k context (64k+ recommended) and pass `--context` if your server does not advertise it via `/v1/models` or `/props`.
- **Disk space:** Terminal-Bench 4 tasks pull and build container images on the host's Podman storage. Periodically prune unused images with `podman image prune` if disk space runs low.
