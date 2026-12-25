package main

import (
	"fmt"

	"fb1/a"
	"fb1/b"
)

func main() {
	fmt.Println("iface", b.IsIface(a.Iface()), a.IsIface(a.Iface()))
	fmt.Println("nil iface", b.IsIface(a.IfaceNil()))
	fmt.Println("nil ptr", b.IsPtr(a.Ptr()), a.IsPtr(a.Ptr()))
	fmt.Println("nil ptr unexported", b.IsLow(a.Low()), a.IsLow(a.Low()))
	v, ok := a.Ptr().(struct {
		P *struct{ N int }
		X int
	})
	fmt.Println(v.P == nil, v.X, ok)
}
