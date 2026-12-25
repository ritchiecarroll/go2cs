package main

import (
	"fmt"
	"io"
	"strings"
)

type D B
type B struct {
	io.Reader
	*D
	N int
}

func main() {
	s, _ := io.ReadAll(B{strings.NewReader("own"), &D{Reader: strings.NewReader("deep")}, 1})
	fmt.Println(string(s))
}
