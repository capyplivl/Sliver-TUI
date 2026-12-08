package tui

import (
	"strings"
	"testing"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/capy/sliver-tui/internal/client"
	tea "github.com/charmbracelet/bubbletea"
)

func TestRenderFrames(t *testing.T) {
	c := &client.Client{ServerVersion: "v1.7.9", Operator: "capy"}
	var m tea.Model = New(c)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m, _ = m.Update(dataMsg{
		sessions: []*clientpb.Session{{ID: "abcd1234ef", Name: "SESS", Username: "root", Hostname: "box", OS: "linux", Arch: "amd64"}},
		beacons:  []*clientpb.Beacon{{ID: "beac5678ff", Username: "user", Hostname: "win", OS: "windows", Arch: "amd64"}},
		jobs:     []*clientpb.Job{{ID: 1, Name: "mtls", Protocol: "mtls", Port: 8443}},
		builds:   []client.Build{{Name: "IMPLANT_X", OS: "windows", Arch: "amd64", Format: "EXECUTABLE"}},
	})

	out := m.View()
	for _, want := range []string{"SLIVER-TUI", "Sessions", "Beacons", "capy", "v1.7.9", "SESS", "box"} {
		if !strings.Contains(out, want) {
			t.Errorf("frame missing %q", want)
		}
	}

	mm := m.(Model)
	for _, tb := range []tab{tabBeacons, tabJobs, tabImplants, tabLoot, tabOperators, tabEvents} {
		mm.tab = tb
		mm.rebuildTable()
		if mm.View() == "" {
			t.Errorf("empty frame on tab %d", tb)
		}
	}

	mm.mode = modeHelp
	if !strings.Contains(mm.View(), "command palette") {
		t.Error("help overlay missing content")
	}
	mm.mode = modeGenerate
	mm.gen = newGenForm()
	if !strings.Contains(mm.View(), "Generate implant") {
		t.Error("generate form missing")
	}
}
