# homelab-tui — dashboard front-end (prototype)

A `gh-dash`-style dashboard for homelab: category tabs, an app table, and a
right-hand info panel showing the selected app's README as rendered markdown.
Built on the same stack gh-dash uses — Bubble Tea v2, Lip Gloss v2, Glamour v2.

Apps are listed by their `description` (e.g. "Dev Toolbox"), not their directory
name; the directory name remains the identity used for commands and paths, and
is what the footer and every action refer to.

See [`docs/tui-migration.md`](../docs/tui-migration.md) for the design.

**This is what `homelab` opens.** `homelab` (no arguments) launches the dashboard,
building it first if the binary is missing. There is no menu fallback any more;
if the build fails, every action is still available as `homelab <command> <app>`.

| Variable | Effect |
|---|---|
| `HL_TUI_ASCII=1` | plain Unicode markers instead of Nerd Font glyphs |
| `HL_TUI_NO_MOUSE=1` | no mouse reporting, so the terminal keeps text selection |

## Build

`homelab install` builds the binary, and `homelab build-tui` rebuilds it on demand.
Neither needs a Go toolchain on the host — the build walks a ladder so that Go
never becomes a dependency of using homelab:

| Rung | Condition | Cost |
|---|---|---|
| reuse | binary newer than every `*.go`, `go.mod`, `go.sum` | 0 |
| host Go | `go` on PATH (e.g. exported from `dev-toolbox`) | ~0.5s |
| container | a container runtime | 13s first ever, ~1s after |
| skip | neither | no dashboard; `homelab <command> <app>` still works |

The container rung runs `golang:1.25-alpine` (228 MB, pulled once) with
`/go` on a named volume — `homelab-go-cache` — so the 58 MB of module
downloads and the build cache survive between runs. Failures are never fatal:
install and update carry on, and the command-line interface does not need the
dashboard.

To force a rebuild, delete the binary: `rm tui/homelab-tui && homelab build-tui`.

Building by hand is still just:

```bash
cd tui
CGO_ENABLED=0 go build -o homelab-tui .
go test ./...
```

`CGO_ENABLED=0` is not optional — it produces a static binary, which is what
lets an alpine/musl container build run on a glibc host.

## Run

```bash
homelab                   # the normal way in

# or directly, which is what the gate does
./tui/homelab-tui --apps-dir apps

# print one frame and exit; no tty needed, useful for layout checks
./tui/homelab-tui --apps-dir apps --render --render-width 104

# render with a specific app selected
./tui/homelab-tui --apps-dir apps --render --render-app dev-toolbox

# render the wizard for an app instead of the dashboard
./tui/homelab-tui --apps-dir apps --render --render-app lmstudio --render-wizard setup

# press keys before drawing, to reach a screen that is not the first one
./tui/homelab-tui --apps-dir apps --render --render-app dev-toolbox \
    --render-wizard setup --render-keys "space,j,space,enter"
```

`--render` resolves a `.buildarg` page's versions inline rather than through the
event loop it does not have, so a release page draws its real contents instead
of "loading available versions…".

The README screenshots come from exactly this path —
[`scripts/screenshots.sh`](../scripts/screenshots.sh) renders each frame and
pipes it through [freeze](https://github.com/charmbracelet/freeze) — so an image
in the docs is reproducible rather than a photo of someone's terminal. Rerun it
after changing the dashboard's layout. It passes `--ascii`, because freeze
rasterises with a font that has no Nerd Font private-use glyphs.

## Footer

Two lines. The first is context for the selected app — its image reference
(or "installs to the host") and the commands it exports — and is taken over by
the filter prompt while filtering, or by the result of the last action. A status
message is cleared by the next keypress; it occupies a line that is otherwise
useful, so it must not become permanent. The second line is the key legend.

## Selection

The selected row is marked by a background running the full table width, not a
leading arrow. Each segment keeps its own foreground so state colour stays
readable, and only gains the background — wrapping an already-styled string
would be cut short by its own resets.

## Keys

| Key | Action |
|---|---|
| `↑`/`k` `↓`/`j` | move selection |
| `←`/`h` `→`/`l`, `tab`/`shift+tab` | previous / next category |
| `g` / `end` | first / last row |
| `PgDn` / `PgUp` | scroll the README panel |
| `n` | switch the panel between the README and release notes — it opens on the notes when the app has a newer release (see [Update check](#update-check)) |
| wheel | scroll the pane under the pointer — README on the right, app list on the left |
| click | open a README web link in the default browser |
| `/` | filter within the category |
| `⏎` / `s` | setup — the primary action: wizard, then the review screen |
| `b` `c` | build · create (wizard first when the app has pages for them) |
| `e` `r` | export · rm — run immediately |
| `o` | open a shell in the box |
| `R` | reload app and container state, and recheck updates bypassing the cache |
| `?` | toggle help |
| `q` / `esc` | quit |

## How actions run

Actions use `tea.ExecProcess`: the dashboard suspends, the bash backend gets the
real terminal so podman output streams normally, and the dashboard resumes and
refreshes container state when the command exits. It does not exec away.

## Wizard

`⏎`/`s`, `b` and `c` open the app's wizard pages natively (`wizardui.go`) when
it has any that declare that action. Every one of them ends at a review screen,
and setup shows that screen even for an app with no pages at all — it removes
the existing image and box before rebuilding, which is worth one keypress
rather than none. `b` and `c` are additive, so without pages they run straight
away. Answers are written to a state file and handed to bash as
`HL_SKIP_WIZARD=1 HL_WIZARD_STATE=<path>`, which `wizard_load_state`
(`lib/wizard.sh`) re-hydrates into `_WIZARD_SELECTIONS` so every existing
consumer — the apply handlers, `wizard_build_args`, `wizard_create_variant` —
works unchanged. Without those variables bash asks nothing: a plain
`homelab setup <app>` takes every page's default, and `homelab setup <app> KEY=value`
answers pages on the command line. The review screen shows that command for the
answers given (`runs: homelab setup comfyui COMFY_GPU=nvidia COMFY_REF=v0.39.0`),
so a dashboard run can be repeated from a shell. Each page's `KEY` is its
`param|` line, or its `arg|` name when it has none (`Page.ParamName`).

| Page type | Widget | Result |
|---|---|---|
| `.packages` | checklist, pre-ticked from each item's detect path | `PAGE_<name>` → the app's `-install --tools` run |
| `.mcp` | checklist | `PAGE_<name>` → `claude mcp add/remove` |
| `.buildarg` | single choice, items from the page's `releases\|owner/repo` or `items-cmd`, with release notes beside them | `BUILD_ARGS` → `--build-arg NAME=value` |
| `.runtime` | single choice | `VARIANT` → `create_flags.<value>`, plus `BUILD_ARGS` when the page has an `arg\|NAME` line |

A `.runtime` page's optional `arg|NAME` line makes the same answer a build arg
too, so one question can select both a base image and the container's GPU
passthrough (`apps/comfyui` picks AMD/NVIDIA that way). The *value* is passed,
not the shown label, so `NVIDIA (CUDA)|nvidia` yields `--build-arg NAME=nvidia`.

A `.buildarg` page's items reach the network (a GitHub API call, a
`git ls-remote`), so they are fetched off the update loop with a 30s timeout,
and Enter is held while that is in flight. If nothing comes back the page is
left unanswered and the build keeps its Dockerfile default — the same outcome as
the bash path.

### Alternative views

Two `.buildarg` pages that set the same `arg|NAME` are not two questions: one
build arg can only take one value, so they are alternative views of a single
step. The tab bar shows them as one tab naming both, `Release/Build`, with the
showing view underlined; `[` and `]` switch between them, wrapping. Each view
keeps its own selection, and the answer is the view showing when you move on —
only its `PAGE_` entry and build arg reach the state file. The first page in
file order is the default view, and the step sits where that page does.

`apps/llama-cpp` uses this for `LLAMA_REF`: `01-release.buildarg` lists
`latest` and the `vX.Y.Z` releases, `02-build.buildarg` lists `nightly` and the
`b####` builds. The review screen names the view the value came from
(`LLAMA_REF=nightly (Build)`), since the same word means different builds in
different views.

The grouping is by arg name alone, with no extra page syntax, which also turns
what used to be a latent bug — two pages passing one arg, the last silently
winning — into a defined behaviour. Only `.buildarg` pages group; a `.runtime`
page's `arg|` line is not considered. On the command line a group is one parameter
(`LLAMA_REF=`), which takes a value from any of its views.

### Release notes

A `.buildarg` page can name a GitHub repo instead of writing its own
`items-cmd`:

```
arg|FLM_REF
releases|FastFlowLM/FastFlowLM
```

The dashboard then fetches that repo's releases itself, which is what makes the
notes possible: one API call yields the tags, their dates and their markdown
bodies together, where the one-value-per-line `items-cmd` protocol can only
carry the tag. The notes for the highlighted version are rendered with Glamour
in a pane beside the list — `PgDn`/`PgUp` or the wheel scrolls them, and moving
the cursor starts the next version at its own top. Below 69 columns the pane is
dropped rather than squeezed; the version list is what the page is for.

Optional lines that go with it:

| Line | Effect |
|---|---|
| `tag-match\|regex` | offer only the releases whose tag matches, for a repo that publishes more than one product: `apps/orca` has `tag-match\|^v[0-9]+\.[0-9]+\.[0-9]+$` to hide the `mobile-android-v*` pre-releases between its desktop tags. It reads 100 releases (one request) and the page's count is then a count of matches. Keep the regex to what both RE2 (dashboard) and `grep -E` (`homelab help`) accept |
| `extra\|master` | a literal choice listed after the releases — a branch is not a release, and gets no notes (`apps/comfyui`) |
| `alias\|item\|tag-template` | an item that names no tag of its own but the newest tag of that shape, so it gets that release's notes: `apps/llama-cpp` has `alias\|latest\|v%s` on its Release view and `alias\|nightly\|b%s` on its Build view. Without a line, `latest` is an alias within the `notes-repo` template |
| `notes-repo\|owner/repo[\|tag-template[\|count]]` | notes for a page that keeps its own `items-cmd`: each value is matched to a release tag, with `%s` in the template standing for the value (`rust-v%s` for `apps/codex-cli`, whose values are bare versions of a `rust-v` tag) |

`notes-repo` is decoration on a list that already works, so a rate-limited or
offline lookup costs the notes only — never the versions. It also reads deeper
into the feed than a `releases|` page does (50 vs 10), because a repo that
publishes several trains from one repo interleaves them and the newest ten
releases may contain barely any of the tags being offered. A value of `latest`
is not a tag: it resolves to the newest release the template can name, labelled
with the tag it resolved to. Values the 50 entries do not reach are looked up
one tag at a time (a request each) — llama.cpp publishes a `b####` build per
commit, so its `vX.Y.Z` releases sit hundreds of entries apart.

`GITHUB_TOKEN` or `GH_TOKEN`, when set, is sent as a bearer token — anonymous
API calls are limited to 60 per hour per address. Nothing prompts for one, and
it needs no permissions: `export GH_TOKEN=$(gh auth token)` is enough. The
bash side does the same through `github_curl` (`lib/helpers.sh`).

`homelab help <app>` lists the same values from the bash side (`items-cmd`, or
`releases|` through `github_curl`, filtered by any `tag-match|`, plus any `extra|`); it has nowhere to put
notes, so it ignores `notes-repo` and `alias`.

Ticked state is what will exist *after* the run, not what to add: unticking an
already-installed tool removes it. The review screen before the run spells that
out as a `+`/`-` diff.

Deselecting everything on a page is an answer, not an absence — the page is
still written, with an empty value, so the apply handler removes what is
installed. `wizard_load_state` therefore tests each `PAGE_` variable for being
*defined* rather than non-empty.

A review screen with no pages behind it hands bash nothing — no state file — so
that run is an ordinary `homelab setup <app>`.

### The state file

Written under `$XDG_CACHE_HOME`/`~/.cache/homelab/wizard/`, in a `0700`
directory, with a random name created `O_EXCL` and mode `0600`, and deleted once
the run finishes. Two reasons it lives there rather than in `/tmp` or
`$XDG_RUNTIME_DIR`:

- **bash sources it.** A predictable path in a world-writable directory is a way
  for another local user to run commands as whoever is using the dashboard.
- **`$HOME` is the one thing Distrobox shares.** `/tmp` inside a container is not
  the host's `/tmp`, so a state file written there is invisible to the backend —
  which would mean a setup that rebuilds the app while discarding every answer.

That last failure is also guarded on the bash side: `wizard_require_state`
aborts when `HL_SKIP_WIZARD` is set and no state can be loaded, rather than
falling through to a default build.

A wizard shows one tab per page plus a trailing **Review**, in the same style as
the dashboard's category tabs. Unlike those, the tabs do not wrap: a wizard is a
linear flow, so `←`/`→` clamp at the ends rather than jumping from the first page
to the last. The tab bar replaced the old `step 1/2` counter — it carries the
same information and names the pages as well.

Tab labels come from the page's file name, not its `Title`: `01-statusline.packages`
reads as **Statusline**, where the title ("Optional Codex CLI Integrations") is a
sentence and too long for a tab. Words in `wizTabAcronyms` are spelled out in
full caps, so `00-gpu.runtime` tabs as **GPU**, not "Gpu" — extend that set when
a new page name needs it.

The header reads `<app>  Wizard · <action>`. The review screen spells the action
out in words via `actionNote()` before anything is committed, but on the pages
this dim suffix is the only thing distinguishing a `b` (build) wizard from an
`s` (setup) one.

Keys: `space` toggle/select, `a`/`n` all/none, `↑`/`↓` move, `←`/`→` (or `h`/`l`,
`tab`/`shift+tab`) change page, `⏎` next page or review, `esc` back a page (and out
of the wizard from the first), `q` cancel.

## Mouse

The wheel scrolls whichever pane the pointer is over: the README on the right,
the app list on the left. In a wizard it moves the cursor; toggling still takes
a keypress, since a wheel click is too easy to fire by accident on a screen
where every row changes what gets installed.

Left-click an HTTP or HTTPS link in an app README to open it in the host's
default browser. The dashboard uses `xdg-open` on the host.

Over the app list one notch is one row. Terminals report a physical notch as a
burst of events — usually three — which moved the selection several apps at a
time, so events closer together than `wheelNotch` (60ms, `main.go`) in the same
direction count as one. Reversing direction is never part of a burst. The
README panel is deliberately left un-coalesced: there a burst just scrolls the
page at a natural speed.

Mouse reporting is a `View` property in Bubble Tea v2 (`MouseMode`), set
alongside `AltScreen` in `altView()`. It is on by default, and the cost is that
the terminal no longer owns the wheel or drag — selecting text needs Shift in
most terminals. `--no-mouse` gives that back.

## Info panel

Takes half the terminal width. The only thing that overrides that is the
table's own 38-column minimum (`minTableWidth` in `main.go`), which bites below
about 79 columns — the panel gives width back rather than let the table header
wrap.

Below 81 columns (`minTableWidth + dividerWidth + minPanelWidth`) the panel is
dropped entirely and the table spans the full width. A README wrapped into 30-odd
columns is a stack of fragments, and the space is worth more as table; the
footer stops offering `PgDn`/`PgUp` when there is nothing to scroll.

Shows only the rendered `apps/<name>/README.md` — image and box state live in
the table columns, so repeating them here would just cost README rows. Rendered
with Glamour, cached per app and width, scrollable. Apps without a README show a
placeholder.

## Running from inside a container

The binary targets the host, where `podman`, `distrobox` and `homelab` are on
PATH. Run from inside a Distrobox container none of them exist, and
`exec.Command` just fails — which showed every app as "not built" with no error.

It now detects containerisation (`/run/.containerenv`, `/.dockerenv`, or
`$CONTAINER_ID`) and routes those commands through `distrobox-host-exec` —
including a wizard page's `items-cmd`, which then runs where the build will.

## Platform glyph

Each app carries a one-cell glyph beside its name saying where it runs:

| App kind | Glyph |
|---|---|
| containerised | Docker (`--ascii`: `◆`) |
| host-only (e.g. `shell-toolbox`, `nvidia-acs-service`, `nvidia-cdi-service`) | the host distro's logo, e.g. Mint (`--ascii`: `⌂`) |

## Update check

For every installed app with a release picker, the dashboard works out in the
background whether the picker now offers something newer than what is
installed. Nothing waits on it: the table draws immediately and the markers
arrive as each app's check finishes.

- **Installed** comes from the install record (`~/.local/state/homelab/installed/<app>`),
  written by `record_install` in `lib/commands.sh` after every build from the
  version the Dockerfile wrote to `/usr/share/homelab/release` (the
  convention is in `AGENTS.md`, "Release pickers record what they installed").
  A record whose `IMAGE_ID` is not the current image's is ignored, and an image
  built before records existed has none — those apps show nothing.
- **Available** is the app's own `.buildarg` pages, listed exactly as the picker
  would list them (`versionItems` in `updates.go`): a `releases|` page's one API
  call, or the page's `items-cmd`. Notes for an `items-cmd` page are fetched
  afterwards, through its `notes-repo|`, for the newer releases only.
- **Newer** is decided in `track` (`installed.go`): the candidates are items of
  the same tag prefix as the installed one (llama-cpp's `v…` Release page and
  `b…` Build page are separate tracks), compared numerically — feed order is
  publish order, and opencode publishes `v1.19.5` after `v2.2.0`. Pre-releases
  only count for a pre-release install, or when the track has nothing else
  (every llama.cpp `b####` is a GitHub pre-release). `latest`, aliases and
  `extra|` values never count; an install *of* one (`master`, `nightly`) shows
  as tracking a branch.

Answers are cached per app in `~/.cache/homelab/updates/<app>.json` for six
hours, keyed by the installed release so a rebuild recomputes at once; failures
are not cached. `R` rechecks everything, ignoring the cache.

The footer shows `installed → latest`, `installed (latest)` or
`installed (checking…)`.

The info panel opens on the release notes for an app with a newer release —
what changed is then the thing to read — and on the README otherwise
(`showsNotes` in `info.go`). That includes the moment a check finishes: an app
still selected when its `↑` arrives switches to its notes. Notes mode lists every
release between installed and latest, newest first, or the installed release's
own notes when it is current. `n` flips the panel for the selected app only;
moving to another app, or back, shows that app's default again. The picker lists
at most ten versions, so an install more than ten behind shows the ten newest.

## State columns

`VER.` shows the installed release (or `installed → latest` when an update is
out). `IMAGE` and `BOX` use glyphs for containerised apps and a `host` badge for
host-only ones:

| Column | Value | Meaning |
|---|---|---|
| VER. | `1.2.0` | installed release (from the install record) |
| VER. | `1.2.0 → 1.3.0` | installed release, with a newer release available |
| IMAGE | `✓` | image built |
| IMAGE | `↑` | image built, and its release picker offers a newer version |
| IMAGE | `✗` | not built |
| BOX | `●` | box exists and is running |
| BOX | `○` | box exists, stopped |
| BOX | `✗` | no box |
| IMAGE / BOX | `ʜᴏꜱᴛ` | host-only app — installs to the host, no image or box (`--ascii`: `(host)`) |

`?` shows this legend in the app. Every value is one cell, so the glyphs align
down the column by construction; the footer names the image reference in full
for the selected row.

It sits with the name rather than in its own column because it is a fixed
property of the app, not live state like IMAGE and BOX.

Every glyph — tab bar and rows alike — uses one colour (gruvbox blue,
`colGlyph` in `main.go`) so they read as a set. The shape already distinguishes
container from host, so colour only has to make them legible. The active tab
keeps its inverted styling, since a blue glyph on the accent background would
lose contrast.

All glyphs come from the `nf-linux` block (U+F300–F32F), including the Docker
logo, so they share a weight. Do **not** substitute `nf-md-docker` (U+F0868) to
get a heavier icon: it lives in a supplementary plane, and terminals render
those PUA codepoints double-width even though wcwidth — and so
`lipgloss.Width` — reports 1, which shifts every column right of it by a cell.

The host distro comes from os-release. Inside a Distrobox container
`/etc/os-release` describes the *container* (ubuntu), so
`/run/host/etc/os-release` is read first. Distros with no logo of their own
(CachyOS, EndeavourOS, …) fall back through `ID_LIKE` to a parent distro, and
anything still unresolved — including a completely failed detection — falls
back to the generic Tux glyph.

Nerd Font glyphs are written as explicit `\u` escapes rather than pasted
literals: they live in the Unicode private-use area and silently become empty
strings when they pass through tooling that does not preserve it. That is
exactly how the Docker glyph was lost once; there is now a test asserting no
glyph is empty.

## Icons

Nerd Font glyphs are used for category tabs and image state by default, as
gh-dash does. They render as tofu without a patched font, so `--ascii` swaps in
plain Unicode (`✓`, `✗`) instead. Run/stop dots (`●`/`○`) are plain Unicode in
both modes.

Tab counts are Unicode superscripts (`Development⁷`). For gh-dash's
parenthesised style instead, change `superscript()` in `main.go`.

## Categories

Read from `apps/<name>/category`, one line per app. Missing ⇒ `Other`.
Preferred tab order is in `Categories()` in `apps.go`; unknown names are
appended alphabetically.

## Status

| Piece | State |
|---|---|
| category tabs with counts | done |
| app table, terminal-width columns | done — no fixed 26-char budget |
| info panel: rendered README, scrollable | done |
| IMAGE / BOX table columns with glyphs | done |
| filter, help overlay, footer | done |
| actions via `ExecProcess` + state refresh | done |
| native wizard pages (checklist, single choice, review) | done — the review screen shows the equivalent `homelab … KEY=value` command |
| state-file bridge to bash | done, and now used by the wizard |
| `cmd_install` building the binary | done — ladder, never fatal |
| wiring `homelab` to launch it | done |
| retiring `lib/tui.sh` | done — no menu fallback, no `LT_NO_GO_TUI` |
| greying out `unmaintained` apps | done — dimmed, sorted last, flagged in the footer |

## Files

| File | Contents |
|---|---|
| `main.go` | model, update loop, rendering, theme |
| `apps.go` | app discovery, categories, podman/distrobox state |
| `wizard.go` | parser for the wizard page format |
| `wizardui.go` | wizard session: pages, review screen, state hand-off |
| `state.go` | state file rendering, cache paths, atomic cache writes |
| `info.go` | README and notes panel (Glamour), cached per app and width |
| `badges.go` | compatibility badge extraction and two-tone pill rendering |
| `links.go` | OSC 8 hyperlink hit-testing and browser launch for README clicks |
| `releases.go` | GitHub release/notes fetching for `.buildarg` pages |
| `notes.go` | release-notes rendering for the info panel |
| `installed.go` | install record loading and version track comparison |
| `updates.go` | background per-app update checks and caching |
| `version.go` | self-update check for release installs and footer label |
| `icons.go` | glyph sets, including the `--ascii` fallback |
| `platform.go` | host distro detection and platform glyphs |
| `host.go` | routing commands through `distrobox-host-exec` |
