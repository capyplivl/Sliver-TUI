package tui

import (
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type listenerForm struct {
	field    int
	protoIdx int
	host     string
	port     string
	domains  string
}

var listenerProtos = []string{"mtls", "https", "dns", "wg"}

const listenerFields = 4

func newListenerForm() listenerForm {
	return listenerForm{host: "0.0.0.0", port: "8443"}
}

func (m Model) keyListener(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	l := &m.listener
	switch msg.String() {
	case "esc":
		m.mode = modeNormal
		return m, nil
	case "up", "shift+tab":
		l.field = (l.field - 1 + listenerFields) % listenerFields
		return m, nil
	case "down", "tab":
		l.field = (l.field + 1) % listenerFields
		return m, nil
	case "left":
		if l.field == 0 {
			l.protoIdx = wrap(l.protoIdx-1, len(listenerProtos))
		}
		return m, nil
	case "right":
		if l.field == 0 {
			l.protoIdx = wrap(l.protoIdx+1, len(listenerProtos))
		}
		return m, nil
	case "enter":
		proto := listenerProtos[l.protoIdx]
		port64, _ := strconv.ParseUint(l.port, 10, 32)
		m.mode = modeNormal
		if proto == "dns" {
			doms := strings.Split(l.domains, ",")
			return m, func() tea.Msg {
				_, err := m.c.StartDNSListener(doms, uint32(port64), true)
				if err != nil {
					return actionMsg{text: "start dns listener", err: err}
				}
				return actionMsg{text: "dns listener started"}
			}
		}
		return m, startListenerCmd(m.c, proto, l.host, uint32(port64))
	case "backspace":
		l.edit(func(s string) string {
			if len(s) == 0 {
				return s
			}
			return s[:len(s)-1]
		})
		return m, nil
	default:
		if len(msg.String()) == 1 {
			ch := msg.String()
			l.edit(func(s string) string { return s + ch })
		}
		return m, nil
	}
}

func (l *listenerForm) edit(f func(string) string) {
	switch l.field {
	case 1:
		l.host = f(l.host)
	case 2:
		l.port = f(l.port)
	case 3:
		l.domains = f(l.domains)
	}
}

func (m Model) viewListener() string {
	l := m.listener
	var b strings.Builder
	b.WriteString(styleTitle.Render(" Start listener "))
	b.WriteString("\n\n")
	row := func(idx int, label, val string) {
		mark := "  "
		lbl := styleFormLabel.Render(fmt.Sprintf("%-10s", label))
		v := styleFormValue.Render(val)
		if l.field == idx {
			mark = styleFormFocus.Render("▸ ")
			v = styleFormFocus.Render(val)
		}
		fmt.Fprintf(&b, "%s%s %s\n", mark, lbl, v)
	}
	row(0, "Protocol", listenerProtos[l.protoIdx])
	row(1, "Host", l.host)
	row(2, "Port", l.port)
	row(3, "Domains", l.domains+" (dns, comma-sep)")
	b.WriteString("\n")
	b.WriteString(styleHint.Render("↑/↓ field · ←/→ protocol · type to edit · enter start · esc cancel"))
	return styleOverlay.Render(b.String())
}
