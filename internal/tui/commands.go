package tui

import (
	"context"
	"time"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/capy/sliver-tui/internal/client"
	tea "github.com/charmbracelet/bubbletea"
)

type dataMsg struct {
	sessions  []*clientpb.Session
	beacons   []*clientpb.Beacon
	jobs      []*clientpb.Job
	builds    []client.Build
	loot      []*clientpb.Loot
	operators []*clientpb.Operator
	err       error
}

type eventMsg struct{ ev *clientpb.Event }
type streamClosedMsg struct{}
type tickMsg time.Time
type actionMsg struct {
	text string
	err  error
}
type genResultMsg struct {
	name string
	path string
	err  error
}
type execResultMsg struct {
	out string
	err error
}
type lsResultMsg struct {
	path  string
	files *lsView
	err   error
}
type beaconTasksMsg struct {
	tasks []*clientpb.BeaconTask
	err   error
}

func refreshCmd(c *client.Client) tea.Cmd {
	return func() tea.Msg {
		var m dataMsg
		if m.sessions, m.err = c.Sessions(); m.err != nil {
			return m
		}
		if m.beacons, m.err = c.Beacons(); m.err != nil {
			return m
		}
		if m.jobs, m.err = c.Jobs(); m.err != nil {
			return m
		}
		if m.builds, m.err = c.Builds(); m.err != nil {
			return m
		}
		if m.loot, m.err = c.Loot(); m.err != nil {
			return m
		}
		if m.operators, m.err = c.Operators(); m.err != nil {
			return m
		}
		return m
	}
}

func tickCmd() tea.Cmd {
	return tea.Tick(5*time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func listenEventsCmd(ch <-chan *clientpb.Event) tea.Cmd {
	return func() tea.Msg {
		ev, ok := <-ch
		if !ok {
			return streamClosedMsg{}
		}
		return eventMsg{ev: ev}
	}
}

func startEventsCmd(c *client.Client) tea.Cmd {
	return func() tea.Msg {
		ch, err := c.Events(context.Background())
		if err != nil {
			return actionMsg{text: "event stream", err: err}
		}
		return eventStreamMsg{ch: ch}
	}
}

type eventStreamMsg struct{ ch <-chan *clientpb.Event }

func killJobCmd(c *client.Client, id uint32) tea.Cmd {
	return func() tea.Msg {
		if err := c.KillJob(id); err != nil {
			return actionMsg{text: "kill job", err: err}
		}
		return actionMsg{text: "job killed"}
	}
}

func startListenerCmd(c *client.Client, proto, host string, port uint32) tea.Cmd {
	return func() tea.Msg {
		var err error
		switch proto {
		case "mtls":
			_, err = c.StartMTLSListener(host, port)
		case "https":
			_, err = c.StartHTTPSListener(host, port)
		case "wg":
			_, err = c.StartWGListener(port, 8889, 1337)
		default:
			_, err = c.StartMTLSListener(host, port)
		}
		if err != nil {
			return actionMsg{text: "start " + proto + " listener", err: err}
		}
		return actionMsg{text: proto + " listener started on " + host}
	}
}

func generateCmd(c *client.Client, spec client.GenerateSpec) tea.Cmd {
	return func() tea.Msg {
		res, err := c.Generate(spec)
		if err != nil {
			return genResultMsg{err: err}
		}
		msg := genResultMsg{name: res.Name}
		if spec.SaveDir != "" {
			path, serr := client.SaveBuild(spec.SaveDir, res.File)
			if serr != nil {
				msg.err = serr
			} else {
				msg.path = path
			}
		}
		return msg
	}
}

func execCmd(c *client.Client, sessionID, path string, args []string) tea.Cmd {
	return func() tea.Msg {
		res, err := c.Execute(sessionID, path, args)
		if err != nil {
			return execResultMsg{err: err}
		}
		out := string(res.GetStdout())
		if len(res.GetStderr()) > 0 {
			out += "\n[stderr]\n" + string(res.GetStderr())
		}
		return execResultMsg{out: out}
	}
}

func lsCmd(c *client.Client, sessionID, path string) tea.Cmd {
	return func() tea.Msg {
		res, err := c.Ls(sessionID, path)
		if err != nil {
			return lsResultMsg{err: err}
		}
		return lsResultMsg{path: res.GetPath(), files: newLsView(res)}
	}
}

func beaconTasksCmd(c *client.Client, beaconID string) tea.Cmd {
	return func() tea.Msg {
		tasks, err := c.BeaconTasks(beaconID)
		return beaconTasksMsg{tasks: tasks, err: err}
	}
}
