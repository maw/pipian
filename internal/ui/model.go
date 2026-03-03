package ui

import (
	"sort"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/maw/pipian/internal/tunnel"
)

type viewMode int

const (
	viewList viewMode = iota
	viewForm
)

type sortMode int

const (
	sortName sortMode = iota
	sortStatus
	sortModeCount
)

// statusMsg is sent after an async operation to trigger a status refresh.
type statusMsg struct{}

// errMsg carries an error message to display.
type errMsg struct{ err error }

type model struct {
	list    list.Model
	manager *tunnel.Manager
	mode    viewMode
	form    formModel
	sort    sortMode
	width   int
	height  int
	msg     string // status message shown briefly
}

// New creates the root bubbletea model.
func New(mgr *tunnel.Manager) model {
	items := statusToItems(mgr.Status())
	delegate := list.NewDefaultDelegate()
	l := list.New(items, delegate, 0, 0)
	l.Title = "ppn — SSH Tunnels"
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.AdditionalShortHelpKeys = func() []key.Binding {
		return []key.Binding{
			keys.Connect, keys.Disconnect, keys.ConnectAll,
			keys.DisconnectAll, keys.New, keys.Edit,
		}
	}

	return model{
		list:    l,
		manager: mgr,
		mode:    viewList,
	}
}

func statusToItems(statuses []tunnel.TunnelStatus) []list.Item {
	items := make([]list.Item, len(statuses))
	for i, s := range statuses {
		items[i] = tunnelItem{status: s}
	}
	return items
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.SetSize(msg.Width, msg.Height)
		return m, nil

	case statusMsg:
		m.refreshList()
		return m, nil

	case errMsg:
		m.msg = errorStyle.Render("Error: " + msg.err.Error())
		return m, nil
	}

	if m.mode == viewForm {
		return m.updateForm(msg)
	}
	return m.updateList(msg)
}

func (m model) updateList(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Don't handle our keys when filtering
		if m.list.FilterState() == list.Filtering {
			break
		}

		switch {
		case key.Matches(msg, keys.Connect) || key.Matches(msg, keys.ConnectEnter):
			if item, ok := m.list.SelectedItem().(tunnelItem); ok {
				return m, m.connectTunnel(item.status.Tunnel.Name)
			}

		case key.Matches(msg, keys.Disconnect):
			if item, ok := m.list.SelectedItem().(tunnelItem); ok {
				return m, m.disconnectTunnel(item.status.Tunnel.Name)
			}

		case key.Matches(msg, keys.ConnectAll):
			return m, m.connectAll()

		case key.Matches(msg, keys.DisconnectAll):
			return m, m.disconnectAll()

		case key.Matches(msg, keys.New):
			m.mode = viewForm
			m.form = newForm(nil)
			return m, nil

		case key.Matches(msg, keys.Edit):
			if item, ok := m.list.SelectedItem().(tunnelItem); ok {
				t := item.status.Tunnel
				m.mode = viewForm
				m.form = newForm(&t)
				return m, nil
			}

		case key.Matches(msg, keys.Sort):
			m.sort = (m.sort + 1) % sortModeCount
			m.refreshList()
			return m, nil

		case key.Matches(msg, keys.Quit):
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) updateForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			m.mode = viewList
			return m, nil
		case "enter":
			t, err := m.form.toTunnel()
			if err != nil {
				m.form.err = err.Error()
				return m, nil
			}
			if m.form.editing != "" {
				if err := m.manager.UpdateTunnel(t); err != nil {
					m.form.err = err.Error()
					return m, nil
				}
			} else {
				if err := m.manager.AddTunnel(t); err != nil {
					m.form.err = err.Error()
					return m, nil
				}
			}
			m.mode = viewList
			m.refreshList()
			m.msg = successStyle.Render("Tunnel saved: " + t.Name)
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.form, cmd = m.form.Update(msg)
	return m, cmd
}

func (m *model) refreshList() {
	statuses := m.manager.Status()
	switch m.sort {
	case sortName:
		sort.Slice(statuses, func(i, j int) bool {
			return statuses[i].Tunnel.Name < statuses[j].Tunnel.Name
		})
	case sortStatus:
		sort.Slice(statuses, func(i, j int) bool {
			if statuses[i].Active != statuses[j].Active {
				return statuses[i].Active
			}
			return statuses[i].Tunnel.Name < statuses[j].Tunnel.Name
		})
	}
	m.list.SetItems(statusToItems(statuses))
}

func (m model) connectTunnel(name string) tea.Cmd {
	return func() tea.Msg {
		if err := m.manager.Connect(name); err != nil {
			return errMsg{err}
		}
		return statusMsg{}
	}
}

func (m model) disconnectTunnel(name string) tea.Cmd {
	return func() tea.Msg {
		if err := m.manager.Disconnect(name); err != nil {
			return errMsg{err}
		}
		return statusMsg{}
	}
}

func (m model) connectAll() tea.Cmd {
	return func() tea.Msg {
		m.manager.ConnectAll()
		return statusMsg{}
	}
}

func (m model) disconnectAll() tea.Cmd {
	return func() tea.Msg {
		m.manager.DisconnectAll()
		return statusMsg{}
	}
}

func (m model) View() string {
	if m.mode == viewForm {
		return m.form.View()
	}

	view := m.list.View()
	if m.msg != "" {
		view += "\n" + m.msg
	}
	return view
}
