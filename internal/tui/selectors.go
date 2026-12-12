package tui

import (
	"fmt"
	"strings"

	"github.com/bishopfox/sliver/protobuf/clientpb"
)

func (m Model) selectedSession() *clientpb.Session {
	row := m.table.SelectedRow()
	if row == nil {
		return nil
	}
	for _, s := range m.data.sessions {
		if shortID(s.ID) == row[0] {
			return s
		}
	}
	return nil
}

func (m Model) selectedBeacon() *clientpb.Beacon {
	row := m.table.SelectedRow()
	if row == nil {
		return nil
	}
	for _, b := range m.data.beacons {
		if shortID(b.ID) == row[0] {
			return b
		}
	}
	return nil
}

func (m Model) selectedJob() *clientpb.Job {
	row := m.table.SelectedRow()
	if row == nil {
		return nil
	}
	for _, j := range m.data.jobs {
		if fmt.Sprintf("%d", j.ID) == row[0] {
			return j
		}
	}
	return nil
}

func (m Model) defaultC2() string {
	counts := map[string]int{}
	for _, b := range m.data.builds {
		if b.C2 != "" {
			counts[b.C2]++
		}
	}
	best, bestN := "", 0
	for url, n := range counts {
		if n > bestN {
			best, bestN = url, n
		}
	}
	return best
}

func sessionInfo(s *clientpb.Session) string {
	var b strings.Builder
	add := func(k, v string) {
		fmt.Fprintf(&b, "%s %s\n", styleFormLabel.Render(fmt.Sprintf("%-14s", k)), v)
	}
	add("ID", s.ID)
	add("Name", s.Name)
	add("Hostname", s.Hostname)
	add("Username", fmt.Sprintf("%s (uid=%s gid=%s)", s.Username, s.UID, s.GID))
	add("OS/Arch", fmt.Sprintf("%s/%s", s.OS, s.Arch))
	add("Version", s.Version)
	add("PID", fmt.Sprintf("%d", s.PID))
	add("Filename", s.Filename)
	add("Transport", s.Transport)
	add("Remote", s.RemoteAddress)
	add("Active C2", s.ActiveC2)
	add("Integrity", s.Integrity)
	add("Last checkin", ago(s.LastCheckin))
	if s.Evasion {
		add("Evasion", "on")
	}
	b.WriteString("\n")
	b.WriteString(styleHint.Render("x: execute   l: ls   esc: back"))
	return b.String()
}
