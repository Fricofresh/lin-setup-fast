package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

type popupKind int

const (
	popupNone popupKind = iota
	popupInfo
	popupSource
	popupAbout
	popupDocs    // SCRIPTS.md viewer
	popupConfirm // y/n before running
	popupInput   // argument for tasks like setupPrograms.sh
)

type taskDoneMsg struct {
	name   string
	err    error
	batch  bool
	logOut string // generator / command output to show
}

type model struct {
	tasks    []Task
	groups   []string
	tab      int // index into tabs(): 0 = all tasks, 1.. = groups
	cursor   int
	filter   string
	filtered []int // indices into tasks for the current view

	popup        popupKind
	popupTitle   string
	vp           viewport.Model
	confirmText  string
	pendingBatch bool // confirm applies to a batch run
	pendingTask  int  // confirm applies to this task (-1 = none)
	input        textinput.Model
	inputTask    int

	status string
	width  int
	height int
	// filterMode: after "/" all printable keys feed the filter, even keys
	// that normally navigate (j/k/d/…); esc leaves the mode and clears.
	filterMode bool
}

func newApp(tasks []Task, groups []string) model {
	ti := textinput.New()
	ti.Placeholder = "https://… or a local package list file"
	ti.Prompt = "> "
	ti.Focus()
	ti.CharLimit = 512

	app := model{
		tasks:       tasks,
		groups:      groups,
		pendingTask: -1,
		input:       ti,
		status:      "Ready — select a task and press Enter to run it.",
	}
	app.rebuild()
	return app
}

// tabs returns the tab labels: "All tasks" plus every discovered group.
func (m model) tabs() []string {
	return append([]string{"All tasks"}, m.groups...)
}

func (m model) currentTab() string { return m.tabs()[m.tab] }

func (m model) selectedTask() (Task, bool) {
	if m.cursor < 0 || m.cursor >= len(m.filtered) {
		return Task{}, false
	}
	return m.tasks[m.filtered[m.cursor]], true
}

// rebuild recomputes the visible task list from the active tab and filter.
func (m *model) rebuild() {
	tab := m.currentTab()
	needle := strings.ToLower(m.filter)
	m.filtered = m.filtered[:0]
	for i, t := range m.tasks {
		if tab != "All tasks" && t.Group != tab {
			continue
		}
		if needle != "" && !strings.Contains(
			strings.ToLower(t.Name+" "+t.Group+" "+t.Summary), needle) {
			continue
		}
		m.filtered = append(m.filtered, i)
	}
	if m.cursor >= len(m.filtered) {
		m.cursor = len(m.filtered) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.refreshPopupViewport()
		return m, nil

	case taskDoneMsg:
		if msg.name == "SCRIPTS.md generation" {
			content := msg.logOut + fmt.Sprintf("\nexit code: %s\n", exitStatus(msg.err))
			if fresh, err := os.ReadFile("SCRIPTS.md"); err == nil {
				content += "\n──────── SCRIPTS.md ────────\n" + string(fresh)
			}
			m.openPopup(popupDocs, "Generate documentation", content)
			return m, nil
		}
		if msg.batch {
			if msg.err != nil {
				m.status = failStyle.Render(fmt.Sprintf("✗ %s finished with %s failed task(s)", msg.name, exitStatus(msg.err))) +
					dimStyle.Render(" — full output above")
			} else {
				m.status = okStyle.Render(fmt.Sprintf("✔ %s finished successfully", msg.name)) +
					dimStyle.Render(" — full output above")
			}
			return m, nil
		}
		if msg.err != nil {
			m.status = failStyle.Render(fmt.Sprintf("✗ %s FAILED", msg.name)) +
				dimStyle.Render(fmt.Sprintf(" (exit %s) — output above", exitStatus(msg.err)))
		} else {
			m.status = okStyle.Render(fmt.Sprintf("✔ %s finished successfully", msg.name)) +
				dimStyle.Render(" — full output above")
		}
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func exitStatus(err error) string {
	if err == nil {
		return "0"
	}
	if e, ok := err.(*exec.ExitError); ok {
		return fmt.Sprint(e.ExitCode())
	}
	return "?"
}

func (m model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	// ── Popup handling ────────────────────────────────────────────────────
	if m.popup != popupNone {
		return m.handlePopupKey(msg)
	}

	// ── Global keys ───────────────────────────────────────────────────────
	switch key {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		if m.filter != "" || m.filterMode {
			m.filter = ""
			m.filterMode = false
			m.cursor = 0
			m.rebuild()
			return m, nil
		}
		return m, tea.Quit
	case "q":
		if m.filter == "" && !m.filterMode {
			return m, tea.Quit
		}
	case "/":
		m.filterMode = true
		return m, nil
	}

	// When a filter is being typed, letters belong to the filter.
	filtering := m.filterMode || m.filter != ""
	switch key {
	case "backspace":
		if filtering {
			m.filter = m.filter[:max(0, len(m.filter)-1)]
			m.cursor = 0
			m.rebuild()
		}
		return m, nil
	}

	// Navigation works with or without an active filter.
	switch key {
	case "up", "down", "pgup", "pgdown", "home", "end":
		m.moveCursor(key)
		return m, nil
	case "enter":
		return m.runSelected()
	}

	if filtering {
		if len(key) == 1 {
			m.filter += key
			m.cursor = 0
			m.rebuild()
		}
		return m, nil
	}

	// vim-style navigation and tab switching only when not typing a filter
	switch key {
	case "j", "k", "g", "G":
		m.moveCursor(key)
	case "h", "left", "tab":
		m.switchTab(-1)
	case "l", "right", "shift+tab":
		m.switchTab(1)
	case "i":
		if t, ok := m.selectedTask(); ok {
			m.filterMode = false
			m.openPopup(popupInfo, t.Name+" · docs", t.Doc)
		}
	case "v":
		if t, ok := m.selectedTask(); ok {
			m.filterMode = false
			data, err := os.ReadFile(t.Path)
			content := string(data)
			if err != nil {
				content = "(cannot read " + t.Path + ": " + err.Error() + ")"
			}
			m.openPopup(popupSource, t.Name+" · source", content)
		}
	case "d":
		m.filterMode = false
		m.openDocsPopup()
	case "a":
		m.filterMode = false
		m.openPopup(popupAbout, "About", aboutText)
	case "r":
		if n := len(m.tasksForTab(m.currentTab())); n > 0 {
			m.filterMode = false
			m.confirmBatch()
		} else {
			m.status = warnStyle.Render("No tasks in this tab.")
		}
	default:
		if len(key) == 1 {
			m.filter += key
			m.filterMode = true
			m.cursor = 0
			m.rebuild()
		}
	}
	return m, nil
}

func (m *model) moveCursor(key string) {
	n := len(m.filtered)
	if n == 0 {
		return
	}
	switch key {
	case "up", "k":
		m.cursor--
	case "down", "j":
		m.cursor++
	case "pgup":
		m.cursor -= 8
	case "pgdown":
		m.cursor += 8
	case "g", "home":
		m.cursor = 0
	case "G", "end":
		m.cursor = n - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= n {
		m.cursor = n - 1
	}
}

func (m *model) switchTab(dir int) {
	tabs := len(m.tabs())
	m.tab = (m.tab + dir + tabs) % tabs
	m.cursor = 0
	m.rebuild()
}

func (m model) tasksForTab(tab string) []int {
	var out []int
	for i, t := range m.tasks {
		if tab == "All tasks" || t.Group == tab {
			out = append(out, i)
		}
	}
	return out
}

// runSelected starts the selected task. Argument tasks ask for input first,
// everything else goes through a confirmation popup (linutil-style).
func (m model) runSelected() (tea.Model, tea.Cmd) {
	t, ok := m.selectedTask()
	if !ok {
		return m, nil
	}
	if t.NeedsArg {
		m.filterMode = false
		m.popup = popupInput
		m.popupTitle = t.Name + " · argument"
		m.inputTask = m.filtered[m.cursor]
		m.input.SetValue("")
		m.input.Focus()
		return m, textinput.Blink
	}
	m.pendingBatch = false
	m.pendingTask = m.filtered[m.cursor]
	m.filterMode = false
	m.popup = popupConfirm
	m.confirmText = confirmText(t)
	return m, nil
}

// confirmText builds the y/n confirmation message for a single task run.
func confirmText(t Task) string {
	note := "Some tasks change system settings and use sudo; you may be\nasked for your password."
	if t.NeedsArg {
		note = "This task needs an argument and will ask for it next."
	}
	return fmt.Sprintf("Run %s?\n\n%s", t.Name, note)
}

func (m *model) confirmBatch() {
	tab := m.currentTab()
	m.filterMode = false
	m.pendingBatch = true
	m.pendingTask = -1
	m.popup = popupConfirm
	m.confirmText = fmt.Sprintf(
		"Run all runnable tasks of tab “%s”?\n\nTasks that need arguments (setupPrograms.sh) are skipped.\n\nSome tasks change system settings and use sudo; you may be\nasked for your password.", tab)
}

func (m model) startConfirmedRun() tea.Cmd {
	if m.pendingBatch {
		m.pendingBatch = false
		tab := m.currentTab()
		var list []Task
		for _, i := range m.tasksForTab(tab) {
			if !m.tasks[i].NeedsArg {
				list = append(list, m.tasks[i])
			}
		}
		return m.execBatch(tab, list)
	}
	if m.pendingTask >= 0 {
		t := m.tasks[m.pendingTask]
		m.pendingTask = -1
		return m.execTask(t, "")
	}
	return nil
}

func (m model) execTask(t Task, arg string) tea.Cmd {
	var cmd *exec.Cmd
	if isExecutable(t.Path) {
		args := []string{}
		if arg != "" {
			args = append(args, arg)
		}
		cmd = exec.Command(t.Path, args...)
	} else {
		args := []string{t.Path}
		if arg != "" {
			args = append(args, arg)
		}
		cmd = exec.Command("bash", args...)
	}
	name := t.Name
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return taskDoneMsg{name: name, err: err}
	})
}

func (m model) execBatch(tab string, list []Task) tea.Cmd {
	var b strings.Builder
	b.WriteString("set -u\nfails=0\n")
	for _, t := range list {
		fmt.Fprintf(&b, "\necho\necho '══════ %s ══════'\n", t.Name)
		fmt.Fprintf(&b, "bash %q\n", t.Path)
		fmt.Fprintf(&b, "rc=$?\necho '─── exit code: '$rc' ───'\n")
		fmt.Fprintf(&b, "if [ $rc -ne 0 ]; then fails=$((fails+1)); fi\n")
	}
	b.WriteString("\necho\necho \"══════ Batch finished: $fails failed ══════\"\n")
	b.WriteString("exit $fails\n")
	name := fmt.Sprintf("batch %s (%d tasks)", tab, len(list))
	cmd := exec.Command("bash", "-c", b.String())
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return taskDoneMsg{name: name, err: err, batch: true}
	})
}

func isExecutable(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && !fi.IsDir() && fi.Mode()&0o111 != 0
}

func (m *model) openPopup(kind popupKind, title, content string) {
	m.popup = kind
	m.popupTitle = title
	m.vp.SetContent(content)
	m.refreshPopupViewport()
}

func (m *model) refreshPopupViewport() {
	if m.width == 0 {
		return
	}
	w, h := m.popupSize()
	m.vp.Width = w - 2
	m.vp.Height = h - 2
	m.vp.YOffset = clamp(m.vp.YOffset, 0, max(0, m.vp.TotalLineCount()-1))
}

func (m model) popupSize() (int, int) {
	w := min(m.width-8, 110)
	h := min(m.height-6, 32)
	if w < 20 {
		w = max(20, m.width-2)
	}
	if h < 6 {
		h = max(6, m.height-2)
	}
	return w, h
}

func (m *model) openDocsPopup() {
	content, err := os.ReadFile("SCRIPTS.md")
	if err != nil {
		content = []byte("SCRIPTS.md does not exist yet.\n\nPress g to generate it from the ## headers in the task scripts.")
	}
	m.openPopup(popupDocs, "Script documentation (SCRIPTS.md)", string(content))
}

func (m model) regenerateDocs() tea.Cmd {
	return func() tea.Msg {
		cmd := exec.Command("bash", "tools/generate-script-docs.sh")
		out, err := cmd.CombinedOutput()
		return taskDoneMsg{name: "SCRIPTS.md generation", err: err, logOut: string(out)}
	}
}

func (m model) handlePopupKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	switch m.popup {
	case popupConfirm:
		switch key {
		case "y", "Y", "enter":
			m.popup = popupNone
			return m, m.startConfirmedRun()
		default:
			m.popup = popupNone
			m.status = dimStyle.Render("Cancelled.")
			return m, nil
		}

	case popupInput:
		switch key {
		case "esc", "ctrl+c":
			m.popup = popupNone
			m.status = dimStyle.Render("Cancelled.")
			return m, nil
		case "enter":
			arg := strings.TrimSpace(m.input.Value())
			if arg == "" {
				return m, nil
			}
			m.popup = popupNone
			t := m.tasks[m.inputTask]
			return m, m.execTask(t, arg)
		}
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd

	case popupDocs:
		switch key {
		case "esc", "enter", "q":
			m.popup = popupNone
			return m, nil
		case "g":
			return m, m.regenerateDocs()
		}

	case popupAbout:
		m.popup = popupNone
		return m, nil

	case popupInfo, popupSource:
		switch key {
		case "esc", "enter", "q":
			m.popup = popupNone
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.vp, cmd = m.vp.Update(msg)
	return m, cmd
}
