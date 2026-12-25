package main

import (
	"fmt"

	"q4/lib"
)

type L1 struct {
	lib.Inner
	*lib.P
}

func show(n string, d lib.Decoder, direct string) { fmt.Println(n, d.Decode(), direct) }

func main() {
	t1 := lib.T1{P: &lib.P{}}
	show("T1", &t1, t1.Decode())
	show("T1 value", t1, t1.Decode())
	t2 := lib.T2{Q: &lib.Q{}}
	show("T2", &t2, t2.Decode())
	t3 := lib.T3{U: &lib.U{}}
	show("T3", &t3, t3.Decode())
	t4 := lib.T4{Inner: &lib.Inner{}, U: &lib.U{}}
	show("T4", &t4, t4.Decode())
	t5 := lib.T5{}
	show("T5", &t5, t5.Decode())
	t6 := lib.T6{}
	show("T6", &t6, t6.Decode())
	t7 := lib.T7{Decoder: lib.U{}}
	show("T7", &t7, t7.Decode())
	t8 := lib.T8{Q: &lib.Q{}}
	show("T8", &t8, t8.Decode())
	t9 := lib.T9{Decoder: &lib.Q{}}
	show("T9", &t9, t9.Decode())
	t10 := lib.T10{U: &lib.U{}}
	show("T10", &t10, t10.Decode())
	t11 := lib.T11{TieIn: &lib.TieIn{}, U: &lib.U{}}
	show("T11", &t11, t11.Decode())
	t12 := lib.T12{}
	show("T12", &t12, t12.Decode())
	t13 := lib.T13{P: &lib.P{}}
	show("T13", &t13, t13.Decode())
	l1 := L1{P: &lib.P{}}
	show("L1", &l1, l1.Decode())
}
