package main

import (
	"fmt"
	"os"

	"github.com/mattn/go-isatty"
)

func main() {
	f, err := os.CreateTemp("", "isatty")
	fmt.Println(err, isatty.IsTerminal(f.Fd()), isatty.IsCygwinTerminal(f.Fd()))
	f.Close()
	os.Remove(f.Name())
	r, w, err := os.Pipe()
	fmt.Println(err, isatty.IsTerminal(r.Fd()), isatty.IsTerminal(w.Fd()), isatty.IsCygwinTerminal(w.Fd()))
	r.Close()
	w.Close()
}
