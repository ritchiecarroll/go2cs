package main

import (
	"fmt"
	"sb22/lib2"
	"sb22/lib3"
)

func ptr[T any](v T) *T { return &v }

func show(n string, v any) {
	fmt.Println(n, lib2.Show(v), lib3.Ask(v))
	if a, ok := v.(lib2.A); ok {
		fmt.Println(n, "main", a.Dec())
	}
	fmt.Println(n, lib2.Show(v))
}

type T0 struct {
	*lib2.T1
	x0 int
}

func (r *T0) Dec() string { return "ownd0" }

type T1 struct {
	*lib2.T1
	lib2.B
	x1 int
}

type T2 struct {
	lib2.V1
	x2 int
}

type T3 struct {
	*lib3.MidP
	lib3.Wrap
}

type T4 struct {
	lib2.Hold
}

type T5 struct {
	lib2.Gen[int]
	lib2.Hold
}

type T6 struct {
	*lib2.Gen[int]
	T0
}

type T7 struct {
	*lib2.V1
	*lib2.HoldP
}

type T8 struct {
	*lib2.P1
	lib2.Str
}

func (r T8) mark() {}

type T9 T6

func (r T9) Dec() string { return "ownd9" }

type T10 struct {
	lib2.P1
	T1
	lib2.F
}

type T11 struct {
	T6
	x11 int
}

type T12 struct {
	lib2.Hold
}

func (r *T12) Dec() string { return "ownd12" }

type T13 struct {
	*lib2.P1
}

type T14 struct {
	*lib2.Hold
}

type T15 struct {
	T5
	*lib2.P1
	*T8
}

type T16 struct {
	*lib2.Both
}

type T17 struct {
	*lib3.MidP
	*T6
	*lib2.BothP
	x17 int
}

type T18 struct {
	*T13
}

func (r T18) mark() {}

type T19 struct {
	*T13
	T18
}

type T20 struct {
	*T10
}

type T21 struct {
	T10
}

type T22 struct {
	lib2.P1
	x22 int
}

type T23 struct {
	*T16
}

func (r T23) seal() string { return "own23" }

type T24 struct {
	lib2.T1
	x24 int
}

type T25 struct {
	T17
	T22
}

type T26 struct {
	T20
	*T21
	x26 int
}

type T27 struct {
	*lib2.T1
}

func (r *T27) Dec() string { return "ownd27" }

type T28 struct {
	*lib3.S3
	lib3.Wrap
}

type T29 struct {
	lib2.BothP
	*lib2.HoldP
}

type T30 T7

type T31 struct {

}

type T32 struct {
	T24
	lib2.Gen[int]
	lib2.P1
}

type T33 struct {
	*lib2.M1
}

func (r *T33) seal() string { return "own33" }

type T34 struct {
	*T28
	x34 int
}

type T35 struct {
	T34
}

func (r *T35) Dec() string { return "ownd35" }

type T36 struct {
	T27
	*lib2.Gen[int]
}

func (r *T36) mark() {}

type T37 struct {
	lib2.P1
	lib2.Both
}

type T38 struct {
	lib3.S3
	lib2.B
	x38 int
}

type T39 struct {
	lib2.Str
}

func main() {
	show("T0", T0{T1: ptr(lib2.T1{})})
	show("*T0", ptr(T0{T1: ptr(lib2.T1{})}))
	show("T1", T1{T1: ptr(lib2.T1{}), B: lib2.M1{}})
	show("*T1", ptr(T1{T1: ptr(lib2.T1{}), B: lib2.M1{}}))
	show("T2", T2{V1: lib2.V1{N: "v"}})
	show("*T2", ptr(T2{V1: lib2.V1{N: "v"}}))
	show("T3", T3{MidP: ptr(lib3.MidP{P1: &lib2.P1{}}), Wrap: lib3.Wrap{}})
	show("*T3", ptr(T3{MidP: ptr(lib3.MidP{P1: &lib2.P1{}}), Wrap: lib3.Wrap{}}))
	show("T4", T4{Hold: lib2.Hold{}})
	show("*T4", ptr(T4{Hold: lib2.Hold{}}))
	show("T5", T5{Gen: lib2.Gen[int]{}, Hold: lib2.Hold{}})
	show("*T5", ptr(T5{Gen: lib2.Gen[int]{}, Hold: lib2.Hold{}}))
	show("T6", T6{Gen: ptr(lib2.Gen[int]{}), T0: T0{T1: ptr(lib2.T1{})}})
	show("*T6", ptr(T6{Gen: ptr(lib2.Gen[int]{}), T0: T0{T1: ptr(lib2.T1{})}}))
	show("T7", T7{V1: ptr(lib2.V1{N: "v"}), HoldP: ptr(lib2.HoldP{})})
	show("*T7", ptr(T7{V1: ptr(lib2.V1{N: "v"}), HoldP: ptr(lib2.HoldP{})}))
	show("T8", T8{P1: ptr(lib2.P1{}), Str: lib2.Str("q")})
	show("*T8", ptr(T8{P1: ptr(lib2.P1{}), Str: lib2.Str("q")}))
	show("T9", T9(T6{Gen: ptr(lib2.Gen[int]{}), T0: T0{T1: ptr(lib2.T1{})}}))
	show("*T9", ptr(T9(T6{Gen: ptr(lib2.Gen[int]{}), T0: T0{T1: ptr(lib2.T1{})}})))
	show("T10", T10{P1: lib2.P1{}, T1: T1{T1: ptr(lib2.T1{}), B: lib2.M1{}}, F: lib2.T1{Z: 5}})
	show("*T10", ptr(T10{P1: lib2.P1{}, T1: T1{T1: ptr(lib2.T1{}), B: lib2.M1{}}, F: lib2.T1{Z: 5}}))
	show("T11", T11{T6: T6{Gen: ptr(lib2.Gen[int]{}), T0: T0{T1: ptr(lib2.T1{})}}})
	show("*T11", ptr(T11{T6: T6{Gen: ptr(lib2.Gen[int]{}), T0: T0{T1: ptr(lib2.T1{})}}}))
	show("T12", T12{Hold: lib2.Hold{}})
	show("*T12", ptr(T12{Hold: lib2.Hold{}}))
	show("T13", T13{P1: ptr(lib2.P1{})})
	show("*T13", ptr(T13{P1: ptr(lib2.P1{})}))
	show("T14", T14{Hold: ptr(lib2.Hold{})})
	show("*T14", ptr(T14{Hold: ptr(lib2.Hold{})}))
	show("T15", T15{T5: T5{Gen: lib2.Gen[int]{}, Hold: lib2.Hold{}}, P1: ptr(lib2.P1{}), T8: ptr(T8{P1: ptr(lib2.P1{}), Str: lib2.Str("q")})})
	show("*T15", ptr(T15{T5: T5{Gen: lib2.Gen[int]{}, Hold: lib2.Hold{}}, P1: ptr(lib2.P1{}), T8: ptr(T8{P1: ptr(lib2.P1{}), Str: lib2.Str("q")})}))
	show("T16", T16{Both: ptr(lib2.Both{})})
	show("*T16", ptr(T16{Both: ptr(lib2.Both{})}))
	show("T17", T17{MidP: ptr(lib3.MidP{P1: &lib2.P1{}}), T6: ptr(T6{Gen: ptr(lib2.Gen[int]{}), T0: T0{T1: ptr(lib2.T1{})}}), BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}})})
	show("*T17", ptr(T17{MidP: ptr(lib3.MidP{P1: &lib2.P1{}}), T6: ptr(T6{Gen: ptr(lib2.Gen[int]{}), T0: T0{T1: ptr(lib2.T1{})}}), BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}})}))
	show("T18", T18{T13: ptr(T13{P1: ptr(lib2.P1{})})})
	show("*T18", ptr(T18{T13: ptr(T13{P1: ptr(lib2.P1{})})}))
	show("T19", T19{T13: ptr(T13{P1: ptr(lib2.P1{})}), T18: T18{T13: ptr(T13{P1: ptr(lib2.P1{})})}})
	show("*T19", ptr(T19{T13: ptr(T13{P1: ptr(lib2.P1{})}), T18: T18{T13: ptr(T13{P1: ptr(lib2.P1{})})}}))
	show("T20", T20{T10: ptr(T10{P1: lib2.P1{}, T1: T1{T1: ptr(lib2.T1{}), B: lib2.M1{}}, F: lib2.T1{Z: 5}})})
	show("*T20", ptr(T20{T10: ptr(T10{P1: lib2.P1{}, T1: T1{T1: ptr(lib2.T1{}), B: lib2.M1{}}, F: lib2.T1{Z: 5}})}))
	show("T21", T21{T10: T10{P1: lib2.P1{}, T1: T1{T1: ptr(lib2.T1{}), B: lib2.M1{}}, F: lib2.T1{Z: 5}}})
	show("*T21", ptr(T21{T10: T10{P1: lib2.P1{}, T1: T1{T1: ptr(lib2.T1{}), B: lib2.M1{}}, F: lib2.T1{Z: 5}}}))
	show("T22", T22{P1: lib2.P1{}})
	show("*T22", ptr(T22{P1: lib2.P1{}}))
	show("T23", T23{T16: ptr(T16{Both: ptr(lib2.Both{})})})
	show("*T23", ptr(T23{T16: ptr(T16{Both: ptr(lib2.Both{})})}))
	show("T24", T24{T1: lib2.T1{}})
	show("*T24", ptr(T24{T1: lib2.T1{}}))
	show("T25", T25{T17: T17{MidP: ptr(lib3.MidP{P1: &lib2.P1{}}), T6: ptr(T6{Gen: ptr(lib2.Gen[int]{}), T0: T0{T1: ptr(lib2.T1{})}}), BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}})}, T22: T22{P1: lib2.P1{}}})
	show("*T25", ptr(T25{T17: T17{MidP: ptr(lib3.MidP{P1: &lib2.P1{}}), T6: ptr(T6{Gen: ptr(lib2.Gen[int]{}), T0: T0{T1: ptr(lib2.T1{})}}), BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}})}, T22: T22{P1: lib2.P1{}}}))
	show("T26", T26{T20: T20{T10: ptr(T10{P1: lib2.P1{}, T1: T1{T1: ptr(lib2.T1{}), B: lib2.M1{}}, F: lib2.T1{Z: 5}})}, T21: ptr(T21{T10: T10{P1: lib2.P1{}, T1: T1{T1: ptr(lib2.T1{}), B: lib2.M1{}}, F: lib2.T1{Z: 5}}})})
	show("*T26", ptr(T26{T20: T20{T10: ptr(T10{P1: lib2.P1{}, T1: T1{T1: ptr(lib2.T1{}), B: lib2.M1{}}, F: lib2.T1{Z: 5}})}, T21: ptr(T21{T10: T10{P1: lib2.P1{}, T1: T1{T1: ptr(lib2.T1{}), B: lib2.M1{}}, F: lib2.T1{Z: 5}}})}))
	show("T27", T27{T1: ptr(lib2.T1{})})
	show("*T27", ptr(T27{T1: ptr(lib2.T1{})}))
	show("T28", T28{S3: ptr(lib3.S3{}), Wrap: lib3.Wrap{}})
	show("*T28", ptr(T28{S3: ptr(lib3.S3{}), Wrap: lib3.Wrap{}}))
	show("T29", T29{BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}, HoldP: ptr(lib2.HoldP{})})
	show("*T29", ptr(T29{BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}, HoldP: ptr(lib2.HoldP{})}))
	show("T30", T30(T7{V1: ptr(lib2.V1{N: "v"}), HoldP: ptr(lib2.HoldP{})}))
	show("*T30", ptr(T30(T7{V1: ptr(lib2.V1{N: "v"}), HoldP: ptr(lib2.HoldP{})})))
	show("T31", T31{})
	show("*T31", ptr(T31{}))
	show("T32", T32{T24: T24{T1: lib2.T1{}}, Gen: lib2.Gen[int]{}, P1: lib2.P1{}})
	show("*T32", ptr(T32{T24: T24{T1: lib2.T1{}}, Gen: lib2.Gen[int]{}, P1: lib2.P1{}}))
	show("T33", T33{M1: ptr(lib2.M1{})})
	show("*T33", ptr(T33{M1: ptr(lib2.M1{})}))
	show("T34", T34{T28: ptr(T28{S3: ptr(lib3.S3{}), Wrap: lib3.Wrap{}})})
	show("*T34", ptr(T34{T28: ptr(T28{S3: ptr(lib3.S3{}), Wrap: lib3.Wrap{}})}))
	show("T35", T35{T34: T34{T28: ptr(T28{S3: ptr(lib3.S3{}), Wrap: lib3.Wrap{}})}})
	show("*T35", ptr(T35{T34: T34{T28: ptr(T28{S3: ptr(lib3.S3{}), Wrap: lib3.Wrap{}})}}))
	show("T36", T36{T27: T27{T1: ptr(lib2.T1{})}, Gen: ptr(lib2.Gen[int]{})})
	show("*T36", ptr(T36{T27: T27{T1: ptr(lib2.T1{})}, Gen: ptr(lib2.Gen[int]{})}))
	show("T37", T37{P1: lib2.P1{}, Both: lib2.Both{}})
	show("*T37", ptr(T37{P1: lib2.P1{}, Both: lib2.Both{}}))
	show("T38", T38{S3: lib3.S3{}, B: lib2.M1{}})
	show("*T38", ptr(T38{S3: lib3.S3{}, B: lib2.M1{}}))
	show("T39", T39{Str: lib2.Str("q")})
	show("*T39", ptr(T39{Str: lib2.Str("q")}))
}
