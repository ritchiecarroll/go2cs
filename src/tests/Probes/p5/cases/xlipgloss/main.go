package main

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

func main() { fmt.Println(lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1).Render("hello world")) }
