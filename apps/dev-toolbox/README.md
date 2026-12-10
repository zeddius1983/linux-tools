# dev-toolbox

<p>
  <img alt="Ubuntu: tested" src="https://img.shields.io/badge/-tested-brightgreen?logo=ubuntu&logoColor=E95420">
  <img alt="Linux Mint: tested" src="https://img.shields.io/badge/-tested-brightgreen?logo=linuxmint&logoColor=87CF3E">
  <img alt="CachyOS: untested" src="https://img.shields.io/badge/-untested-lightgrey?logo=cachyos&logoColor=00C2A0">
</p>

Selectable Node.js, Python, Go, Rust, JVM, and Firecrawl tooling, exported to the
host through Distrobox. Commands run in an Ubuntu environment while retaining
access to projects and caches in the shared home directory.

## Install

```bash
homelab setup dev-toolbox
```

The setup questions can also be answered on the command line, which asks
nothing and runs straight through. `homelab help dev-toolbox` lists the parameters
and their choices; any you leave out take their defaults:

```bash
homelab setup dev-toolbox TOOLS=node,uv,go
```

The interactive wizard lets you install Node.js, uv, Go, Rust, SDKMAN, language
servers, and Firecrawl CLI. Re-running setup updates selected tools and removes
deselected tools. Selecting Firecrawl also selects its managed Node.js runtime
dependency. Selecting Rust Analyzer also selects the managed Rust toolchain.

For a non-interactive install, set up the box and then run the installer:

```bash
homelab setup dev-toolbox
dev-toolbox-install --tools "node uv firecrawl go rust sdkman rust-lsp java-lsp kotlin-lsp"
```

Node.js defaults to major version 22. Override it for a manual install with
`--node-major` or `DEV_TOOLBOX_NODE_MAJOR`:

```bash
dev-toolbox-install --tools "node uv" --node-major 24
```

## Exported commands

| Command | Description |
|---|---|
| `dev-toolbox-install` | Install, update, or remove selected runtimes |
| `node` | Node.js runtime |
| `npm` | Node.js package manager |
| `npx` | Run commands from npm packages |
| `uv` | Python project and package manager |
| `uvx` | Run commands from Python packages |
| `firecrawl` | Search, scrape, crawl, and run Firecrawl agent jobs |
| `go` | Go toolchain: build, test, run, and module management |
| `gofmt` | Go source formatter |
| `rustup` | Rust toolchain manager |
| `rustc` | Rust compiler |
| `cargo` | Rust package manager and build tool |
| `bacon` | Background Rust checker |
| `rust-analyzer` | Rust language server |
| `sdk` | SDKMAN command wrapper for JVM toolchains |
| `jdtls` | Eclipse JDTLS Java language server |
| `kotlin-lsp` | Official Kotlin language server |

Examples:

```bash
node --version
npx cowsay "hello"
uv init example-project
uv run python --version
uvx ruff check .
firecrawl search "Linux containers" --limit 5
go build ./...
gofmt -l .
rustup toolchain install nightly
cargo test
bacon
sdk install java 21-tem
rust-analyzer --version
jdtls
kotlin-lsp
```

Enter the complete development environment when a workflow invokes several
tools internally:

```bash
distrobox enter dev-toolbox-box
```

## Persistent storage

| Path | Contents |
|---|---|
| `~/.local/share/dev-toolbox/node/` | Selected Node.js runtime, npm, and npx |
| `~/.local/share/dev-toolbox/uv/` | Selected uv and uvx binaries |
| `~/.local/share/dev-toolbox/firecrawl/` | Selected Firecrawl CLI npm package |
| `~/.local/share/dev-toolbox/go/` | Selected Go toolchain (GOROOT) |
| `~/go/` | Go module cache and `go install` binaries (GOPATH) |
| `~/.cargo/` | Cargo, cargo-installed tools, and Rust command shims |
| `~/.rustup/` | Rustup-managed Rust toolchains |
| `~/.sdkman/` | SDKMAN install and SDKMAN-managed candidates |
| `~/.local/share/dev-toolbox/jdtls/` | Selected Eclipse JDTLS payload |
| `~/.local/share/dev-toolbox/kotlin-lsp/` | Selected official Kotlin LSP payload |
| `~/.npm/` | npm download cache |
| `~/.cache/uv/` | uv package and build cache |
| `~/.local/share/uv/` | uv-managed Python versions and tools |

These paths and project directories are shared with the host by Distrobox.

## Notes

- **GitHub rate limit**: the installer resolves the latest Kotlin LSP release through the GitHub API, which allows 60 anonymous requests per hour per address. With `GITHUB_TOKEN` or `GH_TOKEN` set on the host (e.g. `export GH_TOKEN=$(gh auth token)` in `~/.zshrc`) it authenticates and gets 5000/hour; the variable passes into the box through `distrobox enter`. The token needs no permissions.

- Exported commands remain on the host when a runtime is deselected. Invoking
  one prints a clear installation message instead of falling through to a host
  runtime with the same name.
- Native npm modules and Python virtual environments are built against the
  container. Run them through the exported commands or from inside
  `dev-toolbox-box`, rather than directly with host runtimes.
- Rust native crates build inside the container with the dev-toolbox compiler
  and build dependencies. Configure JetBrains IDEs to use the exported
  `cargo`, `rustc`, and `rustup` commands from this app.
- Deselecting Rust during setup does not remove `~/.cargo` or `~/.rustup`, so
  existing Rust toolchains and cargo-installed tools are preserved.
- Go installs the latest stable release as a self-contained GOROOT under
  `~/.local/share/dev-toolbox/go`. GOPATH stays at its default `~/go`, so
  module caches and `go install` binaries are shared with the host and
  survive deselection. Add `~/go/bin` to your host PATH to run tools
  installed with `go install`.
- Go binaries built here run on the host directly when built with
  `CGO_ENABLED=0`, which produces a fully static executable. Default builds may
  link the container's glibc through cgo (via stdlib packages such as `net` and
  `os/user`), so set `CGO_ENABLED=0` for anything meant to run outside
  `dev-toolbox-box`.
- SDKMAN is exported as `sdk` by sourcing SDKMAN's shell function inside the
  wrapper. After installing a JDK, configure JetBrains IDEs to use
  `~/.sdkman/candidates/java/current`.
- Deselecting SDKMAN during setup does not remove `~/.sdkman`, so existing
  Java, Gradle, Kotlin, and other SDKMAN candidates are preserved.
- `jdtls` and `kotlin-lsp` prefer `~/.sdkman/candidates/java/current` when
  `JAVA_HOME` is not set. JDTLS needs Java 21 or newer; the official Kotlin LSP
  currently needs JDK 25.
- Deselecting `java-lsp` or `kotlin-lsp` removes only their payload directories
  under `~/.local/share/dev-toolbox`. Deselecting `rust-lsp` does not remove
  `~/.cargo` or `~/.rustup`.
- Good future wizard additions are `pnpm`, `bun`, and `deno` for JavaScript,
  plus `just` and `task` as language-independent project runners. Python CLI
  applications generally do not need dedicated entries because `uvx` runs them.
