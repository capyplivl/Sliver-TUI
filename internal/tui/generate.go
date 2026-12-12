package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/capy/sliver-tui/internal/client"
	tea "github.com/charmbracelet/bubbletea"
)

type genForm struct {
	field     int
	osIdx     int
	archIdx   int
	fmtIdx    int
	isBeacon  bool
	c2        string
	interval  string
	jitter    string
	reconnect string
	obfuscate bool
	evasion   bool
	debug     bool
	saveDir   string
	name      string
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

const (
	gfOS = iota
	gfArch
	gfFormat
	gfBeacon
	gfC2
	gfInterval
	gfJitter
	gfReconnect
	gfObfuscate
	gfEvasion
	gfDebug
	gfSaveDir
	gfName
	genFields
)

func newGenForm() genForm {
	return genForm{
		c2:        "mtls://",
		interval:  "60",
		jitter:    "30",
		reconnect: "60",
		obfuscate: true,
		saveDir:   filepath.Join(os.Getenv("HOME"), "implants"),
	}
}

func (m Model) keyGenerate(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	g := &m.gen
	switch msg.String() {
	case "esc":
		m.mode = modeNormal
		return m, nil
	case "up", "shift+tab":
		g.field = wrap(g.field-1, genFields)
		return m, nil
	case "down", "tab":
		g.field = wrap(g.field+1, genFields)
		return m, nil
	case "left":
		g.cycle(-1)
		return m, nil
	case "right":
		g.cycle(1)
		return m, nil
	case "enter":
		spec := client.GenerateSpec{
			Name:      g.name,
			OS:        genOS[g.osIdx],
			Arch:      genArch[g.archIdx],
			Format:    genFormat[g.fmtIdx].val,
			IsBeacon:  g.isBeacon,
			C2URL:     g.c2,
			Obfuscate: g.obfuscate,
			Evasion:   g.evasion,
			Debug:     g.debug,
			SaveDir:   g.saveDir,
		}
		spec.Interval, _ = strconv.ParseInt(g.interval, 10, 64)
		spec.Jitter, _ = strconv.ParseInt(g.jitter, 10, 64)
		spec.Reconnect, _ = strconv.ParseInt(g.reconnect, 10, 64)
		m.pushToast("building implant, cross-compile may take a minute", "info")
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
	case gfOS:
		g.osIdx = wrap(g.osIdx+d, len(genOS))
	case gfArch:
		g.archIdx = wrap(g.archIdx+d, len(genArch))
	case gfFormat:
		g.fmtIdx = wrap(g.fmtIdx+d, len(genFormat))
	case gfBeacon:
		g.isBeacon = !g.isBeacon
	case gfObfuscate:
		g.obfuscate = !g.obfuscate
	case gfEvasion:
		g.evasion = !g.evasion
	case gfDebug:
		g.debug = !g.debug
	}
}

func (g *genForm) edit(f func(string) string) {
	switch g.field {
	case gfC2:
		g.c2 = f(g.c2)
	case gfInterval:
		g.interval = f(g.interval)
	case gfJitter:
		g.jitter = f(g.jitter)
	case gfReconnect:
		g.reconnect = f(g.reconnect)
	case gfSaveDir:
		g.saveDir = f(g.saveDir)
	case gfName:
		g.name = f(g.name)
	}
}

func wrap(i, n int) int {
	return (i%n + n) % n
}

func onoff(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func (m Model) viewGenerate() string {
	g := m.gen
	var b strings.Builder
	b.WriteString(styleTitle.Render(" Implant builder "))
	b.WriteString("\n\n")

	row := func(idx int, label, val string) {
		mark := "  "
		lbl := styleFormLabel.Render(fmt.Sprintf("%-11s", label))
		v := styleFormValue.Render(val)
		if g.field == idx {
			mark = styleFormFocus.Render("> ")
			v = styleFormFocus.Render(val)
		}
		fmt.Fprintf(&b, "%s%s %s\n", mark, lbl, v)
	}
	section := func(s string) { b.WriteString(styleDim.Render(s) + "\n") }

	section("target")
	row(gfOS, "OS", genOS[g.osIdx])
	row(gfArch, "Arch", genArch[g.archIdx])
	row(gfFormat, "Format", genFormat[g.fmtIdx].label)
	section("c2")
	row(gfBeacon, "Beacon", onoff(g.isBeacon))
	row(gfC2, "C2 URL", g.c2)
	if g.isBeacon {
		row(gfInterval, "Interval", g.interval+"s")
		row(gfJitter, "Jitter", g.jitter+"s")
	} else {
		row(gfInterval, "Interval", styleDim.Render(g.interval+"s (beacon only)"))
		row(gfJitter, "Jitter", styleDim.Render(g.jitter+"s (beacon only)"))
	}
	row(gfReconnect, "Reconnect", g.reconnect+"s")
	section("options")
	row(gfObfuscate, "Obfuscate", onoff(g.obfuscate))
	row(gfEvasion, "Evasion", onoff(g.evasion))
	row(gfDebug, "Debug", onoff(g.debug))
	section("output")
	row(gfSaveDir, "Save dir", g.saveDir)
	row(gfName, "Name", g.name+" (blank = auto)")

	b.WriteString("\n")
	b.WriteString(styleHint.Render("up/down field - left/right toggle - type to edit - enter build - esc cancel"))
	return styleOverlay.Render(b.String())
}
