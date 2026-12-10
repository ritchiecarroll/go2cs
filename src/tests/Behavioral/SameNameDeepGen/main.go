package main

import (
	"fmt"
	"reflect"

	"SameNameDeepGen/lib"
	"SameNameDeepGen/shapes"
)

func main() {
	p := lib.NewPacketConn(shapes.NewPacketConn("127.0.0.1:1"))
	var pv shapes.PacketConn = *p
	var pp shapes.PacketConn = p
	fmt.Println("deep same-name:", pv.LocalAddr(), pp.Network(), p.PacketConn.LocalAddr(), p.LocalAddr(), p.Network())
	fmt.Println("deep same-name methods:", reflect.TypeOf(p).NumMethod(), reflect.TypeOf(*p).NumMethod())

	w := lib.NewWrapper(shapes.NewAddrer("w"))
	var wi shapes.Addrer = w
	fmt.Println("deep:", w.LocalAddr(), w.Name(), lib.LocalOf(w), wi.Name())
	fmt.Println("deep methods:", reflect.TypeOf(w).NumMethod(), reflect.TypeOf(*w).NumMethod())

	d := lib.NewDual(shapes.NewAddrer("d"))
	var dv shapes.Addrer = *d
	var dp shapes.Addrer = d
	fmt.Println("dual:", d.LocalAddr(), d.Name(), dv.LocalAddr(), dp.Name(), lib.AsAddrer(d).Name())
	fmt.Println("dual methods:", reflect.TypeOf(d).NumMethod(), reflect.TypeOf(*d).NumMethod())

	s := &lib.Shallow{Addrer: shapes.NewAddrer("s")}
	fmt.Println("shallow:", s.LocalAddr(), s.Name())
}
