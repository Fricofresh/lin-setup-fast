#!/usr/bin/env bash

## summary: Window decoration button layout (kwinrc)
## fixes:
## * Only the menu button sits on the left, minimize/maximize/close on the right
## * A double click on the menu button closes the window
## notes: the decoration theme keys are owned by setupKDEtheme.sh

# The window decoration theme (library/theme in org.kde.kdecoration2) is set
# by setupKDEtheme.sh, which is the single owner of those keys.
kwriteconfig6 --file ~/.config/kwinrc --group org.kde.kdecoration2 --key ButtonsOnLeft "M"
kwriteconfig6 --file ~/.config/kwinrc --group org.kde.kdecoration2 --key ButtonsOnRight "IAX"
kwriteconfig6 --file ~/.config/kwinrc --group org.kde.kdecoration2 --key CloseOnDoubleClickOnMenu "true"
