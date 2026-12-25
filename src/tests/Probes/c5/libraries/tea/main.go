package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

type model struct {
	choices  []string
	cursor   int
	selected map[int]struct{}
	log      []string
	ticks    int
}

type tick int

func (m model) Init() tea.Cmd {
	return tea.Sequence(func() tea.Msg { return tick(1) }, func() tea.Msg { return tick(2) })
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tick:
		m.ticks += int(msg)
	case tea.WindowSizeMsg:
		m.log = append(m.log, fmt.Sprint("size ", msg.Width, msg.Height))
	case tea.KeyMsg:
		m.log = append(m.log, msg.String())
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case "enter", " ":
			if _, ok := m.selected[m.cursor]; ok {
				delete(m.selected, m.cursor)
			} else {
				m.selected[m.cursor] = struct{}{}
			}
		}
	}
	return m, nil
}

func (m model) View() string {
	s := "What should we buy at the market?\n\n"
	for i, choice := range m.choices {
		cursor, checked := " ", " "
		if m.cursor == i {
			cursor = ">"
		}
		if _, ok := m.selected[i]; ok {
			checked = "x"
		}
		s += fmt.Sprintf("%s [%s] %s\n", cursor, checked, choice)
	}
	return s + "\nPress q to quit.\n"
}

type item struct{ t, d string }

func (i item) Title() string       { return i.t }
func (i item) Description() string { return i.d }
func (i item) FilterValue() string { return i.t }

type slow struct{ keys []string }

func (s *slow) Read(p []byte) (int, error) {
	time.Sleep(60 * time.Millisecond)
	if len(s.keys) == 0 {
		time.Sleep(time.Second)
		return 0, io.EOF
	}
	n := copy(p, s.keys[0])
	s.keys = s.keys[1:]
	return n, nil
}

func key(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func main() {
	os.Setenv("TERM", "xterm-256color")
	lipgloss.SetColorProfile(termenv.TrueColor)
	lipgloss.SetHasDarkBackground(true)
	var out bytes.Buffer
	p := tea.NewProgram(model{choices: []string{"Buy carrots", "Buy celery", "Buy kohlrabi"}, selected: map[int]struct{}{}}, tea.WithInput(&slow{[]string{"j", "\x1b[B", " ", "k", "\r", "é", "\x1b[1;5C", "q"}}), tea.WithOutput(&out), tea.WithoutSignals())
	m, err := p.Run()
	fm := m.(model)
	fmt.Println(err, fm.cursor, fm.selected, fm.log, fm.ticks)
	fmt.Println(fm.View())
	fmt.Println(strings.Contains(out.String(), "> [x] Buy celery"), regexp.MustCompile(`\x1b\[\?25l`).MatchString(out.String()))
	ti := textinput.New()
	ti.Placeholder = "Pikachu"
	ti.CharLimit = 5
	fmt.Printf("%q\n", ti.View())
	ti.Focus()
	ti, _ = ti.Update(key("héllo wörld"))
	ti, _ = ti.Update(tea.KeyMsg{Type: tea.KeyLeft})
	ti, _ = ti.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	fmt.Printf("%q %q %d\n", ti.Value(), ti.View(), ti.Position())
	ta := textarea.New()
	ta.SetWidth(20)
	ta.SetHeight(3)
	ta.Focus()
	ta.SetValue("a long line that wraps around\nsecond")
	fmt.Printf("%q %d %d\n", ta.View(), ta.Line(), ta.LineCount())
	pr := progress.New(progress.WithDefaultGradient(), progress.WithWidth(20))
	fmt.Printf("%q\n", pr.ViewAs(0.45))
	tb := table.New(table.WithColumns([]table.Column{{Title: "Rank", Width: 4}, {Title: "City", Width: 10}}), table.WithRows([]table.Row{{"1", "Tokyo"}, {"2", "Delhi, a very long name"}}), table.WithFocused(true), table.WithHeight(3))
	tb, _ = tb.Update(tea.KeyMsg{Type: tea.KeyDown})
	fmt.Printf("%q %v\n", tb.View(), tb.SelectedRow())
	vp := viewport.New(10, 2)
	vp.SetContent("one\ntwo\nthree\nfour")
	vp.ScrollDown(1)
	fmt.Printf("%q %v\n", vp.View(), vp.ScrollPercent())
	l := list.New([]list.Item{item{"Raspberry Pi’s", "I have ’em"}, item{"Nutella", "good"}, item{"Bitter melon", "cools"}}, list.NewDefaultDelegate(), 40, 14)
	l.Title = "Fave"
	l, _ = l.Update(tea.KeyMsg{Type: tea.KeyDown})
	fmt.Printf("%q %d\n", l.View(), l.Index())
	l.SetFilterText("nut")
	fmt.Println(len(l.VisibleItems()), l.SelectedItem())
	r, err := glamour.NewTermRenderer(glamour.WithStandardStyle("dark"), glamour.WithWordWrap(40), glamour.WithColorProfile(termenv.TrueColor))
	s, err2 := r.Render("# Hi\n\nA *para* with `code` and [link](http://x.y) that is wrapped.\n\n- a\n- b\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n```go\nfunc f() {}\n```\n")
	fmt.Printf("%v %v %q\n", err, err2, s)
}
