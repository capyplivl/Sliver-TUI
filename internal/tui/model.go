package tui

import (
	"fmt"
	"time"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/capy/sliver-tui/internal/client"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

type mode int

const (
	modeNormal mode = iota
	modeHelp
	modePalette
	modeGenerate
	modeListener
	modeSessionDetail
	modeBeaconTasks
	modeBeaconTaskDetail
	modeExec
	modeFilter
)

type tab int

const (
	tabSessions tab = iota
	tabBeacons
	tabJobs
	tabImplants
	tabLoot
	tabOperators
	tabEvents
)

var tabNames = []string{"Sessions", "Beacons", "Jobs", "Implants", "Loot", "Operators", "Events"}

type toast struct {
	text  string
	kind  string
	stamp time.Time
}

type Model struct {
	c       *client.Client
	data    dataMsg
	eventCh <-chan *clientpb.Event

	tab    tab
	mode   mode
	table  table.Model
	width  int
	height int

	toasts   []toast
	eventLog []toast
	err      string

	filter    textinput.Model
	filterStr string

	palette      textinput.Model
	paletteItems []paletteItem
	paletteSel   int

	gen         genForm
	listener    listenerForm
	detailSess  *clientpb.Session
	detailBeacn *clientpb.Beacon
	target      client.Target

	exec      textinput.Model
	execView  viewport.Model
	execCWD   string
	execShell bool

	beaconTasks []*clientpb.BeaconTask
	taskSel     int
	taskDetail  string
}

func New(c *client.Client) Model {
	t := table.New(table.WithFocused(true), table.WithHeight(15))
	st := table.DefaultStyles()
	st.Header = st.Header.Foreground(colAccent2).Bold(true).BorderBottom(true).BorderForeground(colDim)
	st.Selected = st.Selected.Foreground(colBg).Background(colAccent2).Bold(true)
	st.Cell = st.Cell.Foreground(colFg)
	t.SetStyles(st)

	flt := textinput.New()
	flt.Placeholder = "filter…"
	flt.Prompt = "/"

	pal := textinput.New()
	pal.Placeholder = "command…"
	pal.Prompt = ":"

	ex := textinput.New()
	ex.Placeholder = "cmd arg1 arg2"
	ex.Prompt = "$ "

	return Model{
		c:        c,
		mode:     modeNormal,
		tab:      tabSessions,
		table:    t,
		filter:   flt,
		palette:  pal,
		exec:     ex,
		execView: viewport.New(0, 0),
		execCWD:  ".",
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(refreshCmd(m.c), tickCmd(), startEventsCmd(m.c))
}

func (m *Model) pushToast(text, kind string) {
	t := toast{text: text, kind: kind, stamp: time.Now()}
	m.toasts = append(m.toasts, t)
	if len(m.toasts) > 4 {
		m.toasts = m.toasts[len(m.toasts)-4:]
	}
	m.eventLog = append(m.eventLog, t)
	if len(m.eventLog) > 500 {
		m.eventLog = m.eventLog[len(m.eventLog)-500:]
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.table.SetWidth(msg.Width)
		m.table.SetHeight(max(5, msg.Height-9))
		m.execView.Width = msg.Width - 4
		m.execView.Height = max(5, msg.Height-12)
		m.rebuildTable()
		return m, nil

	case dataMsg:
		if msg.err != nil {
			m.err = msg.err.Error()
		} else {
			m.err = ""
			m.data = msg
			m.rebuildTable()
		}
		return m, nil

	case tickMsg:
		return m, tea.Batch(refreshCmd(m.c), tickCmd())

	case eventStreamMsg:
		m.eventCh = msg.ch
		return m, listenEventsCmd(m.eventCh)

	case eventMsg:
		m.handleEvent(msg.ev)
		return m, tea.Batch(listenEventsCmd(m.eventCh), refreshCmd(m.c))

	case streamClosedMsg:
		m.pushToast("event stream closed", "err")
		return m, nil

	case actionMsg:
		if msg.err != nil {
			m.pushToast(msg.text+": "+msg.err.Error(), "err")
		} else {
			m.pushToast(msg.text, "good")
		}
		return m, refreshCmd(m.c)

	case genResultMsg:
		if msg.err != nil {
			m.pushToast("generate: "+msg.err.Error(), "err")
		} else if msg.path != "" {
			m.pushToast("built "+msg.name+" → "+msg.path, "good")
		} else {
			m.pushToast("built implant "+msg.name, "good")
		}
		m.mode = modeNormal
		return m, refreshCmd(m.c)

	case opResultMsg:
		if msg.err != nil {
			if m.target.IsBeacon {
				m.pushToast(msg.label+": "+msg.err.Error(), "err")
			} else {
				m.execView.SetContent(styleErr.Render(msg.err.Error()))
			}
			return m, nil
		}
		if msg.async {
			m.pushToast(msg.label+" queued → task "+shortID(msg.taskID), "good")
			if m.detailBeacn != nil {
				return m, beaconTasksCmd(m.c, m.detailBeacn.ID)
			}
			return m, nil
		}
		if msg.cwd != "" {
			m.execCWD = msg.cwd
		}
		m.execView.SetContent(msg.out)
		return m, nil

	case beaconTasksMsg:
		if msg.err != nil {
			m.pushToast("tasks: "+msg.err.Error(), "err")
		} else {
			m.beaconTasks = msg.tasks
			if m.taskSel >= len(m.beaconTasks) {
				m.taskSel = max(0, len(m.beaconTasks)-1)
			}
		}
		return m, nil

	case taskContentMsg:
		if msg.err != nil {
			m.pushToast("task content: "+msg.err.Error(), "err")
			return m, nil
		}
		m.taskDetail = msg.body
		m.execView.SetContent(msg.body)
		m.mode = modeBeaconTaskDetail
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	return m, tea.Batch(cmds...)
}

func (m *Model) handleEvent(ev *clientpb.Event) {
	kind := "info"
	var text string
	switch ev.EventType {
	case "session-connected":
		kind, text = "good", "session opened: "+sessLabel(ev.Session)
	case "session-disconnected":
		kind, text = "warn", "session closed: "+sessLabel(ev.Session)
	case "beacon-registered":
		kind, text = "good", "beacon registered"
	case "beacon-taskresult":
		kind, text = "info", "beacon task result"
	case "job-started":
		kind, text = "info", "job started: "+jobLabel(ev.Job)
	case "job-stopped":
		kind, text = "warn", "job stopped: "+jobLabel(ev.Job)
	case "build-completed":
		kind, text = "good", "build completed"
	case "client-joined":
		text = "operator joined"
	case "client-left":
		text = "operator left"
	default:
		if ev.Err != "" {
			kind, text = "err", ev.EventType+": "+ev.Err
		} else {
			text = ev.EventType
		}
	}
	m.pushToast(text, kind)
}

func sessLabel(s *clientpb.Session) string {
	if s == nil {
		return "?"
	}
	return fmt.Sprintf("%s@%s", s.Username, s.Hostname)
}

func jobLabel(j *clientpb.Job) string {
	if j == nil {
		return "?"
	}
	return fmt.Sprintf("%s/%d", j.Protocol, j.Port)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
