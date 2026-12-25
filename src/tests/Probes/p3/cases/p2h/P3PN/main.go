package main

import (
	"bytes"
	"fmt"
	"io"
)

type small int

func (s small) String() string { return fmt.Sprint("small", int(s)) }

type nopCloser struct{ *bytes.Buffer }

func (nopCloser) Close() error { return nil }

func show[T interface{ String() string }](x T) string { return "show:" + x.String() }

func show2[T fmt.Stringer](x T) string { return "show2:" + x.String() }

func write[T io.ReadWriter](w T, s string) int {
	n, _ := w.Write([]byte(s))
	return n
}

func main() {
	var st fmt.Stringer = small(1)
	var c io.ReadWriteCloser = nopCloser{&bytes.Buffer{}}
	fmt.Println(show2(st), show(interface{ String() string }(st)), show(small(2)))
	fmt.Println(write(io.ReadWriter(c), "abc"), write(&bytes.Buffer{}, "ab"))
}
