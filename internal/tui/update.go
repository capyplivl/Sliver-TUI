package tui

import (
	"strings"

	"github.com/capy/sliver-tui/internal/client"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.mode {
	case modeHelp:
		m.mode = modeNormal
		return m, nil
	case modePalette:
		return m.keyPalette(msg)
	case modeFilter:
		return m.keyFilter(msg)
	case modeGenerate:
		return m.keyGenerate(msg)
	case modeListener:
		return m.keyListener(msg)
	case modeExec:
		return m.keyExec(msg)
	case modeSessionDetail:
		return m.keyDetail(msg)
	case modeBeaconTasks:
		return m.keyBeaconTasks(msg)
	case modeBeaconTaskDetail:
		return m.keyBeaconTaskDetail(msg)
	}
	return m.keyNormal(msg)
}

func (m Model) keyNormal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Quit):
		return m, tea.Quit
	case key.Matches(msg, keys.Help):
		m.mode = modeHelp
		return m, nil
	case key.Matches(msg, keys.Palette):
		m.mode = modePalette
		m.palette.SetValue("")
		m.palette.Focus()
		m.paletteItems = allCommands()
		m.paletteSel = 0
		return m, nil
	case key.Matches(msg, keys.Filter):
		m.mode = modeFilter
		m.filter.SetValue(m.filterStr)
		m.filter.Focus()
		return m, nil
	case key.Matches(msg, keys.Refresh):
		return m, refreshCmd(m.c)
	case key.Matches(msg, keys.Right, keys.Tab):
		m.tab = (m.tab + 1) % tab(len(tabNames))
		m.filterStr = ""
		m.rebuildTable()
		return m, nil
	case key.Matches(msg, keys.Left, keys.ShiftT):
		m.tab = (m.tab - 1 + tab(len(tabNames))) % tab(len(tabNames))
		m.filterStr = ""
		m.rebuildTable()
		return m, nil
	case key.Matches(msg, keys.Enter):
		return m.onEnter()
	case key.Matches(msg, keys.Kill):
		return m.onKill()
	case key.Matches(msg, keys.New):
		return m.onNew()
	case msg.String() == "1", msg.String() == "2", msg.String() == "3",
		msg.String() == "4", msg.String() == "5", msg.String() == "6", msg.String() == "7":
		m.tab = tab(msg.String()[0] - '1')
		m.filterStr = ""
		m.rebuildTable()
		return m, nil
	}
	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m Model) keyFilter(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter", "esc":
		m.filterStr = m.filter.Value()
		if msg.String() == "esc" {
			m.filterStr = ""
		}
		m.filter.Blur()
		m.mode = modeNormal
		m.rebuildTable()
		return m, nil
	}
	var cmd tea.Cmd
	m.filter, cmd = m.filter.Update(msg)
	m.filterStr = m.filter.Value()
	m.rebuildTable()
	return m, cmd
}

func (m Model) onEnter() (tea.Model, tea.Cmd) {
	switch m.tab {
	case tabSessions:
		s := m.selectedSession()
		if s == nil {
			return m, nil
		}
		m.detailSess = s
		m.detailBeacn = nil
		m.target = client.Target{ID: s.ID, IsBeacon: false}
		m.mode = modeSessionDetail
		m.execCWD = "."
		m.execView.SetContent(sessionInfo(s))
		return m, nil
	case tabBeacons:
		b := m.selectedBeacon()
		if b == nil {
			return m, nil
		}
		m.detailBeacn = b
		m.detailSess = nil
		m.target = client.Target{ID: b.ID, IsBeacon: true}
		m.mode = modeBeaconTasks
		m.beaconTasks = nil
		m.taskSel = 0
		return m, beaconTasksCmd(m.c, b.ID)
	}
	return m, nil
}

func (m Model) onKill() (tea.Model, tea.Cmd) {
	switch m.tab {
	case tabJobs:
		j := m.selectedJob()
		if j == nil {
			return m, nil
		}
		return m, killJobCmd(m.c, j.ID)
	}
	return m, nil
}

func (m Model) onNew() (tea.Model, tea.Cmd) {
	switch m.tab {
	case tabImplants:
		m.mode = modeGenerate
		m.gen = newGenForm()
		if c2 := m.defaultC2(); c2 != "" {
			m.gen.c2 = c2
		}
		return m, nil
	case tabJobs:
		m.mode = modeListener
		m.listener = newListenerForm()
		return m, nil
	}
	return m, nil
}

func (m Model) keyExec(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.exec.Blur()
		if m.target.IsBeacon {
			m.mode = modeBeaconTasks
		} else {
			m.mode = modeSessionDetail
		}
		return m, nil
	case "enter":
		line := strings.TrimSpace(m.exec.Value())
		m.exec.SetValue("")
		if line == "" || m.target.ID == "" {
			return m, nil
		}
		// Shell mode wraps the line in the target-OS shell so pipes, globs and
		// redirects work; plain exec treats the first field as the binary.
		if m.execShell {
			osName := m.targetOS()
			path, args := client.ShellArgv(osName, line)
			return m, execCmd(m.c, m.target, path, args)
		}
		fields := strings.Fields(line)
		return m, execCmd(m.c, m.target, fields[0], fields[1:])
	}
	var cmd tea.Cmd
	m.exec, cmd = m.exec.Update(msg)
	return m, cmd
}

// targetOS resolves the OS string of the current detail target for shell
// wrapping; defaults to a POSIX shell when unknown.
func (m Model) targetOS() string {
	if m.detailSess != nil {
		return m.detailSess.OS
	}
	if m.detailBeacn != nil {
		return m.detailBeacn.OS
	}
	return "linux"
}
