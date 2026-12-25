package main

import (
	"fmt"

	"example.com/probe/lib"
)

type T1 struct{ lib.C }

func (T1) mark() string { return "own" }

type T2 struct{ lib.E }

func (T2) hit() { lib.Log += "own;" }

type T3 struct{ lib.E }

func (*T3) hit() { lib.Log += "own;" }

type T4 struct{ lib.C }

func (*T4) mark() string { return "own" }

type T5 struct{ T2 }
type T6 struct{ T1 }

type T7 struct{ lib.C }

func (T7) mark(int) int { return 1 }

func main() {
	v := lib.V{}
	for i, x := range []any{T1{v}, &T1{v}, T2{v}, &T2{v}, T3{v}, &T3{v}, T4{v}, &T4{v}, T5{T2{v}}, &T5{T2{v}}, T6{T1{v}}, &T6{T1{v}}, T7{v}, &T7{v}} {
		fmt.Println(i, lib.Ask(x))
	}
	fmt.Println(lib.AskC(T1{v}), lib.AskC(&T1{v}), lib.AskC(T4{v}), lib.AskC(&T4{v}), lib.AskC(T6{T1{v}}), lib.AskC(T7{v}))
	fmt.Println(lib.AskE(T2{v}), lib.AskE(&T2{v}), lib.AskE(T3{v}), lib.AskE(&T3{v}), lib.AskE(T5{T2{v}}))
}
