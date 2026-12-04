package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const aboutText = `lin-setup-fast TUI

Bash scripts to set up a fresh Linux desktop with as little clicking
as possible: locale, KDE Plasma look and feel, shortcuts,
update-alternatives, PipeWire, camera and package installation.

Same tasks are available as CLI commands:
  ./setup.sh all|kde|audio|locale|camera|programs <url>|alternatives|python

Documentation of every script: SCRIPTS.md (regeneratable here with g,
or with tools/generate-script-docs.sh from the ## headers inside the
scripts). Tasks needing arguments (setupPrograms.sh) are asked for in
the TUI and skipped by batch runs.

Some tasks change system settings and use sudo; you may be asked
for your password.`

func (m model) View() string {
	if m.width == 0 || m.height == 0 {
		return "Loading…"
	}
	if m.popup != popupNone {
		return m.popupView()
	}
	return m.dashboardView()
}

func (m model) dashboardView() string {
	hintBarHeight := 1
	contentHeight := m.height - hintBarHeight

	sidebar := m.sidebarView(contentHeight)
	pane := m.paneView(contentHeight)

	body := lipgloss.JoinHorizontal(lipgloss.Top, sidebar, pane)
	return body + "\n" + m.hintBar()
}

func (m model) sidebarView(height int) string {
	const width = 26
	var lines []string

	lines = append(lines, titleStyle.Render(" lin-setup-fast "), "")

	for i, tab := range m.tabs() {
		label := fmt.Sprintf("%s (%d)", tab, len(m.tasksForTab(tab)))
		if i == m.tab {
			lines = append(lines, tabActiveStyle.Render("▸ "+label))
		} else {
			lines = append(lines, tabStyle.Render("  "+label))
		}
	}

	// keep the sidebar the full height of the content area
	for len(lines) < height {
		lines = append(lines, "")
	}
	content := lipgloss.NewStyle().Width(width).Height(height).Render(
		strings.Join(lines, "\n"))
	return content
}

func (m model) paneView(height int) string {
	var b strings.Builder
	line := 0

	// Filter line
	if m.filter != "" {
		b.WriteString(filterStyle.Render("🔍 Filter: " + m.filter + "▌"))
	} else if m.filterMode {
		b.WriteString(filterStyle.Render("🔍 Filter: ▌"))
	} else {
		b.WriteString(dimStyle.Render("🔍 Filter: type to filter tasks… (/)"))
	}
	line++
	b.WriteString("\n\n")
	line += 2

	// Task list
	rows := m.rowLines()
	maxRows := height - 3 // filter line, blank line, status line
	if maxRows < 1 {
		maxRows = 1
	}
	start := 0
	if m.cursor >= maxRows {
		start = m.cursor - maxRows + 1
	}
	end := min(len(rows), start+maxRows)
	for i := start; i < end; i++ {
		b.WriteString(rows[i])
		b.WriteString("\n")
		line++
	}
	if end < len(rows) {
		b.WriteString(dimStyle.Render(fmt.Sprintf("  … %d more below", len(rows)-end)))
		b.WriteString("\n")
		line++
	}
	for line < maxRows+3 { // pad so the status line sits at the bottom
		b.WriteString("\n")
		line++
	}

	// Status line
	status := m.status
	if status == "" {
		status = " "
	}
	b.WriteString(statusStyle.Render(" " + status))

	return lipgloss.NewStyle().Width(max(0, m.paneWidth())).Height(height).Render(b.String())
}

// rowLines renders one line per visible task, truncated to the pane width.
func (m model) rowLines() []string {
	width := max(10, m.paneWidth()-2)
	rows := make([]string, 0, len(m.filtered))
	for i, idx := range m.filtered {
		t := m.tasks[idx]
		argMark := ""
		if t.NeedsArg {
			argMark = warnStyle.Render(" ⚑")
		}
		line := fmt.Sprintf("%s  %s%s", t.Name, t.Summary, argMark)
		style := rowStyle
		marker := "  "
		if i == m.cursor {
			style = selectedRowStyle
			marker = "▶ "
		}
		rows = append(rows, style.MaxWidth(width).Render(marker+line))
	}
	if len(rows) == 0 {
		rows = append(rows, dimStyle.Render("  No tasks match."))
	}
	return rows
}

func (m model) paneWidth() int { return m.width - 26 }

func (m model) hintBar() string {
	return hintStyle.Render(
		" ↑↓/jk move · tab/hl tabs · enter run · i info · v source · r run tab · " +
			"d docs · a about · / filter · esc clear/quit · ctrl+c quit")
}

// ─────────────────────────────────────────────────────────────────────────────
// Popups
// ─────────────────────────────────────────────────────────────────────────────

func (m model) popupView() string {
	w, h := m.popupSize()

	switch m.popup {
	case popupConfirm:
		return m.centeredBox(w, h, m.confirmText, "Confirm", "y run · any other key cancel")
	case popupInput:
		content := "This task needs the package list: an https:// URL or a\nlocal file path.\n\n" + m.input.View()
		return m.centeredBox(w, h, content, m.popupTitle, "enter run · esc cancel")
	default:
		return m.centeredBox(w, h, m.vp.View(), m.popupTitle, m.popupHints())
	}
}

func (m model) popupHints() string {
	switch m.popup {
	case popupDocs:
		return "esc/q close · j/k scroll · g regenerate"
	default:
		return "esc/q close · j/k scroll"
	}
}

func (m model) centeredBox(w, h int, content, title, footer string) string {
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Width(w - 2).
		Height(h - 2).
		Render(content)

	titleLine := titleStyle.Render(" " + title + " ")
	footerLine := hintStyle.Render(" " + footer + " ")

	body := lipgloss.JoinVertical(lipgloss.Left, titleLine, box, footerLine)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, body)
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
