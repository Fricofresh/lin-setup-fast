# lin-setup-fast

Bash scripts to set up a fresh Linux desktop with as little clicking as possible:
locale, KDE Plasma look and feel, shortcuts, update-alternatives, PipeWire, camera
and package installation.

## Requirements

- `bash` 4.4 or newer
- `go` (1.21+) for the TUI — `./setup.sh` builds it automatically on first run
- KDE Plasma 6 for the `kde` tasks (`kwriteconfig6`, `plasma-apply-*`)
- Package installation is written for Debian/Ubuntu (`nala` or `apt`); the
  `pacman`/`dnf`/`zypper` fallbacks exist, but the default package names are
  Debian-specific
- `sudo` is used for individual system-changing commands, not for the whole run

## Usage

```bash
./setup.sh <command>
```

Without a command (or with `tui`) a terminal UI starts (Go/Bubble Tea,
linutil-style): pick any single script and run it, run whole groups,
read each script's documentation, view its source, and read or regenerate
`SCRIPTS.md`.

| Command | What it does |
| --- | --- |
| `(none)` / `tui` | Build (if needed) and start the interactive terminal UI |
| `all` | Run every task in `config/` and its subdirectories (skips tasks that need arguments) |
| `kde` | KDE Plasma settings, theme, shortcuts, taskbar/tray, krunner, kwin |
| `audio` | PipeWire null sink / virtual microphone |
| `locale` | Set the system locale (English UI, German formats) |
| `camera` | Install `v4l-utils`, check the camera, register Kamoso |
| `programs <url-or-path>` | Install the packages listed in an https URL or local file |
| `alternatives` | Apply `config/alternatives.yml` via `update-alternatives` |
| `python` | Install Python tooling and register the `python` alternative |
| `help` | Show usage |

Examples:

```bash
./setup.sh kde
./setup.sh programs ./packages.txt
./setup.sh alternatives
```

`all` runs every task even if one of them fails and prints a summary of the
failures at the end. Tasks that require arguments (`programs`) are skipped in
that mode.

### Requirements for the TUI

The terminal UI is written in Go ([Bubble Tea](https://github.com/charmbracelet/bubbletea)).
`./setup.sh` builds it on demand, which needs the `go` toolchain; the built
binary is placed in `build/` (git-ignored). Keybindings in the TUI:
`↑↓/jk` move · `tab/hl` switch tabs · `enter` run · `i` docs · `v` source ·
`r` run whole tab · `d` SCRIPTS.md viewer (`g` regenerates it) ·
`a` about · `/` filter · `esc` clear filter/quit.

## Layout

```
setup.sh                     task runner (no arguments: builds and starts the TUI)
tui/                         terminal UI source code (Go, Bubble Tea)
  main.go                    entry point
  app.go                     model and key handling
  view.go                    dashboard and popup rendering
  tasks.go                   task discovery and ## doc header parsing
  styles.go                  lipgloss styles
tools/
  generate-script-docs.sh    generates SCRIPTS.md from the script headers
SCRIPTS.md                   generated per-script documentation
config/
  shared_functions.sh        shared helpers, sourced by the task scripts
  alternatives.yml           update-alternatives configuration
  ALTERNATIVES_README.md     details on the alternatives setup
  setup*.sh                  individual setup tasks
  Audio/                     PipeWire tasks
  KDE-plasma/                KDE Plasma tasks
  VisualStudioCode/          VS Code keybindings (not installed automatically)
picture/                     images installed into the user's icon directory
installation/                placeholder
```

`config/shared_functions.sh` is a library and is sourced, never executed as a
task.

### Script documentation

Every task script embeds its documentation as `##` comment lines at the top
(`summary`, `fixes`, `notes`). `tools/generate-script-docs.sh` collects them
into `SCRIPTS.md`; the TUI shows the same information for the selected task.
Run `tools/generate-script-docs.sh --check` to verify that every task script
has a documentation header (the script exits non-zero otherwise).

## TODO

- [x] copy TNS Logo see ./config/KDE-plasma/setupKDEdesktop-appletsrc.sh <br/>
~~Keybindings~~
- [x] krunnerrc
- [x] kwinrc -> org.kde.kdecoration2
- [x] Taskbar Items
- [x] System Tray Items and order
- [ ] plasma-org.kde.plasma.desktop.applet -> Containments -> 7
- [ ] Check changes in dotfiles
- [x] Change Locale
  - [x] All German representation only language is English
- [ ] Install Discover plugins and Themes - Maybe with https://git.symlinx.net/pkgit
  - [ ] [Posy's Cursor](https://github.com/simtrami/posy-improved-cursor-linux)
  - [ ] [Willow Dark](https://github.com/doncsugar/willow-theme/tree/main/aurorae-themes/WillowDark)
- [x] SDDM change time-date locale
- [x] change Plasma to dark mode
- [x] Setup camera
- [ ] Import Keybinding automatically
- [ ] Install Programms
  - [ ] VS Code Keybindings
  - [ ] Thunderbirid settings
    - [ ] Custom Time and Date
    - [ ] Weekday
  - [ ] rclone for Google Drive
    - [ ] add to default file explorer @remote
  - [ ] Nextcloud
    - [ ] add to default file explorer @remote
  - [ ] [YouTube Music](https://github.com/pear-devs/pear-desktop)
    - [ ] + Settings
- [ ] Split settings to seperate files for singular runs
- [x] UI for configurations — Bubble Tea TUI (`tui/`, linutil-style), built and started by running `./setup.sh` (idea from [linutil](https://github.com/ChrisTitusTech/linutil))
  - [x] Add
  - [x] Migrate from the whiptail prototype (`tui.sh`, removed) to Go/Bubble Tea
- [ ] Optional adding Steam
  - [ ] check for possible fixes with wrong partitions
- [ ] Search if [Howdy](https://github.com/boltgolt/howdy) is something that could be implemented
