# tandem.cpp: llama.cpp with ewhacc's MoE expert-cache patch, built for one GPU
# runtime chosen at setup time.
#
# Both build args come from the setup wizard:
#   wizard/00-gpu.runtime      -> TANDEM_GPU (also selects create_flags.<value>)
#   wizard/01-release.buildarg -> TANDEM_REF (latest, or a vX.Y.Z tag)
# Both have defaults, so a non-interactive `tools setup tandem-cpp` builds CUDA 13
# at the newest tandem.cpp tag.
#
#   cuda13  NVIDIA CUDA 13.4 (upstream's tested stack: CUDA 13.0-13.4)
#   rocm    ROCm 7.2.4 HIP, with HIP graphs (upstream: "-DGGML_HIP_GRAPHS=ON matters")
#
# tandem.cpp is not a fork: each tag ships tandem.patch plus BASE_COMMIT, the
# llama.cpp commit it applies to. The build clones both and applies the patch.
#
# Unlike llama-cpp there is no Vulkan and no GGML_BACKEND_DL: the patch only
# touches the CUDA/HIP backend, and its expert-cache code in libllama calls the
# CPU backend directly (#include "ggml-cpu.h"), which a dynamically loaded CPU
# backend would not satisfy. The CPU is therefore built for the build host's
# own CPU (GGML_NATIVE=ON): tandem computes part of every token's missed experts
# on the CPU, so AVX2/AVX-512 matter, and `tools setup` always builds on the PC
# that runs the box.
ARG TANDEM_GPU=cuda13
ARG ROCM_IMAGE=docker.io/rocm/dev-ubuntu-24.04:7.2.4-complete
ARG CUDA_DEVEL_IMAGE=docker.io/nvidia/cuda:13.4.3-devel-ubuntu24.04
ARG CUDA_RUNTIME_IMAGE=docker.io/nvidia/cuda:13.4.3-runtime-ubuntu24.04

### Toolchains — the compiler stack for each runtime
FROM ${CUDA_DEVEL_IMAGE} AS toolchain-cuda13

FROM ${ROCM_IMAGE} AS toolchain-rocm

### Build stage — tandem.cpp's patch on its pinned llama.cpp commit
FROM toolchain-${TANDEM_GPU} AS build
ARG TANDEM_GPU

# CUDA architectures (cuda13). Must be explicit: with GGML_NATIVE=ON, ggml would
# otherwise ask for "native", which needs a GPU visible at build time. The
# default is ggml's own non-native list for CUDA 13 at the base commit.
ARG CUDA_DOCKER_ARCH='75-virtual;80-virtual;86-real;89-real;90-virtual;120a-real;121a-real'
# AMD GPU architectures (rocm) — the same fat list as llama-cpp.
ARG ROCM_DOCKER_ARCH='gfx908;gfx90a;gfx942;gfx1030;gfx1100;gfx1101;gfx1102;gfx1151;gfx1150;gfx1200;gfx1201'

RUN apt-get update \
    && apt-get install -y build-essential cmake git curl libssl-dev \
    && rm -rf /var/lib/apt/lists/*

# Release to build: "latest" (the newest vX.Y.Z tag, the default) or a specific
# vX.Y.Z tag. tandem.cpp publishes git tags only, no GitHub Releases.
#
# BASE_COMMIT is read from the chosen tag rather than assumed: every tag so far
# uses f5222f25c, but a future one may move the base. It is a short hash, which
# a --depth 1 fetch cannot ask for, so llama.cpp is cloned treeless (commits
# only; the one tree checked out is fetched on demand) — that also keeps
# `git rev-list --count HEAD`, llama.cpp's build number, correct.
#
# CACHE_BUST is passed fresh by tools.sh on every build, forcing this layer to
# re-run so "latest" is re-resolved; the apt layer above stays cached.
ARG CACHE_BUST=0
ARG TANDEM_REF=latest
RUN set -e; \
    repo=https://github.com/ewhacc/tandem.cpp; \
    ref="$TANDEM_REF"; \
    if [ "$ref" = latest ]; then \
        ref="$(git ls-remote --tags --refs "$repo" 'v*' | sed 's|.*refs/tags/||' \
            | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -1)"; \
        [ -n "$ref" ] || { echo "Could not list tandem.cpp's tags from ${repo} (network?)" >&2; exit 1; }; \
    fi; \
    case "$ref" in \
        v[0-9]*) ;; \
        *) echo "Unknown TANDEM_REF '${TANDEM_REF}' (want latest or a vX.Y.Z tag)" >&2; exit 1 ;; \
    esac; \
    git clone --depth 1 --branch "$ref" "$repo" /tandem; \
    base="$(tr -d '[:space:]' < /tandem/BASE_COMMIT)"; \
    echo "==> tandem.cpp ${ref} on llama.cpp ${base} for ${TANDEM_GPU} (cache-bust: ${CACHE_BUST})"; \
    git clone --filter=tree:0 --no-checkout https://github.com/ggml-org/llama.cpp /src; \
    git -C /src checkout -q "$base"; \
    git -C /src apply --check /tandem/tandem.patch; \
    git -C /src apply /tandem/tandem.patch; \
    mkdir -p /stage && echo "$ref" > /stage/release

WORKDIR /src

# CUDA links libllama/libggml statically (BUILD_SHARED_LIBS=OFF): one
# self-contained llama-server. Its link allows undefined shlib symbols because
# libcuda.so.1 is only a stub in the devel image — the real one comes from the
# host driver through CDI (as in llama-cpp and upstream llama.cpp).
# ROCm must build shared libs: hipcc's objects in a static libggml-hip.a are not
# position-independent, and linking them into the PIE llama-server fails
# ("relocation R_X86_64_32 ... can not be used when making a PIE object"). Its
# .so files go next to llama-server, registered with ld.so below.
RUN set -e; \
    case "$TANDEM_GPU" in \
        cuda13) \
            set -- -DGGML_CUDA=ON -DCMAKE_CUDA_ARCHITECTURES="${CUDA_DOCKER_ARCH}" \
                   -DCMAKE_EXE_LINKER_FLAGS=-Wl,--allow-shlib-undefined \
                   -DBUILD_SHARED_LIBS=OFF ;; \
        rocm) \
            export HIPCXX="$(hipconfig -l)/clang" HIP_PATH="$(hipconfig -R)"; \
            set -- -DGGML_HIP=ON -DGGML_HIP_GRAPHS=ON -DGPU_TARGETS="${ROCM_DOCKER_ARCH}" \
                   -DBUILD_SHARED_LIBS=ON ;; \
        *) echo "Unknown TANDEM_GPU '${TANDEM_GPU}' (want cuda13 or rocm)" >&2; exit 1 ;; \
    esac; \
    cmake -S . -B build "$@" \
        -DGGML_NATIVE=ON \
        -DCMAKE_BUILD_TYPE=Release \
        -DLLAMA_BUILD_TESTS=OFF; \
    cmake --build build --config Release -j"$(nproc)" --target llama-server; \
    mkdir -p /stage/bin /stage/share; \
    cp build/bin/llama-server /stage/bin/; \
    find build -name '*.so*' -exec cp -P {} /stage/bin/ \; ; \
    cp /tandem/tandem-run.py /stage/bin/; \
    cp -r /tandem/README.md /tandem/CHANGELOG.md /tandem/docs /tandem/tools /stage/share/

### Runtimes — the base each variant runs on
FROM ${CUDA_RUNTIME_IMAGE} AS runtime-cuda13

# The ROCm runtime reuses the dev image the build ran on (already pulled).
FROM ${ROCM_IMAGE} AS runtime-rocm

### Runtime image
FROM runtime-${TANDEM_GPU}
ARG TANDEM_GPU

# distrobox-init's first-start packages, preinstalled from the shared list so a
# fresh box doesn't download them (lib/distrobox-deps; context passed by tools).
COPY --from=distrobox-deps . /tmp/distrobox-deps/
RUN sh /tmp/distrobox-deps/apt.sh && rm -rf /tmp/distrobox-deps

RUN apt-get update \
    && apt-get install -y libgomp1 libssl3t64 curl git python3 python3-venv \
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/*

# `hf` for tandem-run.py's model downloads (it shells out to `hf download`), in
# its own venv so it never touches the system Python. /usr/local/bin is on the
# box's PATH, which is all tandem-run needs (shutil.which).
RUN python3 -m venv /opt/tandem-cpp/hf-venv \
    && /opt/tandem-cpp/hf-venv/bin/pip install --no-cache-dir 'huggingface_hub[cli]' \
    && ln -s /opt/tandem-cpp/hf-venv/bin/hf /usr/local/bin/hf

# Record the variant — the quickest way to tell what a box was built as, and
# how tandem-run knows it is on a ROCm box.
RUN echo "${TANDEM_GPU}" > /etc/tandem-cpp-gpu

COPY --from=build /stage/bin/ /opt/tandem-cpp/bin/
COPY --from=build /stage/share/ /opt/tandem-cpp/share/
# ROCm's shared libllama/libggml* sit beside llama-server (none on CUDA, which is
# static); ld.so does not search the binary's own directory.
RUN echo /opt/tandem-cpp/bin > /etc/ld.so.conf.d/tandem-cpp.conf && ldconfig
# The resolved tag ("v0.5.2", never "latest"), for the dashboard's update check;
# read back by record_install (lib/commands.sh).
COPY --from=build /stage/release /usr/share/linux-tools/release

# Exported wrappers — command -pv requires these to live in /usr/bin/. Neither is
# named llama-server: llama-cpp already exports that name to ~/.local/bin.
RUN printf '%s\n' '#!/usr/bin/env bash' \
        'exec /opt/tandem-cpp/bin/llama-server "$@"' \
        > /usr/bin/tandem-server \
    && chmod +x /usr/bin/tandem-server

# tandem-run.py reads nvidia-smi, so it is NVIDIA-only upstream; say so plainly
# on a ROCm box instead of its "no NVIDIA GPU found". TANDEM_SERVER must be the
# real binary, not the wrapper: the launcher scans it for a marker string to
# tell new builds from old ones.
RUN printf '%s\n' '#!/usr/bin/env bash' \
        'if [ "$(cat /etc/tandem-cpp-gpu 2>/dev/null)" = rocm ]; then' \
        '    echo "tandem-run supports NVIDIA GPUs only (upstream), and this box was built for ROCm." >&2' \
        '    echo "Run the server directly instead, e.g.:" >&2' \
        '    echo "  tandem-server -m model.gguf -ngl 99 -cmoe --moe-cache-mib auto -lm none -np 1 -c 16384" >&2' \
        '    exit 1' \
        'fi' \
        'export TANDEM_SERVER="${TANDEM_SERVER:-/opt/tandem-cpp/bin/llama-server}"' \
        'exec python3 /opt/tandem-cpp/bin/tandem-run.py "$@"' \
        > /usr/bin/tandem-run \
    && chmod +x /usr/bin/tandem-run

CMD ["/bin/bash"]
