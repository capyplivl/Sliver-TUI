package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/capy/sliver-tui/internal/client"
	tea "github.com/charmbracelet/bubbletea"
)

type genForm struct {
	field    int
	osIdx    int
	archIdx  int
	fmtIdx   int
	isBeacon bool
	c2       string
	interval string
	jitter   string
	name     string
}

var (
	genOS     = []string{"windows", "linux", "darwin"}
	genArch   = []string{"amd64", "386", "arm64"}
	genFormat = []struct {
		label string
		val   clientpb.OutputFormat
	}{
		{"executable", clientpb.OutputFormat_EXECUTABLE},
		{"shellcode", clientpb.OutputFormat_SHELLCODE},
		{"shared", clientpb.OutputFormat_SHARED_LIB},
		{"service", clientpb.OutputFormat_SERVICE},
	}
)

const genFields = 8

func newGenForm() genForm {
	return genForm{c2: "mtls://89.203.249.156:8443", interval: "60", jitter: "30"}
}

func (m Model) keyGenerate(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	g := &m.gen
	switch msg.String() {
	case "esc":
		m.mode = modeNormal
		return m, nil
	case "up", "shift+tab":
		g.field = (g.field - 1 + genFields) % genFields
		return m, nil
	case "down", "tab":
		g.field = (g.field + 1) % genFields
		return m, nil
	case "left":
		g.cycle(-1)
		return m, nil
	case "right":
		g.cycle(1)
		return m, nil
	case "enter":
		spec := client.GenerateSpec{
			Name:     g.name,
			OS:       genOS[g.osIdx],
			Arch:     genArch[g.archIdx],
			Format:   genFormat[g.fmtIdx].val,
			IsBeacon: g.isBeacon,
			C2URL:    g.c2,
		}
		spec.Interval, _ = strconv.ParseInt(g.interval, 10, 64)
		spec.Jitter, _ = strconv.ParseInt(g.jitter, 10, 64)
		m.pushToast("building implant… (may take a minute)", "info")
		return m, generateCmd(m.c, spec)
	case "backspace":
		g.edit(func(s string) string {
			if len(s) == 0 {
				return s
			}
			return s[:len(s)-1]
		})
		return m, nil
	default:
		if len(msg.String()) == 1 {
			ch := msg.String()
			g.edit(func(s string) string { return s + ch })
		}
		return m, nil
	}
}

func (g *genForm) cycle(d int) {
	switch g.field {
	case 0:
		g.osIdx = wrap(g.osIdx+d, len(genOS))
	case 1:
		g.archIdx = wrap(g.archIdx+d, len(genArch))
	case 2:
		g.fmtIdx = wrap(g.fmtIdx+d, len(genFormat))
	case 3:
		g.isBeacon = !g.isBeacon
	}
}

func (g *genForm) edit(f func(string) string) {
	switch g.field {
	case 4:
		g.c2 = f(g.c2)
	case 5:
		g.interval = f(g.interval)
	case 6:
		g.jitter = f(g.jitter)
	case 7:
		g.name = f(g.name)
	}
}

func wrap(i, n int) int {
	return (i%n + n) % n
}

func (m Model) viewGenerate() string {
	g := m.gen
	var b strings.Builder
	b.WriteString(styleTitle.Render(" Generate implant "))
	b.WriteString("\n\n")

	row := func(idx int, label, val string) {
		mark := "  "
		lbl := styleFormLabel.Render(fmt.Sprintf("%-12s", label))
		v := styleFormValue.Render(val)
		if g.field == idx {
			mark = styleFormFocus.Render("▸ ")
			v = styleFormFocus.Render(val)
		}
		fmt.Fprintf(&b, "%s%s %s\n", mark, lbl, v)
	}
	beacon := "no"
	if g.isBeacon {
		beacon = "yes"
	}
	row(0, "OS", genOS[g.osIdx])
	row(1, "Arch", genArch[g.archIdx])
	row(2, "Format", genFormat[g.fmtIdx].label)
	row(3, "Beacon", beacon)
	row(4, "C2 URL", g.c2)
	row(5, "Interval", g.interval+"s")
	row(6, "Jitter", g.jitter+"s")
	row(7, "Name", g.name+" (blank=auto)")
	b.WriteString("\n")
	b.WriteString(styleHint.Render("↑/↓ field · ←/→ change · type to edit · enter build · esc cancel"))
	return styleOverlay.Render(b.String())
}
