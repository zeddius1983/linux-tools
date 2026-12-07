# Loom (ROCm/hrx-system): compiler, runtime and loom-serve for AMD GPUs, XDNA 2
# NPUs, Vulkan and CPU. The SDK is a self-contained manylinux_2_39 wheel with no
# ROCm or LLVM dependency, so a plain Ubuntu 24.04 (glibc 2.39, Python 3.12) is
# the whole base. The amdgpu/amdxdna kernel drivers stay on the host.
FROM docker.io/ubuntu:24.04

ENV DEBIAN_FRONTEND=noninteractive

# distrobox-init's first-start packages, preinstalled from the shared list so a
# fresh box doesn't download them (lib/distrobox-deps; context passed by tools).
COPY --from=distrobox-deps . /tmp/distrobox-deps/
RUN sh /tmp/distrobox-deps/apt.sh && rm -rf /tmp/distrobox-deps

# python3-venv: the SDK installs as a wheel into /opt/loom.
# libvulkan1 + mesa-vulkan-drivers: Loom loads the system Vulkan loader and
# driver for --device=vulkan; it bundles neither.
# curl: release download + distrobox-host-exec bootstrap. jq: loom-fetch --json.
# git: dotfiles run inside every box via the shared $HOME.
RUN apt-get update \
    && apt-get install -y --no-install-recommends \
       ca-certificates curl git jq python3 python3-venv \
       libvulkan1 mesa-vulkan-drivers vulkan-tools \
    && rm -rf /var/lib/apt/lists/*

# Release to install. "latest" resolves the newest GitHub release at build time;
# the setup wizard offers recent tags (LOOM_REF). CACHE_BUST is passed fresh by
# tools on every build so this layer re-runs; the apt layers above stay cached.
# The release wheel is checked against the release's SHA256SUMS, then installed
# with the [hf] extra so loom-fetch can pull from Hugging Face.
ARG CACHE_BUST=0
ARG LOOM_REF=latest
RUN set -eu; \
    api="https://api.github.com/repos/ROCm/hrx-system/releases"; \
    if [ "$LOOM_REF" = latest ]; then api="$api/latest"; else api="$api/tags/$LOOM_REF"; fi; \
    echo "==> Resolving Loom release ${LOOM_REF} (cache-bust: ${CACHE_BUST})"; \
    json="$(curl -fsSL "$api")"; \
    asset() { printf '%s' "$json" | jq -r --arg re "$1" \
        '[.assets[] | select(.name | test($re))][0] // empty | "\(.name) \(.browser_download_url)"'; }; \
    whl_asset="$(asset '^hrx_loom-[^+]+-py3-none-manylinux_[0-9_]+_x86_64[.]whl$')"; \
    sums_asset="$(asset '^SHA256SUMS$')"; \
    [ -n "$whl_asset" ] || { echo "no Linux hrx_loom wheel in release ${LOOM_REF}" >&2; exit 1; }; \
    [ -n "$sums_asset" ] || { echo "no SHA256SUMS in release ${LOOM_REF}" >&2; exit 1; }; \
    whl="${whl_asset%% *}"; whl_url="${whl_asset#* }"; sums_url="${sums_asset#* }"; \
    mkdir /tmp/loom; cd /tmp/loom; \
    echo "==> Downloading ${whl_url}"; \
    curl -fsSL -o "$whl" "$whl_url"; \
    curl -fsSL -o SHA256SUMS "$sums_url"; \
    awk -v f="$whl" '$2 == f' SHA256SUMS > wheel.sha256; \
    [ -s wheel.sha256 ] || { echo "SHA256SUMS has no entry for ${whl}" >&2; exit 1; }; \
    sha256sum -c wheel.sha256; \
    python3 -m venv /opt/loom; \
    /opt/loom/bin/pip install --no-cache-dir --disable-pip-version-check "./${whl}[hf]"; \
    cd / && rm -rf /tmp/loom

# The release actually installed, as the picker lists it ("v0.3.0"), for the
# dashboard's update check; read back by record_install (lib/commands.sh).
RUN mkdir -p /usr/share/linux-tools \
    && v="$(/opt/loom/bin/python -c 'from importlib.metadata import version; print(version("hrx-loom").split("+")[0])')" \
    && test -n "$v" && echo "v$v" > /usr/share/linux-tools/release

# Exports need their commands in /usr/bin (command -pv skips /usr/local/bin and
# the venv). Wrappers rather than symlinks: the native tools find libloomc.so
# through RUNPATH=$ORIGIN, and the Python ones through the venv shebang, both
# of which stay correct when the real file is exec'd from /opt/loom/bin.
# loom-hf is the venv's Hugging Face CLI (hf), renamed so it can't shadow
# another hf on the host PATH.
RUN set -eu; \
    for p in /opt/loom/bin/loom-* /opt/loom/bin/amdf-info; do \
        n="${p##*/}"; \
        printf '#!/bin/sh\nexec %s "$@"\n' "$p" > "/usr/bin/$n"; \
        chmod +x "/usr/bin/$n"; \
    done; \
    printf '#!/bin/sh\nexec /opt/loom/bin/hf "$@"\n' > /usr/bin/loom-hf; \
    chmod +x /usr/bin/loom-hf

CMD ["/bin/bash"]
