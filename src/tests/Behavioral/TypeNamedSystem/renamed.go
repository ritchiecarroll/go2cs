package main

import (
	"fmt"
	"unsafe"
)

// Main is renamed in package main, and a field of its name is not.
type Main interface{ Hello() string }

type hello struct{ s string }

func (h hello) Hello() string { return "hello " + h.s }

type embeds struct {
	n int32
	Main
}

type offsets struct {
	n    int32
	Main int64
}

func renamed() {
	e := embeds{1, hello{"e"}}
	p := &e
	fmt.Println(e.Hello(), p.Hello(), p.Main.Hello(), e)
	o := offsets{1, 2}
	fmt.Println(unsafe.Offsetof(o.Main), *(*int64)(unsafe.Add(unsafe.Pointer(&o), unsafe.Offsetof(o.Main))), unsafe.Offsetof(e.Main))
}
