package main

import (
	"fmt"

	"q5/lib"
	"q5/lib2"
)

func show(n string, d lib2.Decoder, direct string) { fmt.Println(n, d.Decode(), direct) }

func main() {
	t1 := lib.T1{P: &lib2.P{}}
	show("T1", &t1, t1.Decode())
	show("T1 value", t1, t1.Decode())
	t2 := lib.T2{U: &lib2.U{}}
	show("T2", &t2, t2.Decode())
	t3 := lib.T3{U: &lib2.U{}, Inner: &lib2.Inner{}}
	show("T3", &t3, t3.Decode())
	t4 := lib.T4{}
	show("T4", &t4, t4.Decode())
	t5 := lib.T5{}
	show("T5", &t5, t5.Decode())
	t6 := lib.T6{Decoder: lib2.U{}}
	show("T6", &t6, t6.Decode())
}
