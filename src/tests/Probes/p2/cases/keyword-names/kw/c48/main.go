package main

import "fmt"

type T1 struct {
	name string
}

func (t T1) lock()          {}
func (t T1) event()         {}
func (t T1) String() string { return "" }
func (t T1) Error() string  { return "" }

type T2 struct {
	name string
}

func (t T2) lock()          {}
func (t T2) event()         {}
func (t T2) String() string { return "" }
func (t T2) Error() string  { return "" }

type I interface {
	lock()
}

type V interface {
	I
	fmt.Stringer
	event()
	error
}

func main() {
	m := make(map[I]int)
	var i1 I = T1{"foo"}
	var i2 I = T2{"bar"}
	m[i1] = 1
	m[i2] = 2
	fmt.Println(m)

	n := make(map[V]int)
	var v1 V = T1{"foo"}
	var v2 V = T2{"bar"}
	v1.event()
	v2.lock()
	fmt.Print(v1.String())
	fmt.Print(v2.Error())
	n[v1] = 3
	n[v2] = 4
	fmt.Println(n)
}
