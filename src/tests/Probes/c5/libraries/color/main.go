package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
)

func main() {
	color.NoColor = false
	color.Cyan("Prints text in cyan.")
	color.Blue("Prints %s in blue.", "text")
	color.Red("We have red")
	c := color.New(color.FgCyan).Add(color.Underline)
	c.Println("Prints cyan text with an underline.")
	d := color.New(color.FgCyan, color.Bold)
	d.Printf("This prints bold cyan %s\n", "too!.")
	red := color.New(color.FgRed)
	whiteBackground := red.Add(color.BgWhite)
	whiteBackground.Println("Red text with white background.")
	color.New(color.FgBlue).Fprintln(os.Stdout, "blue color!")
	notice := color.New(color.Bold, color.FgGreen).PrintlnFunc()
	notice("Don't forget this...")
	info := color.New(color.FgWhite, color.BgGreen).SprintFunc()
	yellow := color.New(color.FgYellow).SprintfFunc()
	fmt.Printf("This %s rocks! %s %q\n", info("package"), yellow("%d%%", 5), color.HiMagentaString("x %v", []int{1}))
	color.Set(color.FgYellow)
	fmt.Println("Existing text will now be in yellow")
	color.Unset()
	color.RGB(255, 128, 0).AddBgRGB(0, 0, 0).Println("orange")
	var sb strings.Builder
	color.New(color.ReverseVideo).Fprint(&sb, "a", 1, 2, "b")
	fmt.Printf("%q\n", sb.String())
	c.DisableColor()
	c.Println("This is printed without any color")
	c.EnableColor()
	c.Println("This prints again cyan...")
	fmt.Println(c.Equals(color.New(color.Underline, color.FgCyan)), c.Equals(red))
	color.NoColor = true
	color.Green("plain")
}
