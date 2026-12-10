# shellcheck shell=bash
cmd_build() {
    local app="$1"
    [[ -d "$APPS_DIR/$app" ]] || { echo "Error: no app directory at $APPS_DIR/$app" >&2; exit 1; }
    echo "==> Building image for '$app' using $RUNTIME..."
    # CACHE_BUST lets Dockerfiles opt out of layer caching from a given step
    # (e.g. re-resolving an upstream release tag); unused build args are ignored.
    # .buildarg wizard selections arrive as extra --build-arg pairs.
    local -a extra_args=()
    mapfile -t extra_args < <(wizard_build_args "$app")
    # Apps that need a container toolchain close to the host's (e.g. kernel
    # module builds) can ship Dockerfile.ubuntu + Dockerfile.arch instead of a
    # single Dockerfile; pick the one matching this host's distro family.
    local -a dockerfile_args=()
    if [[ -f "$APPS_DIR/$app/Dockerfile.ubuntu" && -f "$APPS_DIR/$app/Dockerfile.arch" ]]; then
        local variant
        variant="$(host_distro_family)"
        echo "==> Detected ${variant}-family host; using Dockerfile.${variant}"
        dockerfile_args=(-f "$APPS_DIR/$app/Dockerfile.${variant}")
    fi
    # distrobox-deps: lets Ubuntu Dockerfiles preinstall distrobox-init's
    # first-start packages (lib/distrobox-deps/apt.sh) from one shared list.
    # Dockerfiles that don't reference it are unaffected.
    $RUNTIME build --build-arg CACHE_BUST="$(date +%s)" \
        --build-context distrobox-deps="$SCRIPT_DIR/lib/distrobox-deps" \
        "${extra_args[@]+"${extra_args[@]}"}" \
        "${dockerfile_args[@]+"${dockerfile_args[@]}"}" \
        -t "$(image_name "$app")" "$APPS_DIR/$app"
    record_install "$app"
}

# ── Install records ──────────────────────────────────────────────────────────
# What a build actually installed, for the dashboard's update check (tui/
# installed.go). A release picker's "latest" is only resolved inside the
# Dockerfile, so each app with a .buildarg page writes the version it ended up
# with to /usr/share/homelab/release, in the picker's own form ("v1.4.0"),
# and it is read back here once, while the image is fresh.
#
# The record lives in the state directory, not the tree: a release install's
# tree is versioned and pruned by `homelab update`, and this has to outlive that.
# IMAGE_ID ties it to the image it describes, so the dashboard ignores a record
# whose image was rebuilt or removed some other way. Best-effort throughout: a
# missing record costs the update marker, never the install.
install_record_dir()        { printf '%s\n' "${XDG_STATE_HOME:-$HOME/.local/state}/homelab/installed"; }
legacy_install_record_dir() { printf '%s\n' "${XDG_STATE_HOME:-$HOME/.local/state}/linux-tools/installed"; }

app_has_release_picker() {
    compgen -G "$APPS_DIR/$1/wizard/*.buildarg" >/dev/null
}

record_install() {
    local app="$1" image dir release="" image_id args="" tok
    image="$(image_name "$app")"
    dir="$(install_record_dir)"
    image_id="$($RUNTIME image inspect --format '{{.Id}}' "$image" 2>/dev/null)" || return 0
    if app_has_release_picker "$app"; then
        release="$($RUNTIME run --rm --pull=never --network=none --entrypoint cat \
            "$image" /usr/share/homelab/release 2>/dev/null | head -1 | tr -d '[:space:]')" || release=""
        [[ -n "$release" ]] || echo "==> Note: '$app' recorded no release; the dashboard cannot check it for updates" >&2
    fi
    while IFS= read -r tok; do
        [[ "$tok" == --build-arg ]] || args+="${args:+ }$tok"
    done < <(wizard_build_args "$app")
    mkdir -p "$dir" || return 0
    {
        printf 'RELEASE=%s\n' "$release"
        printf 'ARGS=%s\n' "$args"
        printf 'VARIANT=%s\n' "$(wizard_create_variant "$app")"
        printf 'IMAGE_ID=%s\n' "$image_id"
        printf 'BUILT_AT=%s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
    } > "$dir/$app.tmp" && mv "$dir/$app.tmp" "$dir/$app"
    rm -f "$(legacy_install_record_dir)/$app"
    [[ -n "$release" ]] && echo "==> Installed '$app' release ${release}"
    return 0
}

cmd_create() {
    local app="$1" box image
    box="$(box_name "$app")"; image="$(active_image_name "$app")"
    if box_exists "$app"; then
        echo "==> Distrobox '$box' already exists, skipping"
        return
    fi
    echo "==> Creating distrobox '$box'..."
    # A .runtime wizard page may select a variant (e.g. amd/nvidia). When set:
    #   create_flags.<variant>  overrides create_flags (podman --additional-flags)
    #   create_args.<variant>   supplies distrobox-level args (e.g. --nvidia) that
    #                           cannot be passed through --additional-flags
    # With no wizard selection (non-interactive create), the plain create_flags
    # file is used, preserving previous behavior.
    local variant
    variant="$(wizard_create_variant "$app")"
    local flags_file="$APPS_DIR/$app/create_flags"
    [[ -n "$variant" && -f "$APPS_DIR/$app/create_flags.$variant" ]] \
        && flags_file="$APPS_DIR/$app/create_flags.$variant"

    local -a create_cmd=(distrobox create --name "$box" --image "$image" --yes --no-entry)
    if [[ -n "$variant" && -f "$APPS_DIR/$app/create_args.$variant" ]]; then
        local extra_create_args
        extra_create_args="$(cat "$APPS_DIR/$app/create_args.$variant")"
        # Word-split intentionally: file holds distrobox flags like "--nvidia".
        # shellcheck disable=SC2206
        create_cmd+=($extra_create_args)
    fi
    [[ -f "$flags_file" ]] && create_cmd+=(--additional-flags "$(cat "$flags_file")")
    "${create_cmd[@]}"
}

resolve_export_bin() {
    local box="$1" name="$2" output bin_path
    if ! output=$(distrobox enter "$box" -- bash -c 'command -pv "$1"' _ "$name"); then
        echo "Error: binary lookup failed for '$name' in '$box'." >&2
        return 1
    fi
    bin_path=$(printf '%s\n' "$output" | sed -n '/^\//p')
    if [[ -z "$bin_path" ]]; then
        echo "Error: cannot find '$name' inside container '$box'." >&2
        return 1
    fi
    printf '%s\n' "$bin_path"
}

write_desktop_entry() {
    local app="$1" box="$2" name="$3" display_name="$4" exec_line="$5" terminal="$6" categories="$7" comment="$8" desktop_dir="$9"
    local local_icon esc_display_name
    local_icon=$(resolve_icon "$app" "$box" "$name")
    esc_display_name=$(desktop_escape "$display_name")
    cat > "$desktop_dir/${box}-${name}.desktop" << DESKTOPEOF
[Desktop Entry]
Name=${esc_display_name}
Comment=${comment}
Exec=${exec_line}
Icon=${local_icon:-utilities-terminal}
Terminal=${terminal}
Type=Application
Categories=${categories}
DESKTOPEOF
    echo "   Created: $desktop_dir/${box}-${name}.desktop"
    [[ -n "$local_icon" ]] && echo "   Icon:    $local_icon" \
        || echo "   Icon:    not found, place icon.png in apps/${app}/ to set one"
}

remove_box_shortcuts() {
    local box="$1"
    rm -f "$HOME/.local/share/applications/${box}"-*.desktop
    rm -f "$HOME/.local/share/icons/hicolor/256x256/apps/${box}"-*.png
    rm -f "$HOME/.local/share/icons/hicolor/scalable/apps/${box}"-*.svg
}

cmd_export() {
    local app="$1" box
    box="$(box_name "$app")"
    local exports_file="$APPS_DIR/$app/exports"
    [[ -f "$exports_file" ]] || { echo "No exports file found, skipping"; return; }

    # First entry initializes a fresh Distrobox. Keep its output visible and
    # stop on failure before looking up binaries or changing existing shortcuts.
    echo "==> Initializing distrobox '$box'..."
    if ! distrobox enter "$box" -- true; then
        echo "Error: failed to initialize '$box'; exports were not installed." >&2
        return 1
    fi

    local term t_prefix desktop_dir app_desc
    term=$(pick_terminal)
    t_prefix=$(terminal_exec_prefix "$term")
    desktop_dir="$HOME/.local/share/applications"
    app_desc="$(app_description "$app")"
    mkdir -p "$desktop_dir"

    # Remove terminal shortcut before running distrobox-export so it isn't
    # visible in the shared home dir and re-exported with a doubled prefix.
    rm -f "$desktop_dir/${box}-terminal.desktop"

    while IFS=: read -r type name extra <&3; do
        [[ -z "$type" || "$type" == \#* ]] && continue
        name="$(trim "$name")"
        extra="$(trim "$extra")"
        case "$type" in
            app)
                local display_name="${extra:-$name}"
                echo "==> Exporting desktop app '$name'..."
                # distrobox-export also searches $XDG_DATA_HOME/applications, which
                # is the shared ~/.local/share/applications: any host entry whose
                # Exec or Name contains $name (a launcher's own link handler, say)
                # would be re-exported as a broken duplicate. Point it at a path
                # that doesn't exist so only the image's own entries are searched.
                distrobox enter "$box" -- env XDG_DATA_HOME=/nonexistent \
                    distrobox-export --app "$name" || return
                local app_desktop="$HOME/.local/share/applications/${box}-${name}.desktop"
                if [[ -f "$app_desktop" ]]; then
                    local esc_repl
                    esc_repl=$(sed_escape_repl "$display_name")
                    sed -i "s|^Name=.*|Name=${esc_repl} (on ${box})|" "$app_desktop"
                    ! grep -q '^Comment=' "$app_desktop" && \
                        sed -i "/^\[Desktop Entry\]/a Comment=Launching ${esc_repl} in ${box}" "$app_desktop"
                    local icon
                    icon=$(resolve_icon "$app" "$box" "$name")
                    [[ -n "$icon" ]] && sed -i "s|^Icon=.*|Icon=$(sed_escape_repl "$icon")|" "$app_desktop"
                    # Remove duplicate exports with a different desktop ID but same Name
                    local canonical_name f
                    canonical_name=$(grep -m1 '^Name=' "$app_desktop" | cut -d= -f2-)
                    for f in "$desktop_dir/"*"${box}"*.desktop; do
                        [[ -e "$f" ]] || continue
                        [[ "$f" == "$app_desktop" || "$f" == "$desktop_dir/${box}-terminal.desktop" ]] && continue
                        [[ "$(grep -m1 '^Name=' "$f" 2>/dev/null | cut -d= -f2-)" == "$canonical_name" ]] && rm -f "$f"
                    done
                fi
                ;;
            bin)
                echo "==> Exporting binary '$name' to ~/.local/bin..."
                local bin_path
                bin_path=$(resolve_export_bin "$box" "$name") || return
                distrobox enter "$box" -- distrobox-export --bin "$bin_path" --export-path "$HOME/.local/bin" || return
                ;;
            desktop)
                local display_name="${extra:-$name}"
                echo "==> Creating desktop entry for '$display_name'..."
                local bin_path app_exec app_flag
                bin_path=$(resolve_export_bin "$box" "$name") || return
                if [[ -n "$t_prefix" ]]; then
                    app_exec="${t_prefix} distrobox enter ${box} -- ${bin_path}"
                    app_flag="false"
                else
                    app_exec="distrobox enter ${box} -- ${bin_path}"
                    app_flag="true"
                fi
                write_desktop_entry "$app" "$box" "$name" "$display_name" \
                    "$app_exec" "$app_flag" "Development;" \
                    "Launching $(desktop_escape "$name") in ${box}" "$desktop_dir"
                ;;
            gui)
                local display_name="${extra:-$name}"
                echo "==> Creating GUI desktop entry for '$display_name'..."
                local bin_path
                bin_path=$(resolve_export_bin "$box" "$name") || return
                write_desktop_entry "$app" "$box" "$name" "$display_name" \
                    "distrobox enter ${box} -- ${bin_path}" "false" "System;" \
                    "Launching $(desktop_escape "$display_name") in ${box}" "$desktop_dir"
                ;;
            *)
                echo "Warning: unknown export type '$type'" >&2
                ;;
        esac
    done 3< "$exports_file"

    # Terminal shortcut is created after all app exports so distrobox-export
    # doesn't pick it up from the shared home dir and double-export it.
    local term_exec term_flag esc_app_desc
    esc_app_desc=$(desktop_escape "$app_desc")
    if [[ -n "$t_prefix" ]]; then
        term_exec="${t_prefix} distrobox enter ${box}"
        term_flag="false"
    else
        term_exec="distrobox enter ${box}"
        term_flag="true"
    fi
    cat > "$desktop_dir/${box}-terminal.desktop" << DESKTOPEOF
[Desktop Entry]
Name=${esc_app_desc} (Terminal)
Comment=Terminal entering ${box}
Exec=${term_exec}
Icon=utilities-terminal
Terminal=${term_flag}
Type=Application
Categories=System;
DESKTOPEOF
    echo "==> Terminal shortcut: $desktop_dir/${box}-terminal.desktop"
}

cmd_rm() {
    local app="$1"
    local box

    # Container-less host-only apps have no box — delegate to install.sh uninstall.
    if is_hostonly_installer "$app"; then
        echo "==> '$app' is a host-only install — running install.sh uninstall on the host..."
        bash "$APPS_DIR/$app/install.sh" uninstall
        return
    fi

    # Read first: a bad list has to fail before the box is removed.
    local host_files path
    host_files="$(host_paths "$app")" || exit 1

    box="$(box_name "$app")"

    stop_box_processes "$app"
    # distrobox rm handles exported binaries; we handle the desktop files it leaves behind
    echo "==> Removing distrobox '$box'..."
    distrobox rm --force "$box"

    echo "==> Removing desktop shortcuts for '$box'..."
    remove_box_shortcuts "$box"

    while IFS= read -r path; do
        [[ -n "$path" && -e "$path" ]] || continue
        echo "==> Removing host files '$path'..."
        rm -rf -- "$path"
    done <<<"$host_files"
}

cmd_enter() {
    distrobox enter "$(box_name "$1")"
}

cmd_setup() {
    local app="$1"
    [[ -d "$APPS_DIR/$app" ]] || { echo "Error: no app directory at $APPS_DIR/$app" >&2; exit 1; }

    # Container-less host-only apps install straight to the host (systemd units,
    # host scripts, package deps) with no image or box, so skip build/create/export
    # entirely and just run install.sh on the host — where sudo has a real TTY.
    if is_hostonly_installer "$app"; then
        echo "==> '$app' is a host-only install (no container) — running install.sh on the host..."
        echo ""
        bash "$APPS_DIR/$app/install.sh" || { echo "Error: install.sh failed for '$app'" >&2; exit 1; }
        return  # dispatcher (homelab.sh) calls cmd_setup_finish next
    fi

    local renamed_from_file="$APPS_DIR/$app/renamed-from"
    if [[ -f "$renamed_from_file" ]]; then
        local previous_app prev_box
        read -r previous_app < "$renamed_from_file"
        if [[ -n "$previous_app" && "$previous_app" != "$app" ]]; then
            prev_box="$(box_name "$previous_app")"
            if box_exists "$previous_app"; then
                stop_box_processes "$previous_app"
                echo "==> Removing renamed Distrobox '$prev_box'..."
                distrobox rm --force "$prev_box"
            fi
            remove_box_shortcuts "$prev_box"
            if image_exists "$previous_app"; then
                echo "==> Removing renamed image '$(active_image_name "$previous_app")'..."
                remove_app_images "$previous_app"
            fi
        fi
    fi
    if box_exists "$app"; then
        stop_box_processes "$app"
        distrobox rm --force "$(box_name "$app")"
    fi
    remove_app_images "$app"
    cmd_build  "$app"
    cmd_create "$app"
    cmd_export "$app"
}

cmd_setup_finish() {
    local app="$1"
    echo ""
    echo "Done. '$app' is ready. Log out and back in if it doesn't appear in your app menu."
    local hint="$APPS_DIR/$app/post-install"
    [[ -f "$hint" ]] && echo "" && cat "$hint"
    # The README is deliberately not dumped here any more. The dashboard renders
    # it in a panel beside the app table, so printing the whole thing only buried
    # the "Done" line and any post-install hint above it under a screenful of
    # scrollback. A pointer keeps it discoverable for a plain CLI `homelab setup`.
    local readme="$APPS_DIR/$app/README.md"
    [[ -f "$readme" ]] && echo "" && echo "Docs: $readme"
    return 0
}

# ── Dashboard binary ─────────────────────────────────────────────────────────
# homelab-tui (see tui/) is Go, and most hosts have no Go toolchain. It is built
# through a ladder so it never becomes a hard dependency: an existing binary is
# reused, a host toolchain is used if there is one, otherwise a throwaway
# container does the build. A host with none of those has no dashboard, but
# every `homelab <command> <app>` still works.
#
# The Go module and build caches live in a named volume, so only the first
# container build pays for the 58 MB of module downloads.

TUI_DIR="$SCRIPT_DIR/tui"
TUI_BIN="$TUI_DIR/homelab-tui"
TUI_GO_IMAGE="docker.io/library/golang:1.25-alpine"
TUI_GO_VOLUME="homelab-go-cache"

# Is the built binary newer than every source it was built from?
#
# A release tree is the exception: it ships a binary built by CI, and its files
# all come out of one tarball with whatever mtimes tar gave them. Comparing
# those would be a coin flip that, when it lost, threw away the prebuilt binary
# and rebuilt it — the exact cost shipping it was meant to remove.
tui_bin_is_current() {
    [[ -x "$TUI_BIN" ]] || return 1
    if is_release_install; then
        return 0
    fi
    local f
    for f in "$TUI_DIR"/*.go "$TUI_DIR/go.mod" "$TUI_DIR/go.sum"; do
        [[ -f "$f" ]] || continue
        [[ "$f" -nt "$TUI_BIN" ]] && return 1
    done
    return 0
}

# CGO_ENABLED=0 is not optional: it produces a static binary, which is what
# lets a container-built (musl) binary run on a glibc host, and lets the
# dashboard run on the host at all.
tui_build_with_host_go() {
    echo "==> Building the dashboard with the host Go toolchain..."
    ( cd "$TUI_DIR" && CGO_ENABLED=0 go build -o "$TUI_BIN" . )
}

tui_build_with_container() {
    echo "==> Building the dashboard in a $TUI_GO_IMAGE container..."
    # /go holds both caches (GOPATH/pkg/mod and the build cache), so one volume
    # covers both. :z is a no-op where SELinux is not enabled.
    $RUNTIME run --rm \
        -v "$TUI_DIR":/src:z \
        -v "$TUI_GO_VOLUME":/go \
        -w /src \
        -e CGO_ENABLED=0 \
        -e GOCACHE=/go/build-cache \
        "$TUI_GO_IMAGE" \
        go build -o /src/homelab-tui .
}

# Build the dashboard binary. Never fatal: install and update must not fail
# over it, and the command-line interface works without it.
cmd_build_tui() {
    [[ -d "$TUI_DIR" ]] || return 0

    if tui_bin_is_current; then
        echo "==> Dashboard binary is up to date: $TUI_BIN"
        return 0
    fi

    if command -v go &>/dev/null; then
        tui_build_with_host_go || {
            echo "Warning: host Go build failed; the dashboard is unavailable." >&2
            return 0
        }
    elif [[ -n "${RUNTIME:-}" ]] && command -v "$RUNTIME" &>/dev/null; then
        tui_build_with_container || {
            echo "Warning: container build failed (no network on first run?);" >&2
            echo "         the dashboard is unavailable." >&2
            return 0
        }
    else
        echo "==> No Go toolchain and no container runtime; skipping the dashboard."
        echo "    Use 'homelab <command> <app>' instead; see 'homelab help'."
        return 0
    fi

    echo "==> Built: $TUI_BIN"
}

# ── Dashboard ────────────────────────────────────────────────────────────────
# A missing binary is built on the spot (the same ladder `homelab install` runs),
# so a clone that was never installed still opens the dashboard. So is a stale
# one in a checkout: after a pull or a local edit under tui/, launching the old
# binary silently runs the old dashboard, which looks exactly like the new code
# not working. A release install's shipped binary always counts as current
# (tui_bin_is_current), so this never rebuilds there; a failed rebuild keeps
# the old binary and still opens it.
#
#   HL_TUI_ASCII=1     plain Unicode markers instead of Nerd Font glyphs
#   HL_TUI_NO_MOUSE=1  no mouse reporting, so the terminal keeps text selection
cmd_menu() {
    tui_bin_is_current || cmd_build_tui
    if [[ ! -x "$TUI_BIN" ]]; then
        echo "Error: the dashboard could not be built (see above)." >&2
        echo "       Every action is available as 'homelab <command> <app>'; see 'homelab help'." >&2
        exit 1
    fi

    # --homelab is the absolute script rather than the exported `homelab`, so the
    # dashboard works from a clone that has never been installed.
    local -a args=(--apps-dir "$APPS_DIR" --homelab "$SCRIPT_DIR/homelab.sh")
    if [[ -n "${HL_TUI_ASCII:-}" ]]; then
        args+=(--ascii)
    fi
    if [[ -n "${HL_TUI_NO_MOUSE:-}" ]]; then
        args+=(--no-mouse)
    fi
    "$TUI_BIN" "${args[@]}"
}

# Append a line to a shell rc file exactly once, replacing any earlier
# homelab completion line that pointed somewhere else. Earlier installs
# wrote a path into ~/.bashrc; under the release layout that path is versioned,
# so without this every update would leave a dead line behind and add a new one.
install_bash_completion() {  # install_bash_completion <completion-file>
    local comp="$1" rc="$HOME/.bashrc"
    local want="source \"$comp\""

    [[ -f "$rc" ]] || touch "$rc"

    if grep -qF "$want" "$rc"; then
        echo "==> Completion already in ~/.bashrc"
        return
    fi

    if grep -qE 'completion/(tools|homelab)\.bash' "$rc"; then
        local backup
        backup="$rc.homelab.$(date +%Y%m%d-%H%M%S).bak"
        cp -p "$rc" "$backup"
        echo "==> Replacing a stale completion line in ~/.bashrc (backup: $backup)"
        sed -i '/completion\/\(tools\|homelab\)\.bash/d' "$rc"
        sed -i '/^# \(linux-tools\|homelab\) completion$/d' "$rc"
    fi

    printf '\n# homelab completion\n%s\n' "$want" >> "$rc"
    echo "==> Added completion to ~/.bashrc"
}

# zsh gets a conf.d fragment instead, so it survives shell-toolbox regenerating
# ~/.zshrc. The file is ours entirely, so it is rewritten rather than patched.
install_zsh_completion() {  # install_zsh_completion <completion-file>
    local comp="$1"
    local zsh_conf_dir="${XDG_CONFIG_HOME:-$HOME/.config}/zsh/conf.d"
    local zsh_fragment="$zsh_conf_dir/00-homelab-completion.zsh"

    [[ -d "$zsh_conf_dir" || -f "$HOME/.zshrc" ]] || return 0

    mkdir -p "$zsh_conf_dir"
    rm -f "$zsh_conf_dir/00-tools-completion.zsh"
    if [[ -f "$zsh_fragment" ]] && grep -qF "$comp" "$zsh_fragment"; then
        echo "==> Completion already in $zsh_fragment"
        return
    fi
    printf '# homelab completion\nautoload -Uz bashcompinit && bashcompinit\nsource "%s"\n' \
        "$comp" > "$zsh_fragment"
    echo "==> Wrote completion to $zsh_fragment"
}

# Exported entries made before icons were copied out of the tree point Icon= at
# <tree>/apps/<app>/icon.<ext>. In a release install that tree is a versioned
# directory, so the icon disappears once `homelab update` prunes it. Repoint any
# such entry at a stable copy taken from this tree. Runs on every install and
# update (install.sh calls `homelab.sh install`), and is a no-op once done.
migrate_icon_paths() {
    local f icon app ext base
    for f in "$HOME"/.local/share/applications/*-box-*.desktop; do
        [[ -f "$f" ]] || continue
        icon="$(sed -n 's/^Icon=//p' "$f" | head -1)"
        [[ "$icon" =~ /apps/([^/]+)/icon\.(png|svg)$ ]] || continue
        app="${BASH_REMATCH[1]}"; ext="${BASH_REMATCH[2]}"
        [[ -f "$APPS_DIR/$app/icon.$ext" ]] || continue
        base="${f##*/}"; base="${base%.desktop}"
        # <box>-<name>: the box is <app>-box, the rest is the export name.
        [[ "$base" == "$app-box-"* ]] || continue
        icon="$(install_bundled_icon "$APPS_DIR/$app/icon.$ext" "$app-box" "${base#"$app-box-"}" "$ext")" || continue
        sed -i "s|^Icon=.*|Icon=$(sed_escape_repl "$icon")|" "$f"
    done
}

cmd_install() {
    local dev=0 modify_rc=1
    while [[ $# -gt 0 ]]; do
        case "$1" in
            --dev)          dev=1;       shift ;;
            --no-modify-rc) modify_rc=0; shift ;;
            *) echo "Error: unknown option for install: $1" >&2; return 1 ;;
        esac
    done

    # A release install and a git checkout can coexist on one machine — they do
    # on the maintainer's — but exactly one of them owns ~/.local/bin/homelab.
    # A clone never takes that over silently, or you end up running whichever
    # was installed last without knowing which one that was.
    if ! is_release_install && [[ "$(hl_bin_owner)" == "release" && $dev -eq 0 ]]; then
        cat >&2 <<EOF
Error: $HL_BIN_LINK points at the release install
       ($(readlink -f "$HL_BIN_LINK" 2>/dev/null))

  Installing from this checkout would take it over. If that is what you want:

      ./homelab.sh install --dev

  To hand it back to the release install afterwards: re-run install.sh
EOF
        return 1
    fi

    # A release install links through `current`, not through the versioned
    # directory it resolves to, so both the command and the completion line
    # survive the next update. A checkout links to itself.
    local root="$SCRIPT_DIR"
    if is_release_install && [[ -L "$HL_CURRENT_LINK" ]]; then
        root="$HL_CURRENT_LINK"
    fi

    local bin_dir="$HOME/.local/bin"
    local target="$bin_dir/homelab"

    mkdir -p "$bin_dir"
    ln -sfn "$root/homelab.sh" "$target"
    echo "==> Linked: $target -> $root/homelab.sh"

    if (( modify_rc )); then
        install_bash_completion "$root/completion/homelab.bash"
        install_zsh_completion  "$root/completion/homelab.bash"
    fi

    migrate_icon_paths
    cmd_build_tui

    echo ""
    if (( modify_rc )); then
        echo "Done. Open a new shell or run: source ~/.bashrc / source ~/.zshrc"
    else
        echo "Done."
    fi
}

cmd_version() {
    local kind; kind="$(hl_install_kind)"
    echo "homelab $(hl_version)"
    echo "  install: $kind"
    echo "  tree:    $SCRIPT_DIR"
    if [[ -x "$TUI_BIN" ]]; then
        echo "  dashboard: built"
    else
        echo "  dashboard: not built (run 'homelab build-tui')"
    fi
}

# Update in place. The two install kinds update in the two different ways they
# were installed, and neither one is a special case of the other:
#
#   release install   re-run the bundled install.sh, which already knows how to
#                     download, verify, unpack and swap. There is exactly one
#                     implementation of that, and this is not a second one.
#   git checkout      git pull, then rebuild the dashboard from the new sources.
cmd_update() {
    local req_version="" check_only=0
    while [[ $# -gt 0 ]]; do
        case "$1" in
            --version) req_version="${2:-}"
                       [[ -n "$req_version" ]] || { echo "Error: --version needs a tag" >&2; return 1; }
                       shift 2 ;;
            --check)   check_only=1; shift ;;
            *) echo "Error: unknown option for update: $1" >&2; return 1 ;;
        esac
    done

    if (( check_only )) && [[ -n "$req_version" ]]; then
        echo "Error: --check cannot be combined with --version" >&2
        return 1
    fi

    if (( check_only )); then
        # The two install kinds are asked two different questions, because
        # `homelab update` does two different things. A checkout's version is a
        # git description, which can never equal a release tag — comparing it
        # against one reported an update every single time, and pointed at a
        # release that `homelab update` would not have installed anyway.
        if is_release_install; then
            local current latest
            current="$(hl_version)"
            echo "installed: $current"
            if ! latest="$(hl_latest_tag)"; then
                echo "latest:    could not be resolved (no releases published yet, no network, or GitHub is unreachable)"
                return 1
            fi
            echo "latest:    $latest"
            if [[ "$current" == "${latest#v}" ]]; then
                echo "You are up to date."
            else
                echo "Run 'homelab update' to install $latest."
            fi
            return 0
        fi

        command -v git &>/dev/null || { echo "Error: git not found" >&2; return 1; }
        git -C "$SCRIPT_DIR" rev-parse --git-dir &>/dev/null || {
            echo "Error: $SCRIPT_DIR is neither a release install nor a git checkout" >&2
            return 1
        }
        echo "installed: $(hl_version)"

        local upstream
        if ! upstream="$(git -C "$SCRIPT_DIR" rev-parse --abbrev-ref --symbolic-full-name '@{u}' 2>/dev/null)"; then
            echo "upstream:  none configured for this branch"
            return 1
        fi
        echo "upstream:  $upstream"
        if ! git -C "$SCRIPT_DIR" fetch --quiet 2>/dev/null; then
            echo "           could not be reached"
            return 1
        fi
        local behind
        behind="$(git -C "$SCRIPT_DIR" rev-list --count 'HEAD..@{u}' 2>/dev/null)" || behind=0
        if [[ "$behind" == "0" ]]; then
            echo "You are up to date."
        else
            echo "$behind commit(s) behind. Run 'homelab update' to pull them."
        fi
        return 0
    fi

    if is_release_install; then
        if ! is_managed_install; then
            echo "Error: this tree is a release tarball, but it is not the one" >&2
            echo "       $HL_CURRENT_LINK points at, so updating it in place" >&2
            echo "       would be a surprise. Run install.sh instead." >&2
            return 1
        fi
        local installer="$SCRIPT_DIR/install.sh"
        [[ -x "$installer" ]] || { echo "Error: no install.sh in $SCRIPT_DIR" >&2; return 1; }
        # --prefix is passed explicitly rather than left to install.sh's own
        # default: lib/release.sh has already worked out which root this tree
        # belongs to, and an update must land in that one, not in whichever the
        # environment would name.
        if [[ -n "$req_version" ]]; then
            exec "$installer" --prefix "$HL_DATA_DIR" --version "$req_version"
        fi
        exec "$installer" --prefix "$HL_DATA_DIR"
    fi

    # Git checkout.
    if [[ -n "$req_version" ]]; then
        echo "Error: --version applies to release installs." >&2
        echo "       In a checkout, use: git checkout $req_version" >&2
        return 1
    fi
    command -v git &>/dev/null || { echo "Error: git not found" >&2; return 1; }
    git -C "$SCRIPT_DIR" rev-parse --git-dir &>/dev/null \
        || { echo "Error: $SCRIPT_DIR is neither a release install nor a git checkout" >&2; return 1; }

    echo "==> Updating the checkout at $SCRIPT_DIR..."
    git -C "$SCRIPT_DIR" pull --ff-only
    cmd_build_tui
}

cmd_list() {
    printf "%-20s %-30s %-12s %s\n" "APP" "DESCRIPTION" "IMAGE" "BOX"
    printf "%-20s %-30s %-12s %s\n" "───────────────────" "─────────────────────────────" "───────────" "──────────"
    local app
    while IFS= read -r app; do
        local desc img_status box_status
        desc="$(app_description "$app")"
        if [[ -f "$APPS_DIR/$app/host-only" ]]; then
            img_status="host-only"
            box_status="host-only"
        else
            image_exists "$app" && img_status="built" || img_status="--"
            box_exists   "$app" && box_status="running" || box_status="--"
        fi
        [[ -f "$APPS_DIR/$app/unmaintained" ]] && box_status+="  (unmaintained)"
        printf "%-20s %-30s %-12s %s\n" "$app" "$desc" "$img_status" "$box_status"
    done < <(list_apps)
}
