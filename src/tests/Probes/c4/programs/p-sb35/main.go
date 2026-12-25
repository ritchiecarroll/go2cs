package main

import (
	"fmt"
	"sb35/lib2"
	"sb35/lib3"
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
	lib2.Hold
	lib3.S3
}

func (r T0) mark() {}

type T1 struct {
	lib3.MidP
}

type T2 T0

func (r *T2) seal() string { return "own2" }

type T3 struct {
	lib3.MidP
	lib2.A
}

func (r *T3) seal() string { return "own3" }

type T4 struct {
	T1
	lib2.A
}

type T5 struct {
	T1
	*lib3.Wrap
}

type T6 struct {
	lib3.MidP
	lib2.F
}

func (r *T6) Dec() string { return "ownd6" }

type T7 struct {
	T4
}

func (r T7) Dec() string { return "ownd7" }

type T8 T2

func (r *T8) seal() string { return "own8" }

type T9 struct {
	T7
	x9 int
}

type T10 struct {
	lib3.Wrap
}

type T11 struct {
	lib3.Mid
	*T7
	x11 int
}

type T12 struct {
	T11
	T0
	T6
}

type T13 struct {
	lib2.Both
	x13 int
}

type T14 struct {
	T5
	lib2.Hold
	x14 int
}

type T15 struct {
	*T5
	T12
	T3
	x15 int
}

type T16 struct {
	T7
	lib3.Wrap
	*lib2.HoldP
}

type T17 struct {
	T10
}

type T18 struct {
	lib2.P1
	lib2.F
}

type T19 struct {
	*T12
	lib2.P1
}

func (r T19) seal() string { return "own19" }

type T20 struct {
	lib2.T1
	lib3.MidP
	lib2.B
}

func (r *T20) Dec() string { return "ownd20" }

type T21 struct {
	*lib2.P1
	lib3.MidP
}

type T22 T3

type T23 T22

func (r *T23) mark() {}

type T24 struct {
	lib3.Mid
	lib2.M1
}

type T25 struct {
	T13
	lib2.F
}

type T26 struct {
	*T16
	*lib2.Gen[int]
	lib2.A
	x26 int
}

func (r T26) mark() {}

type T27 T9

type T28 struct {
	T18
}

type T29 struct {
	*lib3.S3
	T21
	x29 int
}

type T30 struct {
	*lib2.T1
	*lib2.HoldP
	lib2.F
}

func (r T30) Dec() string { return "ownd30" }

type T31 struct {
	T20
}

type T32 struct {
	T20
}

func (r T32) Dec() string { return "ownd32" }

type T33 struct {
	lib3.Mid
	x33 int
}

type T34 struct {
	*T26
	x34 int
}

func (r T34) mark() {}

type T35 struct {
	lib2.Str
}

type T36 struct {
	T24
}

type T37 struct {
	T30
	x37 int
}

type T38 T35

type T39 struct {
	*T32
	lib3.MidP
	x39 int
}

type T40 struct {
	lib2.V1
}

type T41 struct {
	T37
	T36
	x41 int
}

type T42 struct {
	T34
	T30
	x42 int
}

type T43 struct {
	lib3.Wrap
	lib2.F
}

type T44 struct {
	lib2.V1
}

func main() {
	show("T0", T0{Hold: lib2.Hold{}, S3: lib3.S3{}})
	show("*T0", ptr(T0{Hold: lib2.Hold{}, S3: lib3.S3{}}))
	show("T1", T1{MidP: lib3.MidP{P1: &lib2.P1{}}})
	show("*T1", ptr(T1{MidP: lib3.MidP{P1: &lib2.P1{}}}))
	show("T2", T2(T0{Hold: lib2.Hold{}, S3: lib3.S3{}}))
	show("*T2", ptr(T2(T0{Hold: lib2.Hold{}, S3: lib3.S3{}})))
	show("T3", T3{MidP: lib3.MidP{P1: &lib2.P1{}}, A: lib2.V1{N: "if"}})
	show("*T3", ptr(T3{MidP: lib3.MidP{P1: &lib2.P1{}}, A: lib2.V1{N: "if"}}))
	show("T4", T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}})
	show("*T4", ptr(T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}))
	show("T5", T5{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, Wrap: ptr(lib3.Wrap{})})
	show("*T5", ptr(T5{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, Wrap: ptr(lib3.Wrap{})}))
	show("T6", T6{MidP: lib3.MidP{P1: &lib2.P1{}}, F: lib2.T1{Z: 5}})
	show("*T6", ptr(T6{MidP: lib3.MidP{P1: &lib2.P1{}}, F: lib2.T1{Z: 5}}))
	show("T7", T7{T4: T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}})
	show("*T7", ptr(T7{T4: T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}}))
	show("T8", T8(T2(T0{Hold: lib2.Hold{}, S3: lib3.S3{}})))
	show("*T8", ptr(T8(T2(T0{Hold: lib2.Hold{}, S3: lib3.S3{}}))))
	show("T9", T9{T7: T7{T4: T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}}})
	show("*T9", ptr(T9{T7: T7{T4: T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}}}))
	show("T10", T10{Wrap: lib3.Wrap{}})
	show("*T10", ptr(T10{Wrap: lib3.Wrap{}}))
	show("T11", T11{Mid: lib3.Mid{}, T7: ptr(T7{T4: T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}})})
	show("*T11", ptr(T11{Mid: lib3.Mid{}, T7: ptr(T7{T4: T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}})}))
	show("T12", T12{T11: T11{Mid: lib3.Mid{}, T7: ptr(T7{T4: T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}})}, T0: T0{Hold: lib2.Hold{}, S3: lib3.S3{}}, T6: T6{MidP: lib3.MidP{P1: &lib2.P1{}}, F: lib2.T1{Z: 5}}})
	show("*T12", ptr(T12{T11: T11{Mid: lib3.Mid{}, T7: ptr(T7{T4: T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}})}, T0: T0{Hold: lib2.Hold{}, S3: lib3.S3{}}, T6: T6{MidP: lib3.MidP{P1: &lib2.P1{}}, F: lib2.T1{Z: 5}}}))
	show("T13", T13{Both: lib2.Both{}})
	show("*T13", ptr(T13{Both: lib2.Both{}}))
	show("T14", T14{T5: T5{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, Wrap: ptr(lib3.Wrap{})}, Hold: lib2.Hold{}})
	show("*T14", ptr(T14{T5: T5{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, Wrap: ptr(lib3.Wrap{})}, Hold: lib2.Hold{}}))
	show("T15", T15{T5: ptr(T5{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, Wrap: ptr(lib3.Wrap{})}), T12: T12{T11: T11{Mid: lib3.Mid{}, T7: ptr(T7{T4: T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}})}, T0: T0{Hold: lib2.Hold{}, S3: lib3.S3{}}, T6: T6{MidP: lib3.MidP{P1: &lib2.P1{}}, F: lib2.T1{Z: 5}}}, T3: T3{MidP: lib3.MidP{P1: &lib2.P1{}}, A: lib2.V1{N: "if"}}})
	show("*T15", ptr(T15{T5: ptr(T5{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, Wrap: ptr(lib3.Wrap{})}), T12: T12{T11: T11{Mid: lib3.Mid{}, T7: ptr(T7{T4: T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}})}, T0: T0{Hold: lib2.Hold{}, S3: lib3.S3{}}, T6: T6{MidP: lib3.MidP{P1: &lib2.P1{}}, F: lib2.T1{Z: 5}}}, T3: T3{MidP: lib3.MidP{P1: &lib2.P1{}}, A: lib2.V1{N: "if"}}}))
	show("T16", T16{T7: T7{T4: T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}}, Wrap: lib3.Wrap{}, HoldP: ptr(lib2.HoldP{})})
	show("*T16", ptr(T16{T7: T7{T4: T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}}, Wrap: lib3.Wrap{}, HoldP: ptr(lib2.HoldP{})}))
	show("T17", T17{T10: T10{Wrap: lib3.Wrap{}}})
	show("*T17", ptr(T17{T10: T10{Wrap: lib3.Wrap{}}}))
	show("T18", T18{P1: lib2.P1{}, F: lib2.T1{Z: 5}})
	show("*T18", ptr(T18{P1: lib2.P1{}, F: lib2.T1{Z: 5}}))
	show("T19", T19{T12: ptr(T12{T11: T11{Mid: lib3.Mid{}, T7: ptr(T7{T4: T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}})}, T0: T0{Hold: lib2.Hold{}, S3: lib3.S3{}}, T6: T6{MidP: lib3.MidP{P1: &lib2.P1{}}, F: lib2.T1{Z: 5}}}), P1: lib2.P1{}})
	show("*T19", ptr(T19{T12: ptr(T12{T11: T11{Mid: lib3.Mid{}, T7: ptr(T7{T4: T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}})}, T0: T0{Hold: lib2.Hold{}, S3: lib3.S3{}}, T6: T6{MidP: lib3.MidP{P1: &lib2.P1{}}, F: lib2.T1{Z: 5}}}), P1: lib2.P1{}}))
	show("T20", T20{T1: lib2.T1{}, MidP: lib3.MidP{P1: &lib2.P1{}}, B: lib2.M1{}})
	show("*T20", ptr(T20{T1: lib2.T1{}, MidP: lib3.MidP{P1: &lib2.P1{}}, B: lib2.M1{}}))
	show("T21", T21{P1: ptr(lib2.P1{}), MidP: lib3.MidP{P1: &lib2.P1{}}})
	show("*T21", ptr(T21{P1: ptr(lib2.P1{}), MidP: lib3.MidP{P1: &lib2.P1{}}}))
	show("T22", T22(T3{MidP: lib3.MidP{P1: &lib2.P1{}}, A: lib2.V1{N: "if"}}))
	show("*T22", ptr(T22(T3{MidP: lib3.MidP{P1: &lib2.P1{}}, A: lib2.V1{N: "if"}})))
	show("T23", T23(T22(T3{MidP: lib3.MidP{P1: &lib2.P1{}}, A: lib2.V1{N: "if"}})))
	show("*T23", ptr(T23(T22(T3{MidP: lib3.MidP{P1: &lib2.P1{}}, A: lib2.V1{N: "if"}}))))
	show("T24", T24{Mid: lib3.Mid{}, M1: lib2.M1{}})
	show("*T24", ptr(T24{Mid: lib3.Mid{}, M1: lib2.M1{}}))
	show("T25", T25{T13: T13{Both: lib2.Both{}}, F: lib2.T1{Z: 5}})
	show("*T25", ptr(T25{T13: T13{Both: lib2.Both{}}, F: lib2.T1{Z: 5}}))
	show("T26", T26{T16: ptr(T16{T7: T7{T4: T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}}, Wrap: lib3.Wrap{}, HoldP: ptr(lib2.HoldP{})}), Gen: ptr(lib2.Gen[int]{}), A: lib2.V1{N: "if"}})
	show("*T26", ptr(T26{T16: ptr(T16{T7: T7{T4: T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}}, Wrap: lib3.Wrap{}, HoldP: ptr(lib2.HoldP{})}), Gen: ptr(lib2.Gen[int]{}), A: lib2.V1{N: "if"}}))
	show("T27", T27(T9{T7: T7{T4: T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}}}))
	show("*T27", ptr(T27(T9{T7: T7{T4: T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}}})))
	show("T28", T28{T18: T18{P1: lib2.P1{}, F: lib2.T1{Z: 5}}})
	show("*T28", ptr(T28{T18: T18{P1: lib2.P1{}, F: lib2.T1{Z: 5}}}))
	show("T29", T29{S3: ptr(lib3.S3{}), T21: T21{P1: ptr(lib2.P1{}), MidP: lib3.MidP{P1: &lib2.P1{}}}})
	show("*T29", ptr(T29{S3: ptr(lib3.S3{}), T21: T21{P1: ptr(lib2.P1{}), MidP: lib3.MidP{P1: &lib2.P1{}}}}))
	show("T30", T30{T1: ptr(lib2.T1{}), HoldP: ptr(lib2.HoldP{}), F: lib2.T1{Z: 5}})
	show("*T30", ptr(T30{T1: ptr(lib2.T1{}), HoldP: ptr(lib2.HoldP{}), F: lib2.T1{Z: 5}}))
	show("T31", T31{T20: T20{T1: lib2.T1{}, MidP: lib3.MidP{P1: &lib2.P1{}}, B: lib2.M1{}}})
	show("*T31", ptr(T31{T20: T20{T1: lib2.T1{}, MidP: lib3.MidP{P1: &lib2.P1{}}, B: lib2.M1{}}}))
	show("T32", T32{T20: T20{T1: lib2.T1{}, MidP: lib3.MidP{P1: &lib2.P1{}}, B: lib2.M1{}}})
	show("*T32", ptr(T32{T20: T20{T1: lib2.T1{}, MidP: lib3.MidP{P1: &lib2.P1{}}, B: lib2.M1{}}}))
	show("T33", T33{Mid: lib3.Mid{}})
	show("*T33", ptr(T33{Mid: lib3.Mid{}}))
	show("T34", T34{T26: ptr(T26{T16: ptr(T16{T7: T7{T4: T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}}, Wrap: lib3.Wrap{}, HoldP: ptr(lib2.HoldP{})}), Gen: ptr(lib2.Gen[int]{}), A: lib2.V1{N: "if"}})})
	show("*T34", ptr(T34{T26: ptr(T26{T16: ptr(T16{T7: T7{T4: T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}}, Wrap: lib3.Wrap{}, HoldP: ptr(lib2.HoldP{})}), Gen: ptr(lib2.Gen[int]{}), A: lib2.V1{N: "if"}})}))
	show("T35", T35{Str: lib2.Str("q")})
	show("*T35", ptr(T35{Str: lib2.Str("q")}))
	show("T36", T36{T24: T24{Mid: lib3.Mid{}, M1: lib2.M1{}}})
	show("*T36", ptr(T36{T24: T24{Mid: lib3.Mid{}, M1: lib2.M1{}}}))
	show("T37", T37{T30: T30{T1: ptr(lib2.T1{}), HoldP: ptr(lib2.HoldP{}), F: lib2.T1{Z: 5}}})
	show("*T37", ptr(T37{T30: T30{T1: ptr(lib2.T1{}), HoldP: ptr(lib2.HoldP{}), F: lib2.T1{Z: 5}}}))
	show("T38", T38(T35{Str: lib2.Str("q")}))
	show("*T38", ptr(T38(T35{Str: lib2.Str("q")})))
	show("T39", T39{T32: ptr(T32{T20: T20{T1: lib2.T1{}, MidP: lib3.MidP{P1: &lib2.P1{}}, B: lib2.M1{}}}), MidP: lib3.MidP{P1: &lib2.P1{}}})
	show("*T39", ptr(T39{T32: ptr(T32{T20: T20{T1: lib2.T1{}, MidP: lib3.MidP{P1: &lib2.P1{}}, B: lib2.M1{}}}), MidP: lib3.MidP{P1: &lib2.P1{}}}))
	show("T40", T40{V1: lib2.V1{N: "v"}})
	show("*T40", ptr(T40{V1: lib2.V1{N: "v"}}))
	show("T41", T41{T37: T37{T30: T30{T1: ptr(lib2.T1{}), HoldP: ptr(lib2.HoldP{}), F: lib2.T1{Z: 5}}}, T36: T36{T24: T24{Mid: lib3.Mid{}, M1: lib2.M1{}}}})
	show("*T41", ptr(T41{T37: T37{T30: T30{T1: ptr(lib2.T1{}), HoldP: ptr(lib2.HoldP{}), F: lib2.T1{Z: 5}}}, T36: T36{T24: T24{Mid: lib3.Mid{}, M1: lib2.M1{}}}}))
	show("T42", T42{T34: T34{T26: ptr(T26{T16: ptr(T16{T7: T7{T4: T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}}, Wrap: lib3.Wrap{}, HoldP: ptr(lib2.HoldP{})}), Gen: ptr(lib2.Gen[int]{}), A: lib2.V1{N: "if"}})}, T30: T30{T1: ptr(lib2.T1{}), HoldP: ptr(lib2.HoldP{}), F: lib2.T1{Z: 5}}})
	show("*T42", ptr(T42{T34: T34{T26: ptr(T26{T16: ptr(T16{T7: T7{T4: T4{T1: T1{MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}}, Wrap: lib3.Wrap{}, HoldP: ptr(lib2.HoldP{})}), Gen: ptr(lib2.Gen[int]{}), A: lib2.V1{N: "if"}})}, T30: T30{T1: ptr(lib2.T1{}), HoldP: ptr(lib2.HoldP{}), F: lib2.T1{Z: 5}}}))
	show("T43", T43{Wrap: lib3.Wrap{}, F: lib2.T1{Z: 5}})
	show("*T43", ptr(T43{Wrap: lib3.Wrap{}, F: lib2.T1{Z: 5}}))
	show("T44", T44{V1: lib2.V1{N: "v"}})
	show("*T44", ptr(T44{V1: lib2.V1{N: "v"}}))
}
