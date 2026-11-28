#!/usr/bin/env bash
set -euo pipefail

## summary: Register command alternatives from config/alternatives.yml
## fixes:
## * Sets commands like `python` or `camera` consistently via update-alternatives
##   instead of manual edits per tool
## * Installs yq when missing and validates every entry before touching the system
## * Skips missing or non-executable binaries and prints a processed/skipped/failed summary
## notes: needs sudo; entries live in config/alternatives.yml, see ALTERNATIVES_README.md

# Created with AI

# setupAlternatives.sh - Manage update-alternatives from a single configuration file
# This script reads alternatives.yml and sets up alternatives for installed programs

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CONFIG_FILE="$SCRIPT_DIR/alternatives.yml"

# Source shared functions
source "$SCRIPT_DIR/shared_functions.sh"

# Check if config file exists
if [[ ! -f "$CONFIG_FILE" ]]; then
    print_status error "Config file not found: $CONFIG_FILE"
    exit 1
fi

# Check if yq is installed and install if needed
if ! command -v yq &> /dev/null; then
    print_status error "yq is not installed"
    echo ""

    # Check if nala is available
    if command -v nala &> /dev/null; then
        echo "Available package managers: nala, apt"
        package_manager="nala"
    else
        echo "Available package manager: apt"
        package_manager="apt"
    fi

    print_status info "Installing yq using $package_manager..."

    if sudo "$package_manager" install -y yq &> /dev/null; then
        print_status success "yq installed successfully"
    else
        print_status error "Failed to install yq. Please install it manually with: sudo $package_manager install yq"
        exit 1
    fi
fi

print_status info "Starting update-alternatives setup from $CONFIG_FILE"
echo ""

# Counters
total_lines=0
processed=0
skipped=0
failed=0
iteration=0

# Parse YAML and convert to tab-separated format for processing
# Format: command_name<TAB>program_path<TAB>priority
print_status info "Parsing YAML file: $CONFIG_FILE"
if ! yaml_data="$(yq -r '.alternatives[] | [.command, .path, (.priority | tostring)] | @tsv' "$CONFIG_FILE" 2>&1)"; then
    print_status error "Failed to parse YAML file: $CONFIG_FILE"
    print_status error "$yaml_data"
    exit 1
fi

if [[ -z "$yaml_data" ]]; then
    print_status error "No alternatives found in config file: $CONFIG_FILE"
    exit 1
fi

print_status info "Parsed alternatives:"
echo "$yaml_data"
echo ""

# Read parsed data line by line using array approach
IFS=$'\n' read -r -d '' -a alternatives_array <<< "$yaml_data" || true

for alt_line in "${alternatives_array[@]}"; do
    ((++iteration))
    echo "iteration $iteration"
    # Skip empty lines
    if [[ -z "$alt_line" ]]; then
        continue
    fi

    ((++total_lines))

    # Split the line by tab
    IFS=$'\t' read -r command_name program_path priority <<< "$alt_line"

    # Trim whitespace
    command_name=$(echo "$command_name" | sed 's/^[[:space:]]*//;s/[[:space:]]*$//')
    program_path=$(echo "$program_path" | sed 's/^[[:space:]]*//;s/[[:space:]]*$//')
    priority=$(echo "$priority" | sed 's/^[[:space:]]*//;s/[[:space:]]*$//')

    # Validate parsed values
    if [[ -z "$command_name" || -z "$program_path" || -z "$priority" ]]; then
        print_status error "Invalid config entry (skipping): $command_name|$program_path|$priority"
        ((++skipped))
        continue
    fi

    # The command name ends up in a path and as an argument to a privileged
    # command, so only accept plain command names.
    if [[ ! "$command_name" =~ ^[A-Za-z0-9][A-Za-z0-9._+-]*$ ]]; then
        print_status error "Invalid command name (skipping): $command_name"
        ((++skipped))
        continue
    fi

    if [[ ! "$program_path" = /* ]]; then
        print_status error "Program path must be absolute (skipping): $program_path"
        ((++skipped))
        continue
    fi

    if [[ ! "$priority" =~ ^[0-9]+$ ]]; then
        print_status error "Priority must be a number (skipping): $priority"
        ((++skipped))
        continue
    fi

    # Check if the program exists
    if [[ ! -f "$program_path" ]]; then
        print_status skip "Program not found: $program_path (for command: $command_name)"
        ((++skipped))
        continue
    fi

    # Check if it's executable
    if [[ ! -x "$program_path" ]]; then
        print_status error "Program is not executable: $program_path"
        ((++failed))
        continue
    fi

    # Set up the alternative
    if sudo update-alternatives --install /usr/bin/"$command_name" "$command_name" "$program_path" "$priority" 2>/dev/null; then
        print_status success "Alternative set: /usr/bin/$command_name -> $program_path (priority: $priority)"
        ((++processed))
    else
        print_status error "Failed to set alternative: $command_name"
        ((++failed))
    fi
done

# Summary
echo ""
echo "═══════════════════════════════════════════════════════"
print_status info "Setup completed"
echo "  Total configs:   $total_lines"
echo "  Processed:       $processed"
echo "  Skipped:         $skipped"
echo "  Failed:          $failed"
echo "═══════════════════════════════════════════════════════"

# Return appropriate exit code
if [[ $failed -gt 0 ]]; then
    exit 1
fi

exit 0
