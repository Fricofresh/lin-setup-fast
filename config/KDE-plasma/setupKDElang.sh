#!/usr/bin/env bash

## summary: Plasma locale settings (plasma-localerc)
## fixes:
## * English UI language with German formats for dates, numbers, currency etc.
## notes: Plasma-level counterpart of setupGlobalLocale.sh

# Setup language

kwriteconfig6 --file ~/.config/plasma-localerc --group Formats --key LANG "en_US.UTF-8"
kwriteconfig6 --file ~/.config/plasma-localerc --group Formats --key LC_ADDRESS "de_DE.UTF-8"
kwriteconfig6 --file ~/.config/plasma-localerc --group Formats --key LC_MEASUREMENT "de_DE.UTF-8"
kwriteconfig6 --file ~/.config/plasma-localerc --group Formats --key LC_MONETARY "de_DE.UTF-8"
kwriteconfig6 --file ~/.config/plasma-localerc --group Formats --key LC_NAME "de_DE.UTF-8"
kwriteconfig6 --file ~/.config/plasma-localerc --group Formats --key LC_NUMERIC "de_DE.UTF-8"
kwriteconfig6 --file ~/.config/plasma-localerc --group Formats --key LC_PAPER "de_DE.UTF-8"
kwriteconfig6 --file ~/.config/plasma-localerc --group Formats --key LC_TELEPHONE "de_DE.UTF-8"
kwriteconfig6 --file ~/.config/plasma-localerc --group Formats --key LC_TIME "de_DE.UTF-8"

kwriteconfig6 --file ~/.config/plasma-localerc --group Translations --key browsertabsEnabled "false"
