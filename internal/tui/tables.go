package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/table"
)

func (m *Model) rebuildTable() {
	w := m.width
	if w < 20 {
		w = 80
	}
	var cols []table.Column
	var rows []table.Row

	match := func(fields ...string) bool {
		if m.filterStr == "" {
			return true
		}
		q := strings.ToLower(m.filterStr)
		for _, f := range fields {
			if strings.Contains(strings.ToLower(f), q) {
				return true
			}
		}
		return false
	}

	switch m.tab {
	case tabSessions:
		cols = []table.Column{
			{Title: "ID", Width: 10}, {Title: "Name", Width: 14}, {Title: "User", Width: 16},
			{Title: "Host", Width: 16}, {Title: "OS", Width: 12}, {Title: "Remote", Width: 20},
			{Title: "Last", Width: 10},
		}
		for _, s := range m.data.sessions {
			if !match(s.ID, s.Name, s.Username, s.Hostname, s.OS) {
				continue
			}
			rows = append(rows, table.Row{
				shortID(s.ID), s.Name, fmt.Sprintf("%s/%s", s.Username, s.UID),
				s.Hostname, fmt.Sprintf("%s/%s", s.OS, s.Arch), s.RemoteAddress, ago(s.LastCheckin),
			})
		}
	case tabBeacons:
		cols = []table.Column{
			{Title: "ID", Width: 10}, {Title: "Name", Width: 14}, {Title: "User", Width: 16},
			{Title: "Host", Width: 16}, {Title: "OS", Width: 12}, {Title: "Next", Width: 10},
			{Title: "Tasks", Width: 8},
		}
		for _, b := range m.data.beacons {
			if !match(b.ID, b.Name, b.Username, b.Hostname, b.OS) {
				continue
			}
			rows = append(rows, table.Row{
				shortID(b.ID), b.Name, b.Username, b.Hostname,
				fmt.Sprintf("%s/%s", b.OS, b.Arch), until(b.NextCheckin),
				fmt.Sprintf("%d/%d", b.TasksCountCompleted, b.TasksCount),
			})
		}
	case tabJobs:
		cols = []table.Column{
			{Title: "ID", Width: 6}, {Title: "Name", Width: 16}, {Title: "Proto", Width: 10},
			{Title: "Port", Width: 8}, {Title: "Domains", Width: 30},
		}
		for _, j := range m.data.jobs {
			if !match(j.Name, j.Protocol) {
				continue
			}
			rows = append(rows, table.Row{
				fmt.Sprintf("%d", j.ID), j.Name, j.Protocol,
				fmt.Sprintf("%d", j.Port), strings.Join(j.Domains, ","),
			})
		}
	case tabImplants:
		cols = []table.Column{
			{Title: "Name", Width: 26}, {Title: "OS", Width: 10}, {Title: "Arch", Width: 8},
			{Title: "Format", Width: 12}, {Title: "Kind", Width: 8}, {Title: "MD5", Width: 34},
		}
		for _, b := range m.data.builds {
			if !match(b.Name, b.OS, b.Arch, b.Format) {
				continue
			}
			kind := "session"
			if b.IsBeacon {
				kind = "beacon"
			}
			rows = append(rows, table.Row{b.Name, b.OS, b.Arch, b.Format, kind, b.MD5})
		}
	case tabLoot:
		cols = []table.Column{
			{Title: "ID", Width: 12}, {Title: "Name", Width: 30}, {Title: "Type", Width: 12},
			{Title: "Size", Width: 10},
		}
		for _, l := range m.data.loot {
			if !match(l.Name) {
				continue
			}
			rows = append(rows, table.Row{shortID(l.ID), l.Name, l.FileType.String(), humanSize(l.Size)})
		}
	case tabOperators:
		cols = []table.Column{{Title: "Operator", Width: 30}, {Title: "Status", Width: 12}}
		for _, o := range m.data.operators {
			if !match(o.Name) {
				continue
			}
			status := "offline"
			if o.Online {
				status = "online"
			}
			rows = append(rows, table.Row{o.Name, status})
		}
	case tabEvents:
		cols = []table.Column{{Title: "Time", Width: 12}, {Title: "Kind", Width: 8}, {Title: "Event", Width: w - 24}}
		for i := len(m.eventLog) - 1; i >= 0; i-- {
			e := m.eventLog[i]
			if !match(e.text) {
				continue
			}
			rows = append(rows, table.Row{e.stamp.Format("15:04:05"), e.kind, e.text})
		}
	}

	m.table.SetRows([]table.Row{})
	m.table.SetColumns(cols)
	m.table.SetRows(rows)
	if m.table.Cursor() >= len(rows) {
		m.table.SetCursor(max(0, len(rows)-1))
	}
}

func shortID(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

func ago(ts int64) string {
	if ts == 0 {
		return "-"
	}
	d := time.Since(time.Unix(ts, 0)).Round(time.Second)
	return d.String()
}

func until(ts int64) string {
	if ts == 0 {
		return "-"
	}
	d := time.Until(time.Unix(ts, 0)).Round(time.Second)
	if d < 0 {
		return "due"
	}
	return d.String()
}

func humanSize(n int64) string {
	const u = 1024
	if n < u {
		return fmt.Sprintf("%dB", n)
	}
	div, exp := int64(u), 0
	for x := n / u; x >= u; x /= u {
		div *= u
		exp++
	}
	return fmt.Sprintf("%.1f%cB", float64(n)/float64(div), "KMGTPE"[exp])
}
