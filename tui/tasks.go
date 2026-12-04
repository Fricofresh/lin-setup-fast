package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Task is one runnable script from config/, discovered the same way as the
// old whiptail tui.sh: every *.sh in config/ and one level of subdirectories.
type Task struct {
	Path     string // relative path, e.g. config/KDE-plasma/setupKDE.sh
	Name     string // base name, e.g. setupKDE.sh
	Group    string // directory label: "Config" for config/ itself
	Summary  string // `## summary:` line from the script header
	Doc      string // full formatted documentation of the header
	NeedsArg bool   // task needs CLI arguments (setupPrograms.sh)
}

// helperScripts are libraries sourced by tasks and must not be executed.
var helperScripts = map[string]bool{"shared_functions.sh": true}

// argumentTasks are excluded from batch runs and asked for an argument first.
var argumentTasks = map[string]bool{"setupPrograms.sh": true}

// discoverTasks collects every task and the ordered list of groups.
func discoverTasks(configDir string) ([]Task, []string, error) {
	var tasks []Task
	var groups []string

	addGroup := func(dir, group string) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		found := false
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".sh") || helperScripts[e.Name()] {
				continue
			}
			path := filepath.Join(dir, e.Name())
			summary, doc := parseDocHeader(path)
			tasks = append(tasks, Task{
				Path:     path,
				Name:     e.Name(),
				Group:    group,
				Summary:  summary,
				Doc:      doc,
				NeedsArg: argumentTasks[e.Name()],
			})
			found = true
		}
		if found {
			groups = append(groups, group)
		}
	}

	addGroup(configDir, "Config")

	entries, err := os.ReadDir(configDir)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot read %s: %w", configDir, err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		addGroup(filepath.Join(configDir, e.Name()), e.Name())
	}

	if len(tasks) == 0 {
		return nil, nil, fmt.Errorf("no task scripts found in %s", configDir)
	}
	return tasks, groups, nil
}

// resolveConfigDir finds the config/ directory: as given on the command line,
// relative to the working directory, or relative to the binary's parent dir.
func resolveConfigDir() string {
	if len(os.Args) > 1 {
		return os.Args[1]
	}
	if _, err := os.Stat("config"); err == nil {
		return "config"
	}
	if exe, err := os.Executable(); err == nil {
		if cand := filepath.Join(filepath.Dir(exe), "..", "config"); dirExists(cand) {
			return cand
		}
	}
	return "config"
}

func dirExists(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

var sectionRe = regexp.MustCompile(`^([a-zA-Z]+):\s*(.*)$`)

// parseDocHeader ports the doc parsing rules of tools/generate-script-docs.sh:
// within the first 60 lines a contiguous block of `##` lines is read
// (blank lines in between are skipped). `## key: value` starts a section,
// `## * text` appends a bullet to the current section, and any other `##`
// text continues the previous section.
// Returns the summary line and the fully formatted documentation text.
func parseDocHeader(path string) (summary string, doc string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "(cannot read script)", ""
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")

	var keys []string
	text := map[string]string{}
	cur := ""
	sawDoc := false

	for i, line := range lines {
		if i+1 > 60 {
			break
		}
		var rest string
		if strings.HasPrefix(line, "## ") {
			sawDoc = true
			rest = line[3:]
		} else if sawDoc {
			if strings.TrimSpace(line) == "" {
				continue
			}
			break
		} else {
			continue
		}

		if strings.HasPrefix(rest, "summary: ") {
			summary = strings.TrimPrefix(rest, "summary: ")
			cur = ""
			continue
		}
		if m := sectionRe.FindStringSubmatch(rest); m != nil {
			key, value := m[1], m[2]
			if _, ok := text[key]; !ok {
				keys = append(keys, key)
				text[key] = value
			} else {
				text[key] += "\n" + value
			}
			cur = key
			continue
		}
		if cur == "" {
			continue
		}
		if strings.HasPrefix(rest, "* ") {
			bullet := "- " + rest[2:]
			if prev, ok := text[cur]; ok && prev != "" {
				text[cur] += "\n" + bullet
			} else {
				text[cur] = bullet
			}
			continue
		}
		rest = strings.TrimSpace(rest)
		if rest == "" {
			continue
		}
		// Continuation line: extend the current section (the bash original
		// appends to its last line, which is the same as appending here).
		if prev, ok := text[cur]; ok {
			text[cur] = prev + " " + rest
		}
	}

	var b strings.Builder
	b.WriteString(orDefault(summary, "(no documentation header in this script)"))
	for _, key := range keys {
		b.WriteString("\n\n")
		b.WriteString(key)
		b.WriteString(":\n")
		b.WriteString(text[key])
	}
	return summary, b.String()
}

func orDefault(s, def string) string {
	if strings.TrimSpace(s) == "" {
		return def
	}
	return s
}
