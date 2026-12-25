package main

import (
	"fmt"
	"io"
	"strings"
)

type Reader struct {
	io.Reader
	N int
}
type Doc struct{ *Reader }

func main() {
	d := Doc{&Reader{strings.NewReader("abc"), 1}}
	n, err := d.Read(make([]byte, 2))
	fmt.Println(n, err)
	b, err := io.ReadAll(d)
	fmt.Println(string(b), err)
}
