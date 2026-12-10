#!/usr/bin/env bash
# Antigravity CLI status line, styled to match apps/claude-code/statusline.sh
# and ~/.config/starship.toml (palette: gruvbox_dark).
#
#   left:  os_icon, dir, vcs (branch + status + ahead/behind), pull request
#   right: model, agent / cycle_mode, context window, cache read/write,
#          5h/7d quotas + reset countdowns, context (user@host, ssh/root only), time
#
# Perf note: runs on every state update (5s timeout), so all JSON fields are
# pulled in a single jq call, git state in a single `status --porcelain=v2
# --branch` call parsed by one awk pass, PR state is cached in $TMPDIR (90s TTL),
# and the clock + epoch share one `date` call.

input=$(cat)

# \x1f (unit separator) avoids bash's IFS whitespace-collapsing on empty fields.
IFS=$'\x1f' read -r \
  cwd model_name \
  ctx_in ctx_out ctx_size ctx_pct \
  cache_read cache_write \
  agent_name cycle_mode \
  five_h_rem five_h_reset \
  seven_d_rem seven_d_reset \
  quota_rem_pct quota_reset_secs \
  <<< "$(jq -r '
    def q_rem:
      if . == null then ""
      else (((.value.remaining_fraction * 100) + 0.5) | floor
        | if . < 0 then 0 elif . > 100 then 100 else . end | tostring)
      end;
    def q_reset:
      if . == null then ""
      elif .value.reset_in_seconds != null then (.value.reset_in_seconds | floor | tostring)
      elif (.value.reset_time // "") != "" then
        (try (((.value.reset_time | sub("\\.[0-9]+Z$"; "Z") | fromdateiso8601) - now) | floor | tostring) catch "")
      else ""
      end;
    ((.model.id // .model.display_name // "") | ascii_downcase) as $model_lc |
    (if ($model_lc | test("claude|opus|sonnet|haiku|gpt|openai|\\bo[134]\\b")) then "3p-"
     elif $model_lc != "" then "gemini-"
     else "" end) as $qpref |
    (.quota // {} | to_entries
      | map(select(.value.disabled != true and .value.remaining_fraction != null))) as $all_q |
    (if $qpref != "" then ($all_q | map(select(.key | ascii_downcase | startswith($qpref)))) else [] end) as $pref_q |
    (if ($pref_q | length) > 0 then $pref_q else $all_q end) as $pool |
    ($pool | map(select(.key | test("(^|[-_])(5h|five[_-]?h)"; "i")))
      | sort_by(.value.remaining_fraction) | .[0] // null) as $q5 |
    ($pool | map(select(.key | test("(^|[-_])(weekly|7d|seven[_-]?d)"; "i")))
      | sort_by(.value.remaining_fraction) | .[0] // null) as $q7 |
    (if $q5 == null and $q7 == null then ($pool | sort_by(.value.remaining_fraction) | .[0] // null) else null end) as $qfb |
    [
      (.workspace.current_dir // .cwd // ""),
      (.model.display_name // .model.id // ""),
      (.context_window.total_input_tokens // 0 | tostring),
      (.context_window.total_output_tokens // 0 | tostring),
      (.context_window.context_window_size // 0 | tostring),
      (.context_window.used_percentage | if . == null then "0" else ((. + 0.5) | floor | tostring) end),
      (.context_window.current_usage.cache_read_input_tokens // 0 | tostring),
      (.context_window.current_usage.cache_creation_input_tokens // 0 | tostring),
      (.agent.name // ""),
      (.cycle_mode // ""),
      ($q5 | q_rem),
      ($q5 | q_reset),
      ($q7 | q_rem),
      ($q7 | q_reset),
      ($qfb | q_rem),
      ($qfb | q_reset)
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

osc8() { # $1=url $2=text
  if [[ -n "$1" ]]; then
    printf '\e]8;;%s\e\\%s\e]8;;\e\\' "$1" "$2"
  else
    printf '%s' "$2"
  fi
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
pr_icon=$'\uf407'
agent_icon=$'\uf085'
ahead_icon=$'\u21e1'
behind_icon=$'\u21e3'
dirty_icon=$'\u25cf'
untracked_icon='?'

usage_color() { # 5h: used %: red >=80%, yellow >=50%, else green
  local pct=$1
  if   (( pct >= 80 )); then printf '%s' "$c_red"
  elif (( pct >= 50 )); then printf '%s' "$c_yellow"
  else                       printf '%s' "$c_green"
  fi
}

usage_color_weekly() { # 7d: red >=80%, purple >=50%, else blue (distinct hue from 5h)
  local pct=$1
  if   (( pct >= 80 )); then printf '%s' "$c_red"
  elif (( pct >= 50 )); then printf '%s' "$c_purple"
  else                       printf '%s' "$c_blue"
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
[[ -z "$dir_display" ]] && dir_display="/"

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

# --- clock: one `date` call feeds both the epoch (for cache TTL) and the
#     display time ---
read -r now time_str <<< "$(date +'%s %H:%M:%S')"

# --- pr: colour by review state; cached 90s in $TMPDIR to avoid hitting gh on
#     every status update, with a 3s timeout under agy's 5s runner limit ---
pr_number="" pr_url="" pr_state=""
pr_cache="${TMPDIR:-/tmp}/.agy-statusline-pr-$(id -u)"
if [[ -n "$vcs_branch" ]] && command -v gh >/dev/null 2>&1; then
  pr_key="$cwd@$vcs_branch"
  pr_line=""
  if [[ -r "$pr_cache" ]]; then
    pr_mtime=$(stat -c %Y "$pr_cache" 2>/dev/null || echo 0)
    (( now - pr_mtime < 90 )) && pr_line=$(grep -m1 -F "$pr_key"$'\x1f' "$pr_cache" 2>/dev/null)
  fi
  if [[ -z "$pr_line" ]]; then
    pr_json=$(cd "$cwd" && timeout 3 gh pr view --json number,url,reviewDecision 2>/dev/null)
    if [[ -n "$pr_json" ]]; then
      pr_line="$pr_key"$'\x1f'$(jq -r '[(.number|tostring), .url,
        (.reviewDecision // "" | ascii_downcase)] | join("\u001f")' <<< "$pr_json")
    else
      pr_line="$pr_key"$'\x1f\x1f\x1f'
    fi
    pr_tmp="${pr_cache}.$$"
    printf '%s\n' "$pr_line" > "$pr_tmp" 2>/dev/null \
      && mv -f "$pr_tmp" "$pr_cache" 2>/dev/null \
      || rm -f "$pr_tmp" 2>/dev/null || true
  fi
  IFS=$'\x1f' read -r _ pr_number pr_url pr_state <<< "$pr_line"
fi

pr_bg=$c_bg3
case "${pr_state:-}" in
  approved)                pr_bg=$c_green ;;
  changes_requested)       pr_bg=$c_red ;;
  review_required|pending) pr_bg=$c_yellow ;;
  *)                       pr_bg=$c_bg3 ;;
esac

# --- context: user@host (ssh or root only) ---
context=""
if [[ -n "${SSH_CONNECTION:-}" || "$EUID" -eq 0 ]]; then
  context="$(whoami)@$(hostname -s)"
fi

# ---- assemble left side ----
line="${reset}$(fg "$c_orange")${cap_l}$(bg "$c_orange")$(fg "$c_fg0") ${os_icon} "
line+="$(bg "$c_yellow")$(fg "$c_orange")${sep}$(fg "$c_ink") ${dir_icon} ${dir_display} "
last_bg=$c_yellow
if [[ -n "$vcs_branch" ]]; then
  line+="$(bg "$vcs_bg")$(fg "$last_bg")${sep}$(fg "$(fg_for "$vcs_bg")") ${branch_icon} ${vcs_branch}${vcs_status} "
  last_bg=$vcs_bg
fi
if [[ -n "$pr_number" ]]; then
  line+="$(bg "$pr_bg")$(fg "$last_bg")${sep}$(fg "$(fg_for "$pr_bg")") $(osc8 "$pr_url" "${pr_icon} #${pr_number}") "
  last_bg=$pr_bg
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

if [[ -n "$five_h_rem" ]]; then
  five_h_used=$((100 - five_h_rem))
  five_h_label="5h ${five_h_rem}%"
  if [[ "$five_h_reset" =~ ^-?[0-9]+$ ]] && (( five_h_reset > 0 )); then
    five_h_label+=" ${clock_icon}$(fmt_countdown "$five_h_reset")"
  fi
  add_seg "$(usage_color "$five_h_used")" "$five_h_label"
fi
if [[ -n "$seven_d_rem" ]]; then
  seven_d_used=$((100 - seven_d_rem))
  seven_d_label="7d ${seven_d_rem}%"
  if [[ "$seven_d_reset" =~ ^-?[0-9]+$ ]] && (( seven_d_reset > 0 )); then
    seven_d_label+=" ${clock_icon}$(fmt_countdown "$seven_d_reset")"
  fi
  add_seg "$(usage_color_weekly "$seven_d_used")" "$seven_d_label"
fi
if [[ -z "$five_h_rem" && -z "$seven_d_rem" && -n "$quota_rem_pct" ]]; then
  quota_used=$((100 - quota_rem_pct))
  quota_label="quota ${quota_rem_pct}%"
  if [[ "$quota_reset_secs" =~ ^-?[0-9]+$ ]] && (( quota_reset_secs > 0 )); then
    quota_label+=" ${clock_icon}$(fmt_countdown "$quota_reset_secs")"
  fi
  add_seg "$(usage_color "$quota_used")" "$quota_label"
fi

[[ -n "$context" ]] && add_seg "$c_bg3" "$context"

add_seg "$c_bg1" "$time_str"

right+="${reset}$(fg "$prev_bg")${cap_r}${reset}"

printf '%s  %s' "$line" "$right"
