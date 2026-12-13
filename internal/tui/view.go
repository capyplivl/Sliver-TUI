package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	if m.width == 0 {
		return "connecting…"
	}

	var body string
	switch m.mode {
	case modeHelp:
		body = m.viewHelp()
	case modePalette:
		body = m.centered(m.viewPalette())
	case modeGenerate:
		body = m.centered(m.viewGenerate())
	case modeListener:
		body = m.centered(m.viewListener())
	case modeSessionDetail:
		body = m.viewSessionDetail()
	case modeExec:
		body = m.viewExec()
	case modeBeaconTasks:
		body = m.viewBeaconTasks()
	case modeBeaconTaskDetail:
		body = m.viewBeaconTaskDetail()
	default:
		body = m.table.View()
	}

	return strings.Join([]string{
		m.header(),
		m.tabBar(),
		body,
		m.footer(),
	}, "\n")
}

func (m Model) header() string {
	left := styleTitle.Render(" SLIVER-TUI ")
	counts := fmt.Sprintf("sess:%d beacons:%d jobs:%d builds:%d",
		len(m.data.sessions), len(m.data.beacons), len(m.data.jobs), len(m.data.builds))
	right := styleStatus.Render(fmt.Sprintf("%s %s  %s",
		styleStatusKey.Render(m.c.Operator), m.c.ServerVersion, counts))
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return left + strings.Repeat(" ", gap) + right
}

func (m Model) tabBar() string {
	var parts []string
	for i, name := range tabNames {
		label := fmt.Sprintf("%d:%s", i+1, name)
		if tab(i) == m.tab {
			parts = append(parts, styleTabActive.Render(label))
		} else {
			parts = append(parts, styleTabInactive.Render(label))
		}
	}
	return strings.Join(parts, " ")
}

func (m Model) footer() string {
	if m.mode == modeFilter {
		return m.filter.View()
	}
	var toastLine string
	if len(m.toasts) > 0 {
		t := m.toasts[len(m.toasts)-1]
		toastLine = renderToast(t)
	}
	if m.err != "" {
		toastLine = styleErr.Render("ERR: " + m.err)
	}
	help := styleHint.Render("?:help :cmd /:filter r:refresh tab:next q:quit")
	if m.filterStr != "" {
		help = styleStatusKey.Render("filter="+m.filterStr+" ") + help
	}
	return toastLine + "\n" + help
}

func renderToast(t toast) string {
	prefix := "• "
	switch t.kind {
	case "good":
		return styleToastGood.Render(prefix + t.text)
	case "warn":
		return styleToastWarn.Render(prefix + t.text)
	case "err":
		return styleToastErr.Render(prefix + t.text)
	default:
		return styleToastInfo.Render(prefix + t.text)
	}
}

func (m Model) centered(s string) string {
	h := max(3, m.height-8)
	return lipgloss.Place(m.width, h, lipgloss.Center, lipgloss.Center, s)
}

func (m Model) viewSessionDetail() string {
	title := "session"
	if m.detailSess != nil {
		title = sessLabel(m.detailSess)
	}
	head := styleTitle.Render(" " + title + " ")
	hint := styleHint.Render("x:exec s:shell l:ls p:ps w:pwd f:ifconfig t:netstat i:info K:kill esc:back")
	return head + "\n" + hint + "\n\n" + m.execView.View()
}

func (m Model) viewExec() string {
	title := "target"
	if m.detailSess != nil {
		title = sessLabel(m.detailSess)
	} else if m.detailBeacn != nil {
		title = fmt.Sprintf("%s@%s", m.detailBeacn.Username, m.detailBeacn.Hostname)
	}
	kind := "exec"
	if m.execShell {
		kind = "shell"
	}
	queued := ""
	if m.target.IsBeacon {
		queued = styleHint.Render("  (queued async)")
	}
	head := styleTitle.Render(" "+kind+" @ "+title+" ") + queued
	return head + "\n" + m.exec.View() + "\n\n" + m.execView.View()
}

func (m Model) viewBeaconTaskDetail() string {
	head := styleTitle.Render(" task output ")
	hint := styleHint.Render("esc/q: back to tasks")
	return head + "\n" + hint + "\n\n" + m.execView.View()
}

func (m Model) viewHelp() string {
	lines := []string{
		styleTitle.Render(" sliver-tui — keys "),
		"",
		kv("1–7 / tab / h l", "switch tab"),
		kv("↑ ↓ / j k", "move selection"),
		kv("enter", "open session detail / beacon tasks"),
		kv("x / s", "execute command / shell (session or beacon)"),
		kv("l p w f t", "ls / ps / pwd / ifconfig / netstat"),
		kv("i", "show session info (in session detail)"),
		kv("enter (beacon)", "open selected task output"),
		kv("n", "new (generate implant / start listener)"),
		kv("K", "kill session/job, remove beacon"),
		kv("r", "refresh now (auto every 5s)"),
		kv("/", "filter current table"),
		kv(":", "command palette"),
		kv("?", "toggle this help"),
		kv("esc", "back / cancel"),
		kv("q / ctrl+c", "quit"),
		"",
		styleHint.Render("press any key to close"),
	}
	return styleOverlay.Render(strings.Join(lines, "\n"))
}

func kv(k, v string) string {
	return styleFormLabel.Render(fmt.Sprintf("%-18s", k)) + styleFormValue.Render(v)
}
