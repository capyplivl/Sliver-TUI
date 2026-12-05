package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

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

func (m Model) keyDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = modeNormal
		m.detailSess = nil
		m.detailBeacn = nil
		return m, nil
	}

	if m.mode == modeSessionDetail {
		switch msg.String() {
		case "x":
			m.mode = modeExec
			m.exec.Focus()
			return m, nil
		case "l":
			if m.detailSess != nil {
				return m, lsCmd(m.c, m.detailSess.ID, m.execCWD)
			}
		case "i":
			if m.detailSess != nil {
				m.execView.SetContent(sessionInfo(m.detailSess))
			}
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.execView, cmd = m.execView.Update(msg)
	return m, cmd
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
		b.WriteString(styleDim.Render("no tasks"))
	}
	for _, t := range m.beaconTasks {
		state := t.State
		switch state {
		case "completed":
			state = styleGood.Render(state)
		case "sent", "pending":
			state = styleDim.Render(state)
		}
		fmt.Fprintf(&b, "%s  %-10s  %s  %s\n",
			shortID(t.ID), state,
			time.Unix(t.CreatedAt, 0).Format("15:04:05"),
			t.Description)
	}
	b.WriteString("\n")
	b.WriteString(styleHint.Render("esc: back"))
	return b.String()
}
