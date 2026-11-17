#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" >/dev/null 2>&1 && pwd)"
source "$script_dir/../shared_functions.sh"

require_command kwriteconfig6
kde_config="$(get_kde_config_dir)"

# The window decoration theme (library/theme in org.kde.kdecoration2) is set
# by setupKDEtheme.sh, which is the single owner of those keys.
kwriteconfig6 --file "$kde_config/kwinrc" --group org.kde.kdecoration2 --key ButtonsOnLeft "M"
kwriteconfig6 --file "$kde_config/kwinrc" --group org.kde.kdecoration2 --key ButtonsOnRight "IAX"
kwriteconfig6 --file "$kde_config/kwinrc" --group org.kde.kdecoration2 --key CloseOnDoubleClickOnMenu "true"
