#!/usr/bin/env bash

# The window decoration theme (library/theme in org.kde.kdecoration2) is set
# by setupKDEtheme.sh, which is the single owner of those keys.
kwriteconfig6 --file ~/.config/kwinrc --group org.kde.kdecoration2 --key ButtonsOnLeft "M"
kwriteconfig6 --file ~/.config/kwinrc --group org.kde.kdecoration2 --key ButtonsOnRight "IAX"
kwriteconfig6 --file ~/.config/kwinrc --group org.kde.kdecoration2 --key CloseOnDoubleClickOnMenu "true"
