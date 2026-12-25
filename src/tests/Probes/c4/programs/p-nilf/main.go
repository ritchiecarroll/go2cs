package main

import (
	"fmt"
	"reflect"
)

type Plain interface {
	Decode() string
	Take() int
}
type V struct{}

func (V) Decode() string { return "V" }
func (V) Take() int      { return 1 }

type wrap struct{ Plain }

func (wrap) Take() int { return 90 }

type middle struct{ wrap }

func try(name string, f func()) {
	defer func() { fmt.Println(name, recover()) }()
	f()
}

func main() {
	var none *middle
	var w *wrap
	try("direct", func() { none.Decode() })
	try("iface", func() { var p Plain = none; p.Decode() })
	try("assert", func() { any(none).(Plain).Decode() })
	try("reflect", func() { reflect.ValueOf(none).MethodByName("Decode").Call(nil) })
	try("reflect wrap", func() { reflect.ValueOf(w).MethodByName("Decode").Call(nil) })
	try("iface wrap", func() { var p Plain = w; p.Decode() })
	try("empty", func() { fmt.Println((&middle{}).Decode()) })
}
