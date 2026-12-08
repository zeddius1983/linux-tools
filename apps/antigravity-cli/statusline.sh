#!/usr/bin/env bash
# Antigravity CLI status line, styled to match apps/claude-code/statusline.sh
# and ~/.config/starship.toml (palette: gruvbox_dark).
#
#   left:  os_icon, dir, vcs (branch + status + ahead/behind)
#   right: model, agent / cycle_mode, context window, cache read/write,
#          quota remaining + reset countdown, context (user@host, ssh/root only), time
#
# Perf note: runs on every state update (5s timeout), so all JSON fields are
# pulled in a single jq call, git state in a single `status --porcelain=v2
# --branch` call parsed by one awk pass, and the clock in one `date` call.

input=$(cat)

# \x1f (unit separator) avoids bash's IFS whitespace-collapsing on empty fields.
IFS=$'\x1f' read -r \
  cwd model_name \
  ctx_in ctx_out ctx_size ctx_pct \
  cache_read cache_write \
  agent_name cycle_mode \
  quota_rem_pct quota_reset_secs \
  <<< "$(jq -r '
    ((.quota // {} | to_entries
      | map(select(.value.disabled != true and .value.remaining_fraction != null))
      | sort_by(.value.remaining_fraction) | .[0]) // null) as $q |
    [
      (.workspace.current_dir // .cwd // ""),
      (.model.display_name // ""),
      (.context_window.total_input_tokens // 0 | tostring),
      (.context_window.total_output_tokens // 0 | tostring),
      (.context_window.context_window_size // 0 | tostring),
      (.context_window.used_percentage | if . == null then "0" else ((. + 0.5) | floor | tostring) end),
      (.context_window.current_usage.cache_read_input_tokens // 0 | tostring),
      (.context_window.current_usage.cache_creation_input_tokens // 0 | tostring),
      (.agent.name // ""),
      (.cycle_mode // ""),
      (if $q == null then "" else ((($q.value.remaining_fraction * 100) + 0.5) | floor | tostring) end),
      (if $q == null or $q.value.reset_in_seconds == null then "" else ($q.value.reset_in_seconds | floor | tostring) end)
    ] | join("\u001f")
  ' <<< "$input" 2>/dev/null)"

[[ -z "$cwd" ]] && cwd="$PWD"
ctx_in=${ctx_in:-0}
ctx_out=${ctx_out:-0}
ctx_size=${ctx_size:-0}
ctx_pct=${ctx_pct:-0}
cache_read=${cache_read:-0}
cache_write=${cache_write:-0}
ctx_used=$((ctx_in + ctx_out))
cache_total=$((cache_read + cache_write))

# --- gruvbox_dark palette (24-bit truecolor SGR) ---
c_fg0='251;241;199'    # #fbf1c7  default ink
c_ink='40;40;40'       # #282828  dark ink, for light backgrounds (yellow)
c_bg1='60;56;54'       # #3c3836
c_bg3='102;92;84'      # #665c54
c_blue='69;133;136'    # #458588
c_aqua='104;157;106'   # #689d6a
c_green='152;151;26'   # #98971a
c_orange='214;93;14'   # #d65d0e
c_purple='177;98;134'  # #b16286
c_red='204;36;29'      # #cc241d
c_yellow='215;153;33'  # #d79921

bg() { printf '\e[48;2;%sm' "$1"; }
fg() { printf '\e[38;2;%sm' "$1"; }
reset=$'\e[0m'

fg_for() {
  case "$1" in
    "$c_yellow") printf '%s' "$c_ink" ;;
    *)           printf '%s' "$c_fg0" ;;
  esac
}

# detect_os_icon: read the host distro from /run/host/etc/os-release inside a
# Distrobox container, falling back to /etc/os-release and then generic Tux.
detect_os_icon() {
  local osr="" os_id="" os_like="" tok
  if [[ -r /run/host/etc/os-release ]]; then
    osr=/run/host/etc/os-release
  elif [[ -r /etc/os-release ]]; then
    osr=/etc/os-release
  fi
  if [[ -n "$osr" ]]; then
    IFS=$'\x1f' read -r os_id os_like <<< "$(awk -F= '
      $1=="ID"      {gsub(/"/,"",$2); id=$2}
      $1=="ID_LIKE" {gsub(/"/,"",$2); like=$2}
      END {print id"\x1f"like}' "$osr")"
  fi
  case "$os_id" in
    arch)                printf ''; return ;;
    manjaro|manjaro-arm) printf ''; return ;;
    ubuntu)              printf ''; return ;;
    linuxmint)           printf ''; return ;;
    debian|raspbian)     printf ''; return ;;
    fedora)              printf ''; return ;;
    rhel|centos)         printf ''; return ;;
    rocky|almalinux|ol)  printf ''; return ;;
    opensuse*|sled|sles) printf ''; return ;;
    gentoo)              printf ''; return ;;
    nixos)               printf ''; return ;;
    alpine)              printf ''; return ;;
  esac
  for tok in $os_like; do
    case "$tok" in
      arch)          printf ''; return ;;
      ubuntu)        printf ''; return ;;
      debian)        printf ''; return ;;
      fedora)        printf ''; return ;;
      rhel|centos)   printf ''; return ;;
      suse|opensuse) printf ''; return ;;
    esac
  done
  printf ''
}

sep=$'\ue0b0'
cap_l=$'\ue0b6'
cap_r=$'\ue0b4'
branch_icon=$'\uf126'
os_icon=$(detect_os_icon)
dir_icon=$'\uf115'
cache_icon=$'\uf0a0'
ctx_icon=$'\uf0e4'
clock_icon=$'\uf017'
agent_icon=$'\uf085'
ahead_icon=$'\u21e1'
behind_icon=$'\u21e3'
dirty_icon=$'\u25cf'
untracked_icon='?'

usage_color() { # used %: red >=80%, yellow >=50%, else green
  local pct=$1
  if   (( pct >= 80 )); then printf '%s' "$c_red"
  elif (( pct >= 50 )); then printf '%s' "$c_yellow"
  else                       printf '%s' "$c_green"
  fi
}

fmt_countdown() { # seconds remaining -> "3d4h" / "2h14m" / "45m"
  local secs=$1
  (( secs < 0 )) && secs=0
  local days=$((secs / 86400))
  local hours=$(((secs % 86400) / 3600))
  local mins=$(((secs % 3600) / 60))
  if (( days > 0 )); then
    printf '%dd%dh' "$days" "$hours"
  elif (( hours > 0 )); then
    printf '%dh%dm' "$hours" "$mins"
  else
    printf '%dm' "$mins"
  fi
}

fmt_num() {
  local n=$1
  if (( n >= 1000000 )); then
    printf '%d.%01dM' $((n / 1000000)) $(((n / 100000) % 10))
  elif (( n >= 1000 )); then
    printf '%d.%01dk' $((n / 1000)) $(((n / 100) % 10))
  else
    printf '%d' "$n"
  fi
}

# --- dir: p10k-style truncation (keep last component full, others to 1 char) ---
disp="$cwd"
if [[ "$cwd" == "$HOME" ]]; then
  disp="~"
elif [[ "$cwd" == "$HOME"/* ]]; then
  disp="~/${cwd#"$HOME"/}"
fi
IFS='/' read -ra parts <<< "$disp"
count=${#parts[@]}
dir_display=""
for i in "${!parts[@]}"; do
  seg="${parts[$i]}"
  [[ -z "$seg" ]] && continue
  if [[ $i -eq $((count - 1)) ]]; then
    dir_display+="/${seg}"
  elif [[ "$seg" == "~" ]]; then
    dir_display+="${seg}"
  else
    dir_display+="/${seg:0:1}"
  fi
done
[[ "$disp" == /* ]] || dir_display="${dir_display#/}"

# --- vcs: branch, ahead/behind and per-class change counts ---
vcs_branch="" vcs_status="" vcs_bg=$c_aqua
vcs_raw=$(git -C "$cwd" status --porcelain=v2 --branch 2>/dev/null)
if [[ -n "$vcs_raw" ]]; then
  IFS=$'\x1f' read -r vcs_branch vcs_ahead vcs_behind vcs_tracked vcs_untracked <<< "$(
    awk '
      /^# branch\.head / { head = $3 }
      /^# branch\.ab /   { ahead = $3 + 0; behind = -($4 + 0) }
      /^[12] /           { if (substr($2, 1, 1) != "." || substr($2, 2, 1) != ".") tracked++ }
      /^u /              { tracked++ }
      /^\? /             { untracked++ }
      END { printf "%s\x1f%d\x1f%d\x1f%d\x1f%d", head, ahead, behind, tracked, untracked }
    ' <<< "$vcs_raw"
  )"
  if [[ "$vcs_branch" == "(detached)" || -z "$vcs_branch" ]]; then
    vcs_branch=$(git -C "$cwd" rev-parse --short HEAD 2>/dev/null)
  fi
  (( vcs_tracked > 0 ))   && vcs_bg=$c_orange
  (( vcs_tracked > 0 ))   && vcs_status+=" ${dirty_icon}${vcs_tracked}"
  (( vcs_untracked > 0 )) && vcs_status+=" ${untracked_icon}${vcs_untracked}"
  (( vcs_ahead > 0 ))     && vcs_status+=" ${ahead_icon}${vcs_ahead}"
  (( vcs_behind > 0 ))    && vcs_status+=" ${behind_icon}${vcs_behind}"
fi

# --- context: user@host (ssh or root only) ---
context=""
if [[ -n "${SSH_CONNECTION:-}" || "$EUID" -eq 0 ]]; then
  context="$(whoami)@$(hostname -s)"
fi

time_str="$(date +'%H:%M:%S')"

# ---- assemble left side ----
line="${reset}$(fg "$c_orange")${cap_l}$(bg "$c_orange")$(fg "$c_fg0") ${os_icon} "
line+="$(bg "$c_yellow")$(fg "$c_orange")${sep}$(fg "$c_ink") ${dir_icon} ${dir_display} "
last_bg=$c_yellow
if [[ -n "$vcs_branch" ]]; then
  line+="$(bg "$vcs_bg")$(fg "$last_bg")${sep}$(fg "$(fg_for "$vcs_bg")") ${branch_icon} ${vcs_branch}${vcs_status} "
  last_bg=$vcs_bg
fi
line+="${reset}$(fg "$last_bg")${cap_r}${reset}"

# ---- assemble right side ----
right=""
prev_bg=""
add_seg() {
  local segbg=$1 text=$2
  if [[ -n "$prev_bg" ]]; then
    right+="$(bg "$segbg")$(fg "$prev_bg")${sep}"
  else
    right+="${reset}$(fg "$segbg")${cap_l}"
  fi
  right+="$(bg "$segbg")$(fg "$(fg_for "$segbg")") ${text} "
  prev_bg=$segbg
}

[[ -n "$model_name" ]] && add_seg "$c_purple" "$model_name"
if [[ -n "$agent_name" ]]; then
  add_seg "$c_blue" "${agent_icon} ${agent_name}"
elif [[ -n "$cycle_mode" ]]; then
  add_seg "$c_blue" "${agent_icon} ${cycle_mode}"
fi

if (( ctx_size > 0 )); then
  add_seg "$(usage_color "$ctx_pct")" "${ctx_icon} $(fmt_num "$ctx_used")/$(fmt_num "$ctx_size") ${ctx_pct}%"
elif (( ctx_used > 0 )); then
  add_seg "$c_green" "${ctx_icon} $(fmt_num "$ctx_used")"
fi

if (( cache_total > 0 )); then
  cache_pct=$(((cache_read * 100 + cache_total / 2) / cache_total))
  add_seg "$c_yellow" "${cache_icon} ${cache_pct}% ↓$(fmt_num "$cache_read") ↑$(fmt_num "$cache_write")"
fi

if [[ -n "$quota_rem_pct" ]]; then
  quota_used=$((100 - quota_rem_pct))
  quota_label="quota ${quota_rem_pct}%"
  if [[ -n "$quota_reset_secs" ]]; then
    quota_label+=" ${clock_icon}$(fmt_countdown "$quota_reset_secs")"
  fi
  add_seg "$(usage_color "$quota_used")" "$quota_label"
fi

[[ -n "$context" ]] && add_seg "$c_bg3" "$context"

add_seg "$c_bg1" "$time_str"

right+="${reset}$(fg "$prev_bg")${cap_r}${reset}"

printf '%s  %s' "$line" "$right"
