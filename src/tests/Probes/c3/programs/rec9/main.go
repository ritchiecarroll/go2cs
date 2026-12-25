package main

import (
	"fmt"
	"reflect"
)

type I interface{ M() }
type T1 struct{}

func (*T1) M() { fmt.Println("recovered", recover()) }

func run(name string, f func()) {
	defer func() { fmt.Println(name, "left", recover()) }()
	f()
}

func main() {
	run("iface", func() { var i I = &T1{}; defer i.M(); panic(1) })
	run("value", func() { t := &T1{}; defer t.M(); panic(2) })
	run("reflect1", func() { f := reflect.ValueOf(&T1{}).Method(0).Interface().(func()); defer f(); panic(3) })
	run("reflect2", func() { f := reflect.TypeOf(&T1{}).Method(0).Func.Interface().(func(*T1)); defer f(&T1{}); panic(4) })
	run("closure", func() { t := &T1{}; f := t.M; defer f(); panic(5) })
	run("expr", func() { defer (*T1).M(&T1{}); panic(6) })
}
