package main

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/fatih/color"
)

func main() {
	fmt.Println(color.NoColor)
	color.NoColor = false
	var b bytes.Buffer
	c := color.New(color.FgHiYellow, color.Bold).Add(color.Underline)
	c.Fprintf(&b, "%d of %s", 2, "three")
	c.Fprintln(&b, " more")
	color.New(color.BgBlue).SetWriter(&b)
	b.WriteString("plain")
	color.New().UnsetWriter(&b)
	fmt.Printf("%q\n", b.String())
	red, sum := color.New(color.FgRed).SprintFunc(), color.New(color.FgGreen).SprintfFunc()
	fmt.Printf("%q %q %q\n", red("a", 1), sum("%03d", 7), color.CyanString("x%d", 1))
	fmt.Printf("%q\n", color.RGB(255, 128, 0).Sprint("orange"))
	fmt.Println(c.Equals(color.New(color.Underline, color.Bold, color.FgHiYellow)), c.Equals(color.New(color.Bold)))
	c.DisableColor()
	fmt.Println(c.Sprint("off"), strings.Contains(red("on"), "\x1b"))
}
