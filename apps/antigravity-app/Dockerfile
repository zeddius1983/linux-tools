FROM docker.io/ubuntu:24.04

ENV DEBIAN_FRONTEND=noninteractive

# distrobox-init's first-start packages, preinstalled from the shared list so a
# fresh box doesn't download them (lib/distrobox-deps; context passed by tools).
COPY --from=distrobox-deps . /tmp/distrobox-deps/
RUN sh /tmp/distrobox-deps/apt.sh && rm -rf /tmp/distrobox-deps

# Electron/Chromium runtime libraries (upstream ships a tarball rather than a
# .deb, so shared libs must be installed explicitly), plus git/jq for agent
# workflows, libsecret-1-0 for host keyring safeStorage over D-Bus, Pulse/ALSA
# audio routing, and Noto fonts for emoji and CJK.
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    curl \
    git \
    jq \
    xdg-utils \
    libgtk-3-0t64 \
    libnss3 \
    libatk1.0-0t64 \
    libatk-bridge2.0-0t64 \
    libcups2t64 \
    libdrm2 \
    libgbm1 \
    libasound2t64 \
    libasound2-plugins \
    libxcomposite1 \
    libxdamage1 \
    libxfixes3 \
    libxrandr2 \
    libxkbcommon0 \
    libpango-1.0-0 \
    libcairo2 \
    libsecret-1-0 \
    libpulse0 \
    libxss1 \
    libxtst6 \
    libgl1 \
    libegl1 \
    libnotify4 \
    fonts-noto-core \
    fonts-noto-color-emoji \
    fonts-noto-cjk \
    && rm -rf /var/lib/apt/lists/* \
    && printf 'pcm.!default pulse\nctl.!default pulse\n' > /etc/asound.conf

# gh, from GitHub's official APT repo; shares ~/.config/gh with the host.
RUN curl -fsSL https://cli.github.com/packages/githubcli-archive-keyring.gpg \
       -o /usr/share/keyrings/githubcli-archive-keyring.gpg \
    && chmod go+r /usr/share/keyrings/githubcli-archive-keyring.gpg \
    && echo "deb [arch=$(dpkg --print-architecture) signed-by=/usr/share/keyrings/githubcli-archive-keyring.gpg] https://cli.github.com/packages stable main" \
       > /etc/apt/sources.list.d/github-cli.list \
    && apt-get update \
    && apt-get install -y --no-install-recommends gh \
    && rm -rf /var/lib/apt/lists/*

# Antigravity App release selected by wizard/00-release.buildarg: a bare version
# ("2.39.0") from the auto-updater feed, or "latest". Each entry maps a version
# to its GCS execution_id. CACHE_BUST is fresh on every `tools build/setup`, so
# "latest" is never satisfied by a stale layer.
ARG CACHE_BUST=0
ARG AGY_APP_RELEASE=latest
RUN echo "==> Installing Antigravity App ${AGY_APP_RELEASE} (cache-bust: ${CACHE_BUST})" \
    && case "$(dpkg --print-architecture)" in \
         amd64) arch_dir=linux-x64 ;; \
         arm64) arch_dir=linux-arm ;; \
         *) echo "unsupported architecture: $(dpkg --print-architecture)" >&2; exit 1 ;; \
       esac \
    && curl --proto '=https' --tlsv1.2 -fsSL --retry 3 \
        "https://antigravity-hub-auto-updater-974169037036.us-central1.run.app/releases" \
        -o /tmp/agy-releases.json \
    && req="${AGY_APP_RELEASE#v}" \
    && if [ "$req" = latest ]; then \
         entry="$(jq -c '.[0] // empty' /tmp/agy-releases.json)"; \
       else \
         entry="$(jq -c --arg v "$req" 'first(.[] | select(.version == $v)) // empty' /tmp/agy-releases.json)"; \
       fi \
    && test -n "$entry" || { echo "Antigravity App release not found: '${AGY_APP_RELEASE}'" >&2; exit 1; } \
    && version="$(printf '%s' "$entry" | jq -r '.version')" \
    && exec_id="$(printf '%s' "$entry" | jq -r '.execution_id')" \
    && test -n "$version" && test -n "$exec_id" \
    && echo "==> Antigravity App ${version} (${arch_dir})" \
    && curl --proto '=https' --tlsv1.2 -fSL --retry 3 \
        "https://storage.googleapis.com/antigravity-public/antigravity-hub/${version}-${exec_id}/${arch_dir}/Antigravity.tar.gz" \
        -o /tmp/Antigravity.tar.gz \
    && mkdir -p /opt/antigravity-app \
    && tar -xzf /tmp/Antigravity.tar.gz --strip-components=1 -C /opt/antigravity-app \
    && rm -f /tmp/Antigravity.tar.gz /tmp/agy-releases.json \
    && test -x /opt/antigravity-app/antigravity \
    && mkdir -p /usr/share/linux-tools \
    && echo "$version" > /usr/share/linux-tools/release \
    && test -s /usr/share/linux-tools/release

# Wrapper in /usr/bin (where `command -pv` searches for gui:/bin: exports).
COPY antigravity-app /usr/bin/antigravity-app
RUN chmod 0755 /usr/bin/antigravity-app
