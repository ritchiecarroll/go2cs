package main

import (
	"fmt"
	"sb41/lib2"
	"sb41/lib3"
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
	*lib2.Hold
	lib2.M1
}

type T1 struct {
	lib3.Wrap
	lib2.T1
}

func (r T1) Dec() string { return "ownd1" }

type T2 struct {
	*lib2.Hold
}

func (r T2) seal() string { return "own2" }

type T3 struct {
	*lib2.HoldP
}

type T4 struct {
	*lib2.Hold
}

type T5 struct {
	lib3.Mid
	lib2.A
}

type T6 struct {
	*lib2.V1
	lib2.B
}

type T7 struct {
	T6
}

type T8 struct {
	lib2.Str
	lib2.Gen[int]
	lib2.M1
}

type T9 struct {
	T0
}

type T10 struct {
	*lib2.Both
	T8
	T5
}

type T11 struct {
	*lib2.V1
	x11 int
}

type T12 struct {
	lib2.Both
}

type T13 struct {
	lib3.Wrap
	lib2.BothP
	lib2.B
}

func (r T13) Dec() string { return "ownd13" }

type T14 struct {
	lib2.Hold
	T13
	lib2.P1
}

type T15 struct {
	lib3.Wrap
}

type T16 struct {
	T12
	lib2.T1
	x16 int
}

func (r *T16) Dec() string { return "ownd16" }

type T17 struct {
	T6
}

type T18 struct {
	lib2.HoldP
	T7
	lib3.S3
	x18 int
}

func (r *T18) Dec() string { return "ownd18" }

type T19 struct {
	T11
	*lib2.V1
	lib2.BothP
}

func (r T19) mark() {}

type T20 T10

type T21 struct {
	T12
	lib2.HoldP
	x21 int
}

type T22 T9

func (r *T22) seal() string { return "own22" }

type T23 struct {
	lib3.MidP
	T21
	x23 int
}

func (r *T23) seal() string { return "own23" }

type T24 struct {
	*lib2.Hold
	*lib2.M1
	lib2.F
}

type T25 struct {
	*T21
	lib2.V1
	x25 int
}

type T26 struct {
	T24
}

type T27 struct {
	T18
	x27 int
}

type T28 struct {
	*lib2.P1
	T23
}

type T29 T27

type T30 struct {
	T21
	lib2.V1
}

type T31 struct {
	lib2.P1
	lib2.B
}

func (r *T31) Dec() string { return "ownd31" }

type T32 struct {
	T24
	T21
}

type T33 struct {
	T24
}

type T34 T17

type T35 struct {
	lib2.Str
}

func (r *T35) seal() string { return "own35" }

type T36 struct {
	lib2.HoldP
	T28
}

type T37 struct {
	lib2.BothP
	T26
	*lib2.M1
	x37 int
}

type T38 struct {
	T37
}

func (r *T38) Dec() string { return "ownd38" }

type T39 struct {
	*T31
	x39 int
}

type T40 struct {
	lib2.Str
	*lib2.M1
	lib2.BothP
	x40 int
}

type T41 struct {
	T37
	x41 int
}

func (r T41) mark() {}

type T42 struct {
	T31
}

type T43 struct {
	lib2.V1
}

type T44 struct {
	*lib2.Both
	lib2.B
	x44 int
}

func main() {
	show("T0", T0{Hold: ptr(lib2.Hold{}), M1: lib2.M1{}})
	show("*T0", ptr(T0{Hold: ptr(lib2.Hold{}), M1: lib2.M1{}}))
	show("T1", T1{Wrap: lib3.Wrap{}, T1: lib2.T1{}})
	show("*T1", ptr(T1{Wrap: lib3.Wrap{}, T1: lib2.T1{}}))
	show("T2", T2{Hold: ptr(lib2.Hold{})})
	show("*T2", ptr(T2{Hold: ptr(lib2.Hold{})}))
	show("T3", T3{HoldP: ptr(lib2.HoldP{})})
	show("*T3", ptr(T3{HoldP: ptr(lib2.HoldP{})}))
	show("T4", T4{Hold: ptr(lib2.Hold{})})
	show("*T4", ptr(T4{Hold: ptr(lib2.Hold{})}))
	show("T5", T5{Mid: lib3.Mid{}, A: lib2.V1{N: "if"}})
	show("*T5", ptr(T5{Mid: lib3.Mid{}, A: lib2.V1{N: "if"}}))
	show("T6", T6{V1: ptr(lib2.V1{N: "v"}), B: lib2.M1{}})
	show("*T6", ptr(T6{V1: ptr(lib2.V1{N: "v"}), B: lib2.M1{}}))
	show("T7", T7{T6: T6{V1: ptr(lib2.V1{N: "v"}), B: lib2.M1{}}})
	show("*T7", ptr(T7{T6: T6{V1: ptr(lib2.V1{N: "v"}), B: lib2.M1{}}}))
	show("T8", T8{Str: lib2.Str("q"), Gen: lib2.Gen[int]{}, M1: lib2.M1{}})
	show("*T8", ptr(T8{Str: lib2.Str("q"), Gen: lib2.Gen[int]{}, M1: lib2.M1{}}))
	show("T9", T9{T0: T0{Hold: ptr(lib2.Hold{}), M1: lib2.M1{}}})
	show("*T9", ptr(T9{T0: T0{Hold: ptr(lib2.Hold{}), M1: lib2.M1{}}}))
	show("T10", T10{Both: ptr(lib2.Both{}), T8: T8{Str: lib2.Str("q"), Gen: lib2.Gen[int]{}, M1: lib2.M1{}}, T5: T5{Mid: lib3.Mid{}, A: lib2.V1{N: "if"}}})
	show("*T10", ptr(T10{Both: ptr(lib2.Both{}), T8: T8{Str: lib2.Str("q"), Gen: lib2.Gen[int]{}, M1: lib2.M1{}}, T5: T5{Mid: lib3.Mid{}, A: lib2.V1{N: "if"}}}))
	show("T11", T11{V1: ptr(lib2.V1{N: "v"})})
	show("*T11", ptr(T11{V1: ptr(lib2.V1{N: "v"})}))
	show("T12", T12{Both: lib2.Both{}})
	show("*T12", ptr(T12{Both: lib2.Both{}}))
	show("T13", T13{Wrap: lib3.Wrap{}, BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}, B: lib2.M1{}})
	show("*T13", ptr(T13{Wrap: lib3.Wrap{}, BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}, B: lib2.M1{}}))
	show("T14", T14{Hold: lib2.Hold{}, T13: T13{Wrap: lib3.Wrap{}, BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}, B: lib2.M1{}}, P1: lib2.P1{}})
	show("*T14", ptr(T14{Hold: lib2.Hold{}, T13: T13{Wrap: lib3.Wrap{}, BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}, B: lib2.M1{}}, P1: lib2.P1{}}))
	show("T15", T15{Wrap: lib3.Wrap{}})
	show("*T15", ptr(T15{Wrap: lib3.Wrap{}}))
	show("T16", T16{T12: T12{Both: lib2.Both{}}, T1: lib2.T1{}})
	show("*T16", ptr(T16{T12: T12{Both: lib2.Both{}}, T1: lib2.T1{}}))
	show("T17", T17{T6: T6{V1: ptr(lib2.V1{N: "v"}), B: lib2.M1{}}})
	show("*T17", ptr(T17{T6: T6{V1: ptr(lib2.V1{N: "v"}), B: lib2.M1{}}}))
	show("T18", T18{HoldP: lib2.HoldP{}, T7: T7{T6: T6{V1: ptr(lib2.V1{N: "v"}), B: lib2.M1{}}}, S3: lib3.S3{}})
	show("*T18", ptr(T18{HoldP: lib2.HoldP{}, T7: T7{T6: T6{V1: ptr(lib2.V1{N: "v"}), B: lib2.M1{}}}, S3: lib3.S3{}}))
	show("T19", T19{T11: T11{V1: ptr(lib2.V1{N: "v"})}, V1: ptr(lib2.V1{N: "v"}), BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}})
	show("*T19", ptr(T19{T11: T11{V1: ptr(lib2.V1{N: "v"})}, V1: ptr(lib2.V1{N: "v"}), BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}}))
	show("T20", T20(T10{Both: ptr(lib2.Both{}), T8: T8{Str: lib2.Str("q"), Gen: lib2.Gen[int]{}, M1: lib2.M1{}}, T5: T5{Mid: lib3.Mid{}, A: lib2.V1{N: "if"}}}))
	show("*T20", ptr(T20(T10{Both: ptr(lib2.Both{}), T8: T8{Str: lib2.Str("q"), Gen: lib2.Gen[int]{}, M1: lib2.M1{}}, T5: T5{Mid: lib3.Mid{}, A: lib2.V1{N: "if"}}})))
	show("T21", T21{T12: T12{Both: lib2.Both{}}, HoldP: lib2.HoldP{}})
	show("*T21", ptr(T21{T12: T12{Both: lib2.Both{}}, HoldP: lib2.HoldP{}}))
	show("T22", T22(T9{T0: T0{Hold: ptr(lib2.Hold{}), M1: lib2.M1{}}}))
	show("*T22", ptr(T22(T9{T0: T0{Hold: ptr(lib2.Hold{}), M1: lib2.M1{}}})))
	show("T23", T23{MidP: lib3.MidP{P1: &lib2.P1{}}, T21: T21{T12: T12{Both: lib2.Both{}}, HoldP: lib2.HoldP{}}})
	show("*T23", ptr(T23{MidP: lib3.MidP{P1: &lib2.P1{}}, T21: T21{T12: T12{Both: lib2.Both{}}, HoldP: lib2.HoldP{}}}))
	show("T24", T24{Hold: ptr(lib2.Hold{}), M1: ptr(lib2.M1{}), F: lib2.T1{Z: 5}})
	show("*T24", ptr(T24{Hold: ptr(lib2.Hold{}), M1: ptr(lib2.M1{}), F: lib2.T1{Z: 5}}))
	show("T25", T25{T21: ptr(T21{T12: T12{Both: lib2.Both{}}, HoldP: lib2.HoldP{}}), V1: lib2.V1{N: "v"}})
	show("*T25", ptr(T25{T21: ptr(T21{T12: T12{Both: lib2.Both{}}, HoldP: lib2.HoldP{}}), V1: lib2.V1{N: "v"}}))
	show("T26", T26{T24: T24{Hold: ptr(lib2.Hold{}), M1: ptr(lib2.M1{}), F: lib2.T1{Z: 5}}})
	show("*T26", ptr(T26{T24: T24{Hold: ptr(lib2.Hold{}), M1: ptr(lib2.M1{}), F: lib2.T1{Z: 5}}}))
	show("T27", T27{T18: T18{HoldP: lib2.HoldP{}, T7: T7{T6: T6{V1: ptr(lib2.V1{N: "v"}), B: lib2.M1{}}}, S3: lib3.S3{}}})
	show("*T27", ptr(T27{T18: T18{HoldP: lib2.HoldP{}, T7: T7{T6: T6{V1: ptr(lib2.V1{N: "v"}), B: lib2.M1{}}}, S3: lib3.S3{}}}))
	show("T28", T28{P1: ptr(lib2.P1{}), T23: T23{MidP: lib3.MidP{P1: &lib2.P1{}}, T21: T21{T12: T12{Both: lib2.Both{}}, HoldP: lib2.HoldP{}}}})
	show("*T28", ptr(T28{P1: ptr(lib2.P1{}), T23: T23{MidP: lib3.MidP{P1: &lib2.P1{}}, T21: T21{T12: T12{Both: lib2.Both{}}, HoldP: lib2.HoldP{}}}}))
	show("T29", T29(T27{T18: T18{HoldP: lib2.HoldP{}, T7: T7{T6: T6{V1: ptr(lib2.V1{N: "v"}), B: lib2.M1{}}}, S3: lib3.S3{}}}))
	show("*T29", ptr(T29(T27{T18: T18{HoldP: lib2.HoldP{}, T7: T7{T6: T6{V1: ptr(lib2.V1{N: "v"}), B: lib2.M1{}}}, S3: lib3.S3{}}})))
	show("T30", T30{T21: T21{T12: T12{Both: lib2.Both{}}, HoldP: lib2.HoldP{}}, V1: lib2.V1{N: "v"}})
	show("*T30", ptr(T30{T21: T21{T12: T12{Both: lib2.Both{}}, HoldP: lib2.HoldP{}}, V1: lib2.V1{N: "v"}}))
	show("T31", T31{P1: lib2.P1{}, B: lib2.M1{}})
	show("*T31", ptr(T31{P1: lib2.P1{}, B: lib2.M1{}}))
	show("T32", T32{T24: T24{Hold: ptr(lib2.Hold{}), M1: ptr(lib2.M1{}), F: lib2.T1{Z: 5}}, T21: T21{T12: T12{Both: lib2.Both{}}, HoldP: lib2.HoldP{}}})
	show("*T32", ptr(T32{T24: T24{Hold: ptr(lib2.Hold{}), M1: ptr(lib2.M1{}), F: lib2.T1{Z: 5}}, T21: T21{T12: T12{Both: lib2.Both{}}, HoldP: lib2.HoldP{}}}))
	show("T33", T33{T24: T24{Hold: ptr(lib2.Hold{}), M1: ptr(lib2.M1{}), F: lib2.T1{Z: 5}}})
	show("*T33", ptr(T33{T24: T24{Hold: ptr(lib2.Hold{}), M1: ptr(lib2.M1{}), F: lib2.T1{Z: 5}}}))
	show("T34", T34(T17{T6: T6{V1: ptr(lib2.V1{N: "v"}), B: lib2.M1{}}}))
	show("*T34", ptr(T34(T17{T6: T6{V1: ptr(lib2.V1{N: "v"}), B: lib2.M1{}}})))
	show("T35", T35{Str: lib2.Str("q")})
	show("*T35", ptr(T35{Str: lib2.Str("q")}))
	show("T36", T36{HoldP: lib2.HoldP{}, T28: T28{P1: ptr(lib2.P1{}), T23: T23{MidP: lib3.MidP{P1: &lib2.P1{}}, T21: T21{T12: T12{Both: lib2.Both{}}, HoldP: lib2.HoldP{}}}}})
	show("*T36", ptr(T36{HoldP: lib2.HoldP{}, T28: T28{P1: ptr(lib2.P1{}), T23: T23{MidP: lib3.MidP{P1: &lib2.P1{}}, T21: T21{T12: T12{Both: lib2.Both{}}, HoldP: lib2.HoldP{}}}}}))
	show("T37", T37{BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}, T26: T26{T24: T24{Hold: ptr(lib2.Hold{}), M1: ptr(lib2.M1{}), F: lib2.T1{Z: 5}}}, M1: ptr(lib2.M1{})})
	show("*T37", ptr(T37{BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}, T26: T26{T24: T24{Hold: ptr(lib2.Hold{}), M1: ptr(lib2.M1{}), F: lib2.T1{Z: 5}}}, M1: ptr(lib2.M1{})}))
	show("T38", T38{T37: T37{BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}, T26: T26{T24: T24{Hold: ptr(lib2.Hold{}), M1: ptr(lib2.M1{}), F: lib2.T1{Z: 5}}}, M1: ptr(lib2.M1{})}})
	show("*T38", ptr(T38{T37: T37{BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}, T26: T26{T24: T24{Hold: ptr(lib2.Hold{}), M1: ptr(lib2.M1{}), F: lib2.T1{Z: 5}}}, M1: ptr(lib2.M1{})}}))
	show("T39", T39{T31: ptr(T31{P1: lib2.P1{}, B: lib2.M1{}})})
	show("*T39", ptr(T39{T31: ptr(T31{P1: lib2.P1{}, B: lib2.M1{}})}))
	show("T40", T40{Str: lib2.Str("q"), M1: ptr(lib2.M1{}), BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}})
	show("*T40", ptr(T40{Str: lib2.Str("q"), M1: ptr(lib2.M1{}), BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}}))
	show("T41", T41{T37: T37{BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}, T26: T26{T24: T24{Hold: ptr(lib2.Hold{}), M1: ptr(lib2.M1{}), F: lib2.T1{Z: 5}}}, M1: ptr(lib2.M1{})}})
	show("*T41", ptr(T41{T37: T37{BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}, T26: T26{T24: T24{Hold: ptr(lib2.Hold{}), M1: ptr(lib2.M1{}), F: lib2.T1{Z: 5}}}, M1: ptr(lib2.M1{})}}))
	show("T42", T42{T31: T31{P1: lib2.P1{}, B: lib2.M1{}}})
	show("*T42", ptr(T42{T31: T31{P1: lib2.P1{}, B: lib2.M1{}}}))
	show("T43", T43{V1: lib2.V1{N: "v"}})
	show("*T43", ptr(T43{V1: lib2.V1{N: "v"}}))
	show("T44", T44{Both: ptr(lib2.Both{}), B: lib2.M1{}})
	show("*T44", ptr(T44{Both: ptr(lib2.Both{}), B: lib2.M1{}}))
}
