FROM docker.io/ubuntu:24.04

ENV DEBIAN_FRONTEND=noninteractive

# distrobox-init's first-start packages, preinstalled from the shared list so a
# fresh box doesn't download them (lib/distrobox-deps; context passed by homelab).
COPY --from=distrobox-deps . /tmp/distrobox-deps/
RUN sh /tmp/distrobox-deps/apt.sh && rm -rf /tmp/distrobox-deps

# Core runtime dependencies:
# - curl: also lets distrobox-host-exec bootstrap host-spawn on a fresh box
# - podman-remote: talks to the host's rootless podman.socket without needing a
#   nested container runtime or host-side compose plugins
# - python3 / python3-venv: Ubuntu 24.04 ships Python 3.12 (Harbor requires >=3.12)
# - jq, tmux, git: used by tbench local-server discovery and Harbor workflows
RUN apt-get update && apt-get install -y --no-install-recommends \
    curl \
    ca-certificates \
    git \
    jq \
    podman-remote \
    python3 \
    python3-venv \
    tmux \
    && rm -rf /var/lib/apt/lists/*

# Docker CLI (client only, no daemon) so `-e docker` works out of the box on
# Docker-backed hosts with /var/run/docker.sock, alongside the Compose V2 plugin
# installed below in /usr/libexec/docker/cli-plugins/docker-compose.
RUN install -m 0755 -d /etc/apt/keyrings \
    && curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc \
    && chmod a+r /etc/apt/keyrings/docker.asc \
    && echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu noble stable" \
       > /etc/apt/sources.list.d/docker.list \
    && apt-get update \
    && apt-get install -y --no-install-recommends docker-ce-cli \
    && rm -rf /var/lib/apt/lists/*

# Standalone Docker Compose V2 binary so both `podman compose` (on Podman hosts)
# and `docker compose` (on Docker hosts) work inside the box without requiring
# Compose to be installed on the host.
RUN arch="$(dpkg --print-architecture)" \
    && case "$arch" in \
         amd64) compose_arch=x86_64 ;; \
         arm64) compose_arch=aarch64 ;; \
         *) echo "Unsupported architecture: $arch" >&2; exit 1 ;; \
       esac \
    && mkdir -p /usr/libexec/docker/cli-plugins \
    && curl -fsSL "https://github.com/docker/compose/releases/latest/download/docker-compose-linux-${compose_arch}" \
       -o /usr/libexec/docker/cli-plugins/docker-compose \
    && chmod +x /usr/libexec/docker/cli-plugins/docker-compose \
    && ln -sf /usr/libexec/docker/cli-plugins/docker-compose /usr/bin/docker-compose \
    && /usr/bin/docker-compose version \
    && docker compose version

# Install uv for fast, reproducible Python package installation.
RUN curl -LsSf https://astral.sh/uv/install.sh | env UV_INSTALL_DIR=/usr/local/bin UV_NO_MODIFY_PATH=1 sh

# Harbor release selected by wizard/00-release.buildarg ("v0.28.0" or "latest").
# CACHE_BUST is fresh on every `homelab build/setup`, so `latest` always pulls
# the newest release from PyPI.
ARG CACHE_BUST=0
ARG HARBOR_RELEASE=latest
RUN echo "==> Installing Harbor ${HARBOR_RELEASE} (cache-bust: ${CACHE_BUST})" \
    && /usr/local/bin/uv venv /opt/harbor/venv --python python3 \
    && version="${HARBOR_RELEASE#v}" \
    && if [ "$version" = "latest" ]; then pkg="harbor"; else pkg="harbor==${version}"; fi \
    && /usr/local/bin/uv pip install --python /opt/harbor/venv/bin/python "$pkg" \
    && /opt/harbor/venv/bin/harbor --help >/dev/null \
    && chmod -R a+rX /opt/harbor

# Wrappers in /usr/bin/ (system default PATH, where `command -pv` looks for exports).
COPY podman-wrapper /usr/bin/podman
COPY harbor-wrapper /usr/bin/harbor
COPY tbench-wrapper /usr/bin/tbench
RUN chmod +x /usr/bin/podman /usr/bin/harbor /usr/bin/tbench

# Record the installed Harbor version in the picker's form ("v0.28.0") for the
# dashboard's update check (read back by record_install in lib/commands.sh).
RUN mkdir -p /usr/share/homelab \
    && v="$(/opt/harbor/venv/bin/python -c 'import importlib.metadata; print(importlib.metadata.version("harbor"))')" \
    && test -n "$v" && echo "v$v" > /usr/share/homelab/release
