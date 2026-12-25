package main

import (
	"bytes"
	"fmt"
	"github.com/olekukonko/tablewriter"
)

func main() {
	var b bytes.Buffer
	t := tablewriter.NewTable(&b)
	t.Header("Name", "Qty")
	t.Append([]string{"apple", "3"})
	t.Append([]string{"banana", "12"})
	err := t.Render()
	fmt.Println("RESULT", err)
	fmt.Print(b.String())
}
