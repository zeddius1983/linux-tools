FROM docker.io/ubuntu:24.04

ENV DEBIAN_FRONTEND=noninteractive

# distrobox-init's first-start packages, preinstalled from the shared list so a
# fresh box doesn't download them (lib/distrobox-deps; context passed by tools).
COPY --from=distrobox-deps . /tmp/distrobox-deps/
RUN sh /tmp/distrobox-deps/apt.sh && rm -rf /tmp/distrobox-deps

# curl fetches the release archive below and lets distrobox-host-exec bootstrap
# host-spawn on a fresh box. git and jq support agent workflows and status lines.
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    curl \
    git \
    jq \
    && rm -rf /var/lib/apt/lists/*

# gh, from GitHub's official APT repo; shares ~/.config/gh with the host.
RUN curl -fsSL https://cli.github.com/packages/githubcli-archive-keyring.gpg \
       -o /usr/share/keyrings/githubcli-archive-keyring.gpg \
    && chmod go+r /usr/share/keyrings/githubcli-archive-keyring.gpg \
    && echo "deb [arch=$(dpkg --print-architecture) signed-by=/usr/share/keyrings/githubcli-archive-keyring.gpg] https://cli.github.com/packages stable main" \
       > /etc/apt/sources.list.d/github-cli.list \
    && apt-get update \
    && apt-get install -y --no-install-recommends gh \
    && rm -rf /var/lib/apt/lists/*

# Antigravity CLI release selected by wizard/00-release.buildarg: a bare version
# tag ("1.5.26") from google-antigravity/antigravity-cli, or "latest".
# "latest" is resolved through the /releases/latest redirect to avoid GitHub API
# rate limits. CACHE_BUST is fresh on every `tools build/setup`, so "latest" is
# never satisfied by a stale layer.
ARG CACHE_BUST=0
ARG AGY_CLI_RELEASE=latest
RUN echo "==> Installing Antigravity CLI ${AGY_CLI_RELEASE} (cache-bust: ${CACHE_BUST})" \
    && case "$(dpkg --print-architecture)" in \
         amd64) arch=x64 ;; \
         arm64) arch=arm64 ;; \
         *) echo "unsupported architecture: $(dpkg --print-architecture)" >&2; exit 1 ;; \
       esac \
    && tag="${AGY_CLI_RELEASE#v}" \
    && if [ "$tag" = latest ]; then \
         tag="$(curl --proto '=https' --tlsv1.2 -fsSLI -o /dev/null -w '%{url_effective}' \
                https://github.com/google-antigravity/antigravity-cli/releases/latest)" \
         && tag="${tag##*/releases/tag/}"; \
       fi \
    && case "$tag" in [0-9]*) ;; \
         *) echo "not an Antigravity CLI release: '$tag'" >&2; exit 1 ;; esac \
    && echo "==> Antigravity CLI ${tag} (linux_${arch})" \
    && mkdir -p /tmp/agy-cli \
    && curl --proto '=https' --tlsv1.2 -fSL --retry 3 \
        "https://github.com/google-antigravity/antigravity-cli/releases/download/${tag}/agy_cli_linux_${arch}.tar.gz" \
        -o /tmp/agy-cli/agy.tar.gz \
    && tar -xzf /tmp/agy-cli/agy.tar.gz -C /tmp/agy-cli antigravity \
    && install -m 0755 /tmp/agy-cli/antigravity /usr/bin/agy \
    && rm -rf /tmp/agy-cli \
    && /usr/bin/agy --version \
    && mkdir -p /usr/share/linux-tools \
    && ver="$(/usr/bin/agy --version | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1 || true)" \
    && echo "${ver:-$tag}" > /usr/share/linux-tools/release \
    && test -s /usr/share/linux-tools/release

# Optional host integrations, wired up by wizard/01-statusline.packages.
# Writes to ~/.gemini/antigravity-cli/ on the host via the shared home.
COPY antigravity-cli-install /usr/bin/antigravity-cli-install
COPY statusline.sh /usr/share/antigravity-cli/statusline.sh
RUN chmod 0755 /usr/bin/antigravity-cli-install /usr/share/antigravity-cli/statusline.sh
