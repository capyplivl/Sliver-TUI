package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/sliverpb"
	tea "github.com/charmbracelet/bubbletea"
)

type lsView struct {
	path  string
	files []*sliverpb.FileInfo
}

func newLsView(res *sliverpb.Ls) *lsView {
	v := &lsView{path: res.GetPath(), files: res.GetFiles()}
	sort.Slice(v.files, func(i, j int) bool {
		if v.files[i].IsDir != v.files[j].IsDir {
			return v.files[i].IsDir
		}
		return v.files[i].Name < v.files[j].Name
	})
	return v
}

func (v *lsView) render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n", styleFormLabel.Render(v.path))
	for _, f := range v.files {
		name := f.Name
		if f.IsDir {
			name = styleGood.Render(name + "/")
		}
		fmt.Fprintf(&b, "%-11s %10s  %s\n", f.Mode, humanSize(f.Size), name)
	}
	return b.String()
}

// keyDetail handles the live-session detail view: post-exploitation ops run
// synchronously and their output is rendered inline in execView.
func (m Model) keyDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = modeNormal
		m.detailSess = nil
		m.detailBeacn = nil
		return m, nil
	case "x":
		m.mode = modeExec
		m.execShell = false
		m.exec.Prompt = "exec> "
		m.exec.Focus()
		return m, nil
	case "s":
		m.mode = modeExec
		m.execShell = true
		m.exec.Prompt = "sh> "
		m.exec.Focus()
		return m, nil
	case "l":
		return m, lsCmd(m.c, m.target, m.execCWD)
	case "p":
		return m, psCmd(m.c, m.target)
	case "w":
		return m, pwdCmd(m.c, m.target)
	case "f":
		return m, ifconfigCmd(m.c, m.target)
	case "t":
		return m, netstatCmd(m.c, m.target)
	case "i":
		if m.detailSess != nil {
			m.execView.SetContent(sessionInfo(m.detailSess))
		}
		return m, nil
	case "K":
		if m.detailSess != nil {
			id := m.detailSess.ID
			m.mode = modeNormal
			m.detailSess = nil
			return m, killSessionCmd(m.c, id)
		}
	}

	var cmd tea.Cmd
	m.execView, cmd = m.execView.Update(msg)
	return m, cmd
}

// keyBeaconTasks handles the beacon task list: ops are queued asynchronously
// (toast + task id), and the operator browses completed task output.
func (m Model) keyBeaconTasks(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = modeNormal
		m.detailBeacn = nil
		return m, nil
	case "up", "k":
		if m.taskSel > 0 {
			m.taskSel--
		}
		return m, nil
	case "down", "j":
		if m.taskSel < len(m.beaconTasks)-1 {
			m.taskSel++
		}
		return m, nil
	case "enter":
		if t := m.selectedTask(); t != nil {
			return m, taskContentCmd(m.c, t.ID)
		}
		return m, nil
	case "r":
		if m.detailBeacn != nil {
			return m, beaconTasksCmd(m.c, m.detailBeacn.ID)
		}
	case "x":
		m.mode = modeExec
		m.execShell = false
		m.exec.Prompt = "exec> "
		m.exec.Focus()
		return m, nil
	case "s":
		m.mode = modeExec
		m.execShell = true
		m.exec.Prompt = "sh> "
		m.exec.Focus()
		return m, nil
	case "p":
		return m, psCmd(m.c, m.target)
	case "f":
		return m, ifconfigCmd(m.c, m.target)
	case "t":
		return m, netstatCmd(m.c, m.target)
	case "l":
		return m, lsCmd(m.c, m.target, ".")
	case "K":
		if m.detailBeacn != nil {
			id := m.detailBeacn.ID
			m.mode = modeNormal
			m.detailBeacn = nil
			return m, rmBeaconCmd(m.c, id)
		}
	}
	return m, nil
}

// keyBeaconTaskDetail is the read-only viewport over one task's decoded output.
func (m Model) keyBeaconTaskDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q":
		m.mode = modeBeaconTasks
		return m, nil
	}
	var cmd tea.Cmd
	m.execView, cmd = m.execView.Update(msg)
	return m, cmd
}

func (m Model) selectedTask() *clientpb.BeaconTask {
	if m.taskSel < 0 || m.taskSel >= len(m.beaconTasks) {
		return nil
	}
	return m.beaconTasks[m.taskSel]
}

func (m Model) viewBeaconTasks() string {
	var b strings.Builder
	title := "beacon"
	if m.detailBeacn != nil {
		title = fmt.Sprintf("%s@%s", m.detailBeacn.Username, m.detailBeacn.Hostname)
	}
	b.WriteString(styleTitle.Render(" Tasks: " + title + " "))
	b.WriteString("\n\n")
	if len(m.beaconTasks) == 0 {
		b.WriteString(styleDim.Render("no tasks yet — queue one with x/s/l/p/f/t"))
	}
	for i, t := range m.beaconTasks {
		state := t.State
		switch t.State {
		case "completed":
			state = styleGood.Render(fmt.Sprintf("%-10s", state))
		default:
			state = styleDim.Render(fmt.Sprintf("%-10s", state))
		}
		cursor := "  "
		if i == m.taskSel {
			cursor = styleFormFocus.Render("▸ ")
		}
		fmt.Fprintf(&b, "%s%s  %s  %s  %s\n",
			cursor, shortID(t.ID), state,
			time.Unix(t.CreatedAt, 0).Format("15:04:05"),
			t.Description)
	}
	b.WriteString("\n")
	b.WriteString(styleHint.Render("↑↓:select enter:output  x:exec s:shell l:ls p:ps f:ifconfig t:netstat  r:refresh K:rm esc:back"))
	return b.String()
}
