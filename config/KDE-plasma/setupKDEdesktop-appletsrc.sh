#!/usr/bin/env bash
set -euo pipefail

## summary: Plasma panel and launcher icons (plasma-org.kde.plasma.desktop-appletsrc)
## fixes:
## * Installs TNSLogo.png into the user's icon directory and uses it as the
##   application launcher icon
## * Sets the taskbar launcher order (qpwgraph, settings, file manager,
##   thunderbird, terminator, browser, youtube music)
## * Configures the system tray entries (extra/known items, show all)
## notes: copies the logo only when it changed, so repeated runs are cheap

source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/../shared_functions.sh"

require_command kwriteconfig6
require_command realpath

ScriptPath="$(dirname "$(dirname "$(dirname "$(realpath "$0")")")")"
icons_dir="${XDG_DATA_HOME:-$HOME/.local/share}/icons"
icon_path="$icons_dir/TNSLogo.png"
logo_source="$ScriptPath/picture/TNSLogo.png"

# Install the logo outside the repository so the launcher icon keeps working
# when the repository is moved or removed.
if [[ -f "$logo_source" ]]; then
    mkdir -p "$icons_dir"
    # Copy only when the source differs, so repeated runs do not overwrite
    # the installed icon needlessly.
    if ! cmp -s "$logo_source" "$icon_path"; then
        cp -f "$logo_source" "$icon_path"
    fi
elif [[ -f "$icon_path" ]]; then
    echo "Logo not found in repository, keeping installed copy at $icon_path"
else
    echo "Error: logo not found at $logo_source and no installed copy at $icon_path" >&2
    exit 1
fi

appletsrc_file="$(get_kde_config_dir)/plasma-org.kde.plasma.desktop-appletsrc"

kwriteconfig6 --file "$appletsrc_file" --group Containments --group 2 --group Applets --group 3 --group Configuration --group General --key icon "$icon_path"

# Taskbar
kwriteconfig6 --file "$appletsrc_file" --group Containments --group 2 --group Applets --group 5 --group Configuration --group General --key launchers "applications:org.rncbc.qpwgraph.desktop,applications:systemsettings.desktop,preferred://filemanager,applications:thunderbird.desktop,applications:terminator.desktop,preferred://browser,applications:youtube-music.desktop"

kwriteconfig6 --file "$appletsrc_file" --group Containments --group 7 --group General --key extraItems "org.kde.plasma.bluetooth,org.kde.plasma.networkmanagement,org.kde.kdeconnect,org.kde.plasma.notifications,org.kde.plasma.cameraindicator,org.kde.plasma.brightness,org.kde.plasma.devicenotifier,org.kde.plasma.mediacontroller,org.kde.plasma.clipboard,org.kde.plasma.manage-inputmethod,org.kde.plasma.battery,org.kde.plasma.volume"
kwriteconfig6 --file "$appletsrc_file" --group Containments --group 7 --group General --key knownItems "org.kde.plasma.bluetooth,org.kde.plasma.volume,org.kde.plasma.networkmanagement,org.kde.plasma.keyboardindicator,org.kde.kdeconnect,org.kde.plasma.vault,org.kde.plasma.keyboardlayout,org.kde.kscreen,org.kde.plasma.notifications,org.kde.plasma.cameraindicator,org.kde.plasma.brightness,org.kde.plasma.devicenotifier,org.kde.plasma.mediacontroller,org.kde.plasma.clipboard,org.kde.plasma.manage-inputmethod,org.kde.plasma.battery"
kwriteconfig6 --file "$appletsrc_file" --group Containments --group 7 --group General --key showAllItems "true"
