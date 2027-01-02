package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

type screen struct {
	io.Reader
	io.Writer
}

func main() {
	f, err := os.CreateTemp("", "term")
	fmt.Println(err, term.IsTerminal(int(f.Fd())))
	_, err = term.MakeRaw(int(f.Fd()))
	fmt.Println(err != nil)
	_, _, err = term.GetSize(int(f.Fd()))
	fmt.Println(err != nil)
	f.Close()
	os.Remove(f.Name())

	var out bytes.Buffer
	t := term.NewTerminal(screen{strings.NewReader("hello\rwor\x7fld\r\x1b[A\r"), &out}, "> ")
	t.AutoCompleteCallback = func(line string, pos int, key rune) (string, int, bool) { return "", 0, false }
	for range 3 {
		line, err := t.ReadLine()
		fmt.Printf("%q %v\n", line, err)
	}
	fmt.Println(strings.Count(out.String(), "> "), t.Escape.Red[0] == 27)
	t.SetPrompt("$ ")
	fmt.Println(t.SetSize(20, 5))
	_, err = t.Write([]byte("text\n"))
	fmt.Println(err, strings.HasSuffix(out.String(), "text\r\n"))
}
