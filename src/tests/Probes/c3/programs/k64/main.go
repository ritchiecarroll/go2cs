package main

import (
	"errors"
	"fmt"
	"io"
	"k64/p"
	"runtime"
)

type X struct{}
type L interface{ Foo() }

func try(n string, f func()) {
	defer func() {
		v := recover()
		e, ok := v.(error)
		_, rt := v.(runtime.Error)
		var ta *runtime.TypeAssertionError
		fmt.Println(n, ok, rt, ok && errors.As(e, &ta), v)
	}()
	f()
}

func conv[T any](x any) T { return x.(T) }

func main() {
	var i any = X{}
	try("local iface", func() { _ = i.(L) })
	try("other iface", func() { _ = i.(p.I1) })
	try("unexported", func() { _ = i.(p.I2) })
	try("stdlib", func() { _ = i.(io.Reader) })
	try("concrete", func() { _ = i.(int) })
	try("stmt use", func() { fmt.Println(i.(string)) })
	try("nil", func() { var n any; _ = n.(L) })
	try("nil concrete", func() { var n any; _ = n.(int) })
	try("iface src", func() { var r error = io.EOF; _ = r.(L) })
	try("generic", func() { conv[L](i) })
	try("generic concrete", func() { conv[int](i) })
}
