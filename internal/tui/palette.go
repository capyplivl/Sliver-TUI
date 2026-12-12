package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type paletteItem struct {
	name string
	desc string
	run  func(m *Model) tea.Cmd
}

func allCommands() []paletteItem {
	return []paletteItem{
		{"sessions", "go to sessions", func(m *Model) tea.Cmd { m.tab = tabSessions; m.rebuildTable(); return nil }},
		{"beacons", "go to beacons", func(m *Model) tea.Cmd { m.tab = tabBeacons; m.rebuildTable(); return nil }},
		{"jobs", "go to jobs", func(m *Model) tea.Cmd { m.tab = tabJobs; m.rebuildTable(); return nil }},
		{"implants", "go to implants", func(m *Model) tea.Cmd { m.tab = tabImplants; m.rebuildTable(); return nil }},
		{"loot", "go to loot", func(m *Model) tea.Cmd { m.tab = tabLoot; m.rebuildTable(); return nil }},
		{"operators", "go to operators", func(m *Model) tea.Cmd { m.tab = tabOperators; m.rebuildTable(); return nil }},
		{"events", "go to event log", func(m *Model) tea.Cmd { m.tab = tabEvents; m.rebuildTable(); return nil }},
		{"generate", "build a new implant", func(m *Model) tea.Cmd {
			m.tab = tabImplants
			m.mode = modeGenerate
			m.gen = newGenForm()
			if c2 := m.defaultC2(); c2 != "" {
				m.gen.c2 = c2
			}
			return nil
		}},
		{"listener", "start a listener", func(m *Model) tea.Cmd {
			m.tab = tabJobs
			m.mode = modeListener
			m.listener = newListenerForm()
			return nil
		}},
		{"refresh", "refresh all data", func(m *Model) tea.Cmd { return refreshCmd(m.c) }},
		{"quit", "exit", func(m *Model) tea.Cmd { return tea.Quit }},
	}
}

func (m Model) filteredPalette() []paletteItem {
	q := strings.ToLower(m.palette.Value())
	if q == "" {
		return m.paletteItems
	}
	var out []paletteItem
	for _, it := range m.paletteItems {
		if strings.Contains(it.name, q) || strings.Contains(it.desc, q) {
			out = append(out, it)
		}
	}
	return out
}

func (m Model) keyPalette(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.palette.Blur()
		m.mode = modeNormal
		return m, nil
	case "up":
		m.paletteSel = max(0, m.paletteSel-1)
		return m, nil
	case "down":
		m.paletteSel++
		return m, nil
	case "enter":
		items := m.filteredPalette()
		if len(items) == 0 {
			m.mode = modeNormal
			return m, nil
		}
		sel := m.paletteSel
		if sel >= len(items) {
			sel = len(items) - 1
		}
		m.palette.Blur()
		if m.mode != modeGenerate && m.mode != modeListener {
			m.mode = modeNormal
		}
		cmd := items[sel].run(&m)
		return m, cmd
	}
	var cmd tea.Cmd
	m.palette, cmd = m.palette.Update(msg)
	m.paletteSel = 0
	return m, cmd
}

func (m Model) viewPalette() string {
	var b strings.Builder
	b.WriteString(m.palette.View())
	b.WriteString("\n\n")
	items := m.filteredPalette()
	sel := m.paletteSel
	if sel >= len(items) {
		sel = len(items) - 1
	}
	for i, it := range items {
		prefix := "  "
		line := styleFormValue.Render(it.name) + "  " + styleDim.Render(it.desc)
		if i == sel {
			prefix = styleFormFocus.Render("▸ ")
			line = styleFormFocus.Render(it.name) + "  " + styleDim.Render(it.desc)
		}
		b.WriteString(prefix + line + "\n")
	}
	return styleOverlay.Render(b.String())
}
