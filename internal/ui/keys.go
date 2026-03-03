package ui

import "github.com/charmbracelet/bubbles/key"

type keyMap struct {
	Connect       key.Binding
	ConnectEnter  key.Binding
	Disconnect    key.Binding
	ConnectAll    key.Binding
	DisconnectAll key.Binding
	New           key.Binding
	Edit          key.Binding
	Sort          key.Binding
	Quit          key.Binding
}

var keys = keyMap{
	Connect: key.NewBinding(
		key.WithKeys("c"),
		key.WithHelp("c", "connect"),
	),
	ConnectEnter: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "connect"),
	),
	Disconnect: key.NewBinding(
		key.WithKeys("d"),
		key.WithHelp("d", "disconnect"),
	),
	ConnectAll: key.NewBinding(
		key.WithKeys("a"),
		key.WithHelp("a", "connect all"),
	),
	DisconnectAll: key.NewBinding(
		key.WithKeys("A"),
		key.WithHelp("A", "disconnect all"),
	),
	New: key.NewBinding(
		key.WithKeys("n"),
		key.WithHelp("n", "new tunnel"),
	),
	Edit: key.NewBinding(
		key.WithKeys("e"),
		key.WithHelp("e", "edit tunnel"),
	),
	Sort: key.NewBinding(
		key.WithKeys("s"),
		key.WithHelp("s", "cycle sort"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q"),
		key.WithHelp("q", "quit"),
	),
}
