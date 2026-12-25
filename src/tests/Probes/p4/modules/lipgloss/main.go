package main

import (
	"fmt"
	"github.com/charmbracelet/lipgloss"
)

func main() {
	s := lipgloss.NewStyle().Width(14).Padding(0, 1).Border(lipgloss.RoundedBorder()).Align(lipgloss.Center)
	out := s.Render("hello wide world")
	fmt.Println("RESULT", lipgloss.Width(out), lipgloss.Height(out))
	for _, line := range []rune(out) {
		fmt.Print(string(line))
	}
	fmt.Println()
	j := lipgloss.JoinHorizontal(lipgloss.Top, "a\nbb", " | ", "ccc")
	fmt.Printf("RESULT %q\n", j)
}
