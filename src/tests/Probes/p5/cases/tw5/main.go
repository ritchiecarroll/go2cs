package main

import (
	"os"

	"github.com/olekukonko/tablewriter"
)

func main() {
	t := tablewriter.NewWriter(os.Stdout)
	t.SetHeader([]string{"Name", "Sign", "Rating"})
	t.Append([]string{"A", "The Good", "500"})
	t.Append([]string{"B", "The Very very Bad Man", "288"})
	t.SetFooter([]string{"", "Total", "788"})
	t.Render()
}
