package main

import (
	"bytes"
	"fmt"
	"os"

	"github.com/mattn/go-colorable"
)

func main() {
	var b bytes.Buffer
	n, err := colorable.NewNonColorable(&b).Write([]byte("\x1b[31mred\x1b[0m and \x1b[1;32mgreen\x1b[0m\n"))
	fmt.Printf("%d %v %q\n", n, err, b.String())
	w := colorable.NewColorable(os.Stdout)
	fmt.Fprintln(w, "to a file it stays as it is")
	var on bool
	colorable.EnableColorsStdout(&on)()
	fmt.Println(colorable.NewColorableStdout() != nil, colorable.NewColorableStderr() != nil)
}
