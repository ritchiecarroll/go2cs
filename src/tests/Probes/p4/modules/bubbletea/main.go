package main

import (
	"fmt"
	"io"
	tea "github.com/charmbracelet/bubbletea"
)

type model struct{ n int }

type tick struct{}

func next() tea.Msg { return tick{} }

func (m model) Init() tea.Cmd { return next }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(tick); ok {
		m.n++
		if m.n == 3 {
			return m, tea.Quit
		}
		return m, next
	}
	return m, nil
}

func (m model) View() string { return fmt.Sprint("n=", m.n) }

func main() {
	p := tea.NewProgram(model{}, tea.WithInput(nil), tea.WithOutput(io.Discard))
	final, err := p.Run()
	fmt.Println("RESULT", final.View(), err)
}
