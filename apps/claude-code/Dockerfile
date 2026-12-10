FROM docker.io/ubuntu:24.04

ENV DEBIAN_FRONTEND=noninteractive

# distrobox-init's first-start packages, preinstalled from the shared list so a
# fresh box doesn't download them (lib/distrobox-deps; context passed by homelab).
COPY --from=distrobox-deps . /tmp/distrobox-deps/
RUN sh /tmp/distrobox-deps/apt.sh && rm -rf /tmp/distrobox-deps

RUN apt-get update && apt-get install -y --no-install-recommends \
    curl \
    ca-certificates \
    git \
    jq \
    && rm -rf /var/lib/apt/lists/*

RUN curl -fsSL https://cli.github.com/packages/githubcli-archive-keyring.gpg \
       -o /usr/share/keyrings/githubcli-archive-keyring.gpg \
    && chmod go+r /usr/share/keyrings/githubcli-archive-keyring.gpg \
    && echo "deb [arch=$(dpkg --print-architecture) signed-by=/usr/share/keyrings/githubcli-archive-keyring.gpg] https://cli.github.com/packages stable main" \
       > /etc/apt/sources.list.d/github-cli.list \
    && apt-get update \
    && apt-get install -y --no-install-recommends gh \
    && rm -rf /var/lib/apt/lists/*

# Install Node.js (LTS) from NodeSource so `npx` is available for launching
# npx-based MCP servers (e.g. context7) that Claude Code connects to. Ubuntu's
# own nodejs package lags several major versions, so we use the NodeSource repo.
RUN curl -fsSL https://deb.nodesource.com/setup_22.x | bash - \
    && apt-get install -y --no-install-recommends nodejs \
    && rm -rf /var/lib/apt/lists/*

# Install Claude Code via the official native-binary install script.
# Run with an overridden HOME so the installer's $HOME/.local/bin/claude symlink
# lands in a build-time directory, then dereference it into /usr/bin/ (a path
# Distrobox's home-overlay does not hide at runtime).
RUN mkdir -p /opt/claude-install \
    && HOME=/opt/claude-install bash -c 'curl -fsSL https://claude.ai/install.sh | bash' \
    && cp -L /opt/claude-install/.local/bin/claude /usr/bin/claude \
    && chmod +x /usr/bin/claude \
    && rm -rf /opt/claude-install

# Optional host integrations, wired up by the setup wizard (wizard/00-statusline.packages).
# statusline.sh is bundled at a system path (the home overlay hides anything baked
# under $HOME); claude-code-install copies it into the shared ~/.claude/ on demand.
COPY statusline.sh /usr/share/claude-code/statusline.sh
COPY claude-code-install /usr/bin/claude-code-install
RUN chmod +x /usr/bin/claude-code-install /usr/share/claude-code/statusline.sh
