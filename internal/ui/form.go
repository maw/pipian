package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/maw/pipian/internal/config"
)

const (
	fieldName = iota
	fieldHost
	fieldUser
	fieldLocalPort
	fieldRemoteHost
	fieldRemotePort
	fieldTags
	fieldCount
)

var fieldLabels = [fieldCount]string{
	"Name", "Host", "User", "Local Port", "Remote Host", "Remote Port", "Tags",
}

type formModel struct {
	inputs  [fieldCount]textinput.Model
	focused int
	err     string
	editing string // non-empty if editing an existing tunnel
}

func newForm(t *config.Tunnel) formModel {
	var inputs [fieldCount]textinput.Model
	for i := range inputs {
		inputs[i] = textinput.New()
		inputs[i].Prompt = ""
		inputs[i].CharLimit = 256
	}
	inputs[fieldName].Placeholder = "my-tunnel"
	inputs[fieldHost].Placeholder = "example.com"
	inputs[fieldUser].Placeholder = "user"
	inputs[fieldLocalPort].Placeholder = "8080"
	inputs[fieldRemoteHost].Placeholder = "localhost"
	inputs[fieldRemotePort].Placeholder = "80"
	inputs[fieldTags].Placeholder = "work, dev (comma separated)"

	if t != nil {
		inputs[fieldName].SetValue(t.Name)
		inputs[fieldHost].SetValue(t.Host)
		inputs[fieldUser].SetValue(t.User)
		fwds := t.ResolvedForwards()
		if len(fwds) > 0 {
			inputs[fieldLocalPort].SetValue(strconv.Itoa(fwds[0].LocalPort))
			inputs[fieldRemoteHost].SetValue(fwds[0].RemoteHost)
			inputs[fieldRemotePort].SetValue(strconv.Itoa(fwds[0].RemotePort))
		}
		if len(t.Tags) > 0 {
			inputs[fieldTags].SetValue(strings.Join(t.Tags, ", "))
		}
	}

	inputs[fieldName].Focus()

	return formModel{
		inputs:  inputs,
		focused: 0,
		editing: func() string {
			if t != nil {
				return t.Name
			}
			return ""
		}(),
	}
}

func (f formModel) Update(msg tea.Msg) (formModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "down":
			f.focused = (f.focused + 1) % fieldCount
			return f, f.focusCurrent()
		case "shift+tab", "up":
			f.focused = (f.focused - 1 + fieldCount) % fieldCount
			return f, f.focusCurrent()
		}
	}

	var cmd tea.Cmd
	f.inputs[f.focused], cmd = f.inputs[f.focused].Update(msg)
	return f, cmd
}

func (f formModel) focusCurrent() tea.Cmd {
	var cmds []tea.Cmd
	for i := range f.inputs {
		if i == f.focused {
			cmds = append(cmds, f.inputs[i].Focus())
		} else {
			f.inputs[i].Blur()
		}
	}
	return tea.Batch(cmds...)
}

func (f formModel) View() string {
	var b strings.Builder

	title := "New Tunnel"
	if f.editing != "" {
		title = "Edit Tunnel: " + f.editing
	}
	b.WriteString(titleStyle.Render(title) + "\n\n")

	for i := range f.inputs {
		label := formLabelStyle.Render(fmt.Sprintf("%s:", fieldLabels[i]))
		cursor := "  "
		if i == f.focused {
			cursor = lipgloss.NewStyle().Foreground(lipgloss.Color("5")).Render("▸ ")
		}
		b.WriteString(fmt.Sprintf("%s%s\n  %s\n\n", cursor, label, f.inputs[i].View()))
	}

	if f.err != "" {
		b.WriteString(errorStyle.Render("Error: "+f.err) + "\n\n")
	}

	b.WriteString(helpStyle.Render("tab/shift-tab: navigate • enter: submit • esc: cancel"))

	return b.String()
}

func (f formModel) toTunnel() (config.Tunnel, error) {
	name := strings.TrimSpace(f.inputs[fieldName].Value())
	if name == "" {
		return config.Tunnel{}, fmt.Errorf("name is required")
	}
	host := strings.TrimSpace(f.inputs[fieldHost].Value())
	if host == "" {
		return config.Tunnel{}, fmt.Errorf("host is required")
	}
	user := strings.TrimSpace(f.inputs[fieldUser].Value())
	if user == "" {
		return config.Tunnel{}, fmt.Errorf("user is required")
	}

	localPort, err := strconv.Atoi(strings.TrimSpace(f.inputs[fieldLocalPort].Value()))
	if err != nil {
		return config.Tunnel{}, fmt.Errorf("invalid local port")
	}
	remoteHost := strings.TrimSpace(f.inputs[fieldRemoteHost].Value())
	if remoteHost == "" {
		return config.Tunnel{}, fmt.Errorf("remote host is required")
	}
	remotePort, err := strconv.Atoi(strings.TrimSpace(f.inputs[fieldRemotePort].Value()))
	if err != nil {
		return config.Tunnel{}, fmt.Errorf("invalid remote port")
	}

	var tags []string
	if tagsStr := strings.TrimSpace(f.inputs[fieldTags].Value()); tagsStr != "" {
		for _, tag := range strings.Split(tagsStr, ",") {
			tag = strings.TrimSpace(tag)
			if tag != "" {
				tags = append(tags, tag)
			}
		}
	}

	return config.Tunnel{
		Name:       name,
		Host:       host,
		User:       user,
		LocalPort:  localPort,
		RemoteHost: remoteHost,
		RemotePort: remotePort,
		Tags:       tags,
	}, nil
}
