#!/usr/bin/env bash
shopt -s nullglob

# Terminal UI for lin-setup-fast, built on whiptail.
# Started by running ./setup.sh (without arguments) or ./setup.sh tui.
#
# - Run any single task, with live output in the terminal
# - Run a whole group or everything at once (like `setup.sh all`)
# - Read the documentation of every task (from its embedded `##` headers)
# - View a task's source code
# - View / regenerate SCRIPTS.md

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" >/dev/null 2>&1 && pwd)"
config_dir="$script_dir/config"
docs_file="$script_dir/SCRIPTS.md"
docs_generator="$script_dir/tools/generate-script-docs.sh"

helper_scripts=("shared_functions.sh")
argument_tasks=("setupPrograms.sh")

if ! command -v whiptail >/dev/null 2>&1; then
    echo "Error: whiptail is required for the TUI (install the 'whiptail' package)." >&2
    exit 1
fi

if [[ ! -t 0 || ! -t 1 ]]; then
    echo "Error: the TUI needs a terminal. Run ./setup.sh in a terminal." >&2
    exit 1
fi

log_dir="$(mktemp -d "${TMPDIR:-/tmp}/lin-setup-tui.XXXXXX")"
trap 'rm -rf "$log_dir"' EXIT

# ─────────────────────────────────────────────────────────────────────────────
# Doc header parsing (same rules as tools/generate-script-docs.sh):
# `## key: value` starts a section, `## * text` adds a bullet, indented `##`
# text continues the previous bullet. The block must be contiguous.
# Sets DOC_SUMMARY, DOC_KEYS, DOC_TEXT[key].
# ─────────────────────────────────────────────────────────────────────────────
parse_doc_header() {
    local file="$1" line rest lineno=0 cur="" key value saw_doc=0
    DOC_SUMMARY=""
    DOC_KEYS=()
    unset DOC_TEXT
    declare -gA DOC_TEXT=()

    while IFS= read -r line; do
        ((++lineno))
        [[ $lineno -gt 60 ]] && break
        if [[ "$line" == "## "* ]]; then
            saw_doc=1
            rest="${line:3}"
        elif [[ $saw_doc -eq 1 ]]; then
            [[ -z "$line" ]] && continue
            break
        else
            continue
        fi
        if [[ "$rest" == "summary: "* ]]; then
            DOC_SUMMARY="${rest#summary: }"
            cur=""
        elif [[ "$rest" =~ ^([a-zA-Z]+):[[:space:]]*(.*) ]]; then
            key="${BASH_REMATCH[1]}"
            value="${BASH_REMATCH[2]}"
            if [[ -z "${DOC_TEXT[$key]+x}" ]]; then
                DOC_KEYS+=("$key")
                DOC_TEXT[$key]="$value"
            else
                DOC_TEXT[$key]+=$'\n'"$value"
            fi
            cur="$key"
        elif [[ -n "$cur" ]]; then
            if [[ "$rest" == "* "* ]]; then
                if [[ -z "${DOC_TEXT[$cur]}" ]]; then
                    DOC_TEXT[$cur]="- ${rest:2}"
                else
                    DOC_TEXT[$cur]+=$'\n'"- ${rest:2}"
                fi
            else
                rest="${rest#"${rest%%[![:space:]]*}"}"
                [[ -z "$rest" ]] && continue
                if [[ "${DOC_TEXT[$cur]}" == *$'\n'* ]]; then
                    local head="${DOC_TEXT[$cur]%$'\n'*}"
                    local tail="${DOC_TEXT[$cur]##*$'\n'}"
                    DOC_TEXT[$cur]="$head"$'\n'"$tail $rest"
                else
                    DOC_TEXT[$cur]+=" $rest"
                fi
            fi
        fi
    done < "$file"
}

task_doc_text() {
    parse_doc_header "$1"
    local out="${DOC_SUMMARY:-(no documentation header in this script)}" key
    for key in "${DOC_KEYS[@]}"; do
        out+=$'\n\n'"$key:"$'\n'"${DOC_TEXT[$key]}"
    done
    printf '%s' "$out"
}

# ─────────────────────────────────────────────────────────────────────────────
# Task discovery: config/*.sh plus every subdirectory of config/ that holds
# tasks, so new scripts and folders show up automatically.
# ─────────────────────────────────────────────────────────────────────────────
task_paths=()
task_names=()
task_groups=()
group_list=()

collect_tasks() {
    task_paths=()
    task_names=()
    task_groups=()
    group_list=()

    local dir file name group
    for dir in "$config_dir" "$config_dir"/*/; do
        dir="${dir%/}"
        group="$(basename "$dir")"
        for file in "$dir"/*.sh; do
            name="$(basename "$file")"
            case " ${helper_scripts[*]} " in *" $name "*) continue ;; esac
            task_paths+=("$file")
            task_names+=("$name")
            task_groups+=("$group")
        done
        [[ ${#task_paths[@]} -gt 0 && "${task_groups[${#task_groups[@]}-1]}" == "$group" ]] || continue
        case " ${group_list[*]} " in *" $group "*) ;; *) group_list+=("$group") ;; esac
    done
}

is_argument_task() {
    case " ${argument_tasks[*]} " in *" $(basename "$1") "*) return 0 ;; *) return 1 ;; esac
}

# ─────────────────────────────────────────────────────────────────────────────
# whiptail helpers
# ─────────────────────────────────────────────────────────────────────────────
ui_menu() { # title prompt items...
    local title="$1" prompt="$2"
    shift 2
    whiptail --title "$title" --menu "$prompt" 0 0 0 "$@" 3>&1 1>&2 2>&3
}

ui_box() { # title text
    whiptail --title "$1" --msgbox "$2" 0 0
}

ui_textbox() { # title file
    whiptail --title "$1" --textbox "$2" 0 0 --scrolltext
}

# ─────────────────────────────────────────────────────────────────────────────
# Running tasks
# ─────────────────────────────────────────────────────────────────────────────
execute_task() { # path [args...]  — runs with live output, then a result box
    local path="$1"
    shift
    local name log rc
    name="$(basename "$path")"
    log="$log_dir/$name.log"

    clear
    printf '═══ lin-setup-fast · %s ═══\n\n' "$name"
    if [[ -x "$path" ]]; then
        "$path" "$@" 2>&1 | tee "$log"
    else
        bash "$path" "$@" 2>&1 | tee "$log"
    fi
    rc="${PIPESTATUS[0]}"
    printf '\n─── exit code: %s ───\n' "$rc"
    printf 'Press Enter to return to the menu...'
    read -r
    if [[ $rc -eq 0 ]]; then
        ui_box "$name" "✔ Task finished successfully (exit code 0).

Last lines of output:
$(tail -n 30 "$log")"
    else
        ui_box "$name" "✗ Task FAILED (exit code $rc).

Last lines of output:
$(tail -n 30 "$log")"
    fi
    return "$rc"
}

run_single() { # index
    local idx="$1" path="${task_paths[$1]}" name="${task_names[$1]}"
    local input args=()
    if is_argument_task "$path"; then
        if ! input="$(whiptail --title "$name" --inputbox \
            'This task needs the package list: an https:// URL or a local file path.' 0 0 '' \
            3>&1 1>&2 2>&3)"; then
            return 0
        fi
        [[ -z "$input" ]] && return 0
        args=("$input")
    fi
    execute_task "$path" "${args[@]}"
}

# Runs a batch (a whole group or everything) in one go, then shows a summary.
run_batch() { # label filter("all" or group name)
    local label="$1" filter="$2"
    local log summary="" idx name rc ran=0 failed=0 skipped=0
    log="$log_dir/batch-$label.log"
    : > "$log"

    for idx in "${!task_paths[@]}"; do
        name="${task_names[$idx]}"
        [[ "$filter" != "all" && "${task_groups[$idx]}" != "$filter" ]] && continue
        if is_argument_task "${task_paths[$idx]}"; then
            summary+=$'\n'"SKIP   $name (needs an argument)"
            ((++skipped))
            continue
        fi
        printf '\n══════ %s ══════\n' "$name" >> "$log"
        if [[ -x "${task_paths[$idx]}" ]]; then
            "${task_paths[$idx]}" >> "$log" 2>&1
        else
            bash "${task_paths[$idx]}" >> "$log" 2>&1
        fi
        rc=$?
        if [[ $rc -eq 0 ]]; then
            summary+=$'\n'"OK     $name"
        else
            summary+=$'\n'"FAIL($rc) $name"
            ((++failed))
        fi
        ((++ran))
    done

    if [[ $ran -eq 0 && $skipped -eq 0 ]]; then
        ui_box "$label" "No tasks found for '$label'."
        return 0
    fi

    clear
    ui_box "$label" "Batch finished: $ran task(s) run, $failed failed, $skipped skipped.

$summary"
    if whiptail --title "$label" --yesno "View the full log?" 0 0 3>&1 1>&2 2>&3; then
        ui_textbox "$label · log" "$log"
    fi
    return $(( failed > 0 ))
}

# ─────────────────────────────────────────────────────────────────────────────
# Menus
# ─────────────────────────────────────────────────────────────────────────────
task_menu() { # index — per-task submenu
    local idx="$1" path="${task_paths[$1]}" name="${task_names[$1]}"
    local summary choice
    summary="$(parse_doc_header "$path"; printf '%s' "$DOC_SUMMARY")"
    while true; do
        if ! choice="$(ui_menu "$name" "$summary" \
            "run"  "Run this task" \
            "info" "What it does (documentation)" \
            "src"  "View source code" \
            "back" "Back")"; then
            return 0
        fi
        case "$choice" in
            run)  run_single "$idx" ;;
            info) ui_box "$name · docs" "$(task_doc_text "$path")" ;;
            src)  ui_textbox "$name · source" "$path" ;;
            back) return 0 ;;
            *)    return 0 ;;  # unknown tag: behave like back
        esac
    done
}

tasks_menu() { # flat list of every task
    while true; do
        local items=() idx choice
        for idx in "${!task_paths[@]}"; do
            items+=("$idx" "${task_names[$idx]}  [${task_groups[$idx]}]")
        done
        items+=("back" "Back to main menu")
        if ! choice="$(ui_menu "All tasks" "Choose a task to inspect or run:" "${items[@]}")"; then
            return 0
        fi
        [[ "$choice" == "back" || "$choice" == "" ]] && return 0
        [[ "$choice" =~ ^[0-9]+$ ]] || return 0
        task_menu "$choice"
    done
}

view_docs() {
    if [[ ! -f "$docs_file" ]]; then
        if whiptail --title "Documentation" --yesno \
            "SCRIPTS.md does not exist yet. Generate it now?" 0 0 3>&1 1>&2 2>&3; then
            regenerate_docs
        fi
        return 0
    fi
    ui_textbox "Script documentation" "$docs_file"
}

regenerate_docs() {
    local out rc
    out="$(bash "$docs_generator" 2>&1)"
    rc=$?
    ui_textbox "Generate documentation" <(printf '%s\nexit code: %s\n' "$out" "$rc")
}

about_box() {
    ui_box "About" "lin-setup-fast TUI

Bash scripts to set up a fresh Linux desktop with as little clicking
as possible: locale, KDE Plasma look and feel, shortcuts,
update-alternatives, PipeWire, camera and package installation.

Same tasks are available as CLI commands:
  ./setup.sh all|kde|audio|locale|camera|programs <url>|alternatives|python

Documentation of every script: SCRIPTS.md (regeneratable here, or with
tools/generate-script-docs.sh from the ## headers inside the scripts).
Tasks needing arguments (setupPrograms.sh) are asked for in the TUI
and skipped by 'run all' batches.

Some tasks change system settings and use sudo; you may be asked
for your password."
}

main_menu() {
    local items=() choice group
    while true; do
        items=("all" "Run ALL tasks (skips tasks needing arguments)")
        for group in "${group_list[@]}"; do
            items+=("group:$group" "Run all '$group' tasks")
        done
        items+=(
            "tasks" "Browse tasks — run one, read docs, view source"
            "docs"  "View documentation (SCRIPTS.md)"
            "regen" "Regenerate documentation from script headers"
            "about" "About / help"
            "quit"  "Quit"
        )
        if ! choice="$(ui_menu "lin-setup-fast" "What do you want to do?" "${items[@]}")"; then
            return 0
        fi
        case "$choice" in
            all)        run_batch "all" "all" ;;
            group:*)    run_batch "${choice#group:}" "${choice#group:}" ;;
            tasks)      tasks_menu ;;
            docs)       view_docs ;;
            regen)      regenerate_docs ;;
            about)      about_box ;;
            quit)       return 0 ;;
            *)          return 0 ;;  # unknown tag: behave like quit
        esac
    done
}

collect_tasks
main_menu
exit 0
