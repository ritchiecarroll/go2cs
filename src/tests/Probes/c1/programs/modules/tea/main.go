package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

type model struct {
	keys  []string
	size  tea.WindowSizeMsg
	ticks int
}

type tick int

func (m model) Init() tea.Cmd {
	return tea.Tick(time.Millisecond, func(time.Time) tea.Msg { return tick(1) })
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tick:
		m.ticks += int(msg)
	case tea.WindowSizeMsg:
		m.size = msg
	case tea.KeyPressMsg:
		m.keys = append(m.keys, msg.String()+"/"+msg.Key().Keystroke())
		if msg.String() == "q" {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View { return tea.NewView(strings.Join(m.keys, " ")) }

func main() {
	in := strings.NewReader("a\x1b[A\x1b[1;5C\tZ\x01q")
	var out bytes.Buffer
	p := tea.NewProgram(model{}, tea.WithInput(in), tea.WithOutput(&out), tea.WithWindowSize(80, 24), tea.WithoutSignals())
	m, err := p.Run()
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
	r := m.(model)
	fmt.Println(r.keys, r.size, r.ticks <= 1, out.Len() > 0)
	k := tea.KeyPressMsg{Code: 'x', Mod: tea.ModCtrl}
	fmt.Println(k, k.Key().Code, tea.KeyReleaseMsg(k), tea.MouseClickMsg{X: 1, Y: 2, Button: tea.MouseLeft}, tea.MouseWheelMsg{X: 3, Y: 4, Button: tea.MouseWheelUp}.Mouse())
}
