#!/usr/bin/env bash

## summary: KRunner behaviour (krunnerrc)
## fixes:
## * KRunner opens as a free-floating window instead of in-place
## * Disables the browser tabs plugin

kwriteconfig6 --file ~/.config/krunnerrc --group General --key FreeFloating "true"
kwriteconfig6 --file ~/.config/krunnerrc --group Plugins --key browsertabsEnabled "false"
