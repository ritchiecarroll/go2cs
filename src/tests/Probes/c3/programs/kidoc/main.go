package main

import (
	"bytes"
	"fmt"
	"io"
	"time"
)

type rwc struct{ *bytes.Buffer }

func (rwc) Close() error { return nil }

func show[T interface{ String() string }](x T) string { return fmt.Sprintf("%T %s", x, x.String()) }

func write[T io.ReadWriter](x T) string {
	fmt.Fprint(x, "some text")
	b, err := io.ReadAll(x)
	return fmt.Sprintf("%T %s %v", x, b, err)
}
func same[T interface {
	comparable
	String() string
}](a, b T) bool {
	return a == b && a.String() == b.String()
}

func main() {
	var st fmt.Stringer = time.Second
	var c io.ReadWriteCloser = rwc{&bytes.Buffer{}}
	fmt.Println(show(st), write(c), show(time.Minute))
	fmt.Println(c.Close(), same(st, st), same[fmt.Stringer](st, time.Minute))
}
