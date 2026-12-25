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

type Doc struct{ Reader }

func main() {
	d := Doc{Reader{strings.NewReader("abc"), 1}}
	b := make([]byte, 2)
	n, err := d.Read(b)
	fmt.Println(n, err, string(b))
	_, ok := any(d).(io.Reader)
	fmt.Println(ok)
}
