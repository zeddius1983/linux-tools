# Maya builds the selected model's engine for the local GPUs on first launch.
ARG MAYA_GPU=hip
FROM docker.io/rocm/dev-ubuntu-24.04:7.2.4-complete AS toolchain-hip
FROM docker.io/nvidia/cuda:12.9.1-devel-ubuntu24.04 AS toolchain-cuda
FROM toolchain-${MAYA_GPU}

ARG MAYA_GPU
ENV DEBIAN_FRONTEND=noninteractive PROJECT_MAYA_BACKEND=${MAYA_GPU}

COPY --from=distrobox-deps . /tmp/distrobox-deps/
RUN sh /tmp/distrobox-deps/apt.sh && rm -rf /tmp/distrobox-deps

RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        build-essential ca-certificates cmake curl git ninja-build pciutils \
        python3 python3-venv unzip util-linux \
    && rm -rf /var/lib/apt/lists/*

COPY project-maya /usr/bin/project-maya
RUN chmod +x /usr/bin/project-maya

# tools build refreshes the source snapshot without invalidating the SDK layers.
ARG CACHE_BUST=0
ARG MAYA_REF=latest
RUN set -eu; \
    repo=https://github.com/mw00/project-maya.git; \
    ref="$MAYA_REF"; \
    if [ "$ref" = latest ]; then \
        ref="$(git ls-remote --refs --tags --sort=-version:refname "$repo" 'v*' \
            | sed -nE 's@.*refs/tags/(v[0-9]+\.[0-9]+\.[0-9]+)$@\1@p' | head -n 1)"; \
        test -n "$ref"; \
    fi; \
    git clone --bare --depth 1 --branch "$ref" "$repo" /opt/project-maya.git; \
    version="$(git --git-dir=/opt/project-maya.git show HEAD:VERSION)"; \
    test -n "$version"; \
    mkdir -p /usr/share/linux-tools; \
    printf 'v%s\n' "$version" > /usr/share/linux-tools/release
