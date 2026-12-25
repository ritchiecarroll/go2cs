package main

import (
	"fmt"
	"sb34/lib2"
	"sb34/lib3"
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
	*lib2.Gen[int]
	lib2.F
}

type T1 struct {
	lib2.P1
	x1 int
}

type T2 struct {
	lib2.M1
	*lib3.S3
}

type T3 struct {
	*lib3.Mid
	*lib3.MidP
	T0
}

type T4 struct {
	lib2.T1
	lib2.M1
	lib2.BothP
}

func (r T4) Dec() string { return "ownd4" }

type T5 struct {
	T0
	lib2.B
}

type T6 struct {
	*lib2.BothP
	*lib2.Hold
	lib2.F
}

type T7 struct {
	lib2.Gen[int]
}

type T8 struct {
	*T0
	lib2.P1
}

type T9 struct {
	*lib2.BothP
	T8
}

func (r T9) Dec() string { return "ownd9" }

type T10 struct {
	T7
	x10 int
}

type T11 struct {
	T6
}

func (r *T11) Dec() string { return "ownd11" }

type T12 struct {
	*T11
}

type T13 T7

type T14 struct {
	lib3.Wrap
}

func (r *T14) Dec() string { return "ownd14" }

type T15 struct {
	T7
	lib3.Mid
}

type T16 struct {
	T10
	*lib2.T1
}

type T17 struct {
	lib3.S3
	lib3.MidP
	x17 int
}

type T18 struct {
	lib3.MidP
}

func (r T18) seal() string { return "own18" }

type T19 struct {
	T12
	lib2.T1
}

type T20 struct {
	*lib3.Wrap
	T8
}

func (r T20) Dec() string { return "ownd20" }

type T21 struct {
	T16
	lib3.S3
	x21 int
}

type T22 struct {
	*lib2.HoldP
	T17
	lib2.A
	x22 int
}

type T23 struct {
	T11
}

type T24 struct {
	*lib2.M1
	x24 int
}

type T25 struct {
	T16
	x25 int
}

func (r *T25) Dec() string { return "ownd25" }

type T26 struct {
	T18
	x26 int
}

func (r T26) mark() {}

type T27 struct {
	*T22
	lib2.M1
	x27 int
}

type T28 struct {
	T24
}

type T29 T22

type T30 struct {
	lib2.BothP
	x30 int
}

func (r T30) Dec() string { return "ownd30" }

type T31 struct {
	lib2.Str
	T21
	lib2.B
	x31 int
}

type T32 T25

type T33 struct {
	T27
	*lib2.T1
	*lib3.Mid
}

type T34 struct {
	*T31
	lib2.A
}

func (r T34) seal() string { return "own34" }

type T35 struct {
	T23
	lib2.Gen[int]
	x35 int
}

type T36 struct {

}

func (r T36) mark() {}

type T37 T17

type T38 struct {
	lib2.Gen[int]
	lib2.A
}

type T39 struct {
	lib2.Str
	*T34
}

type T40 struct {
	lib2.T1
}

type T41 T22

type T42 struct {
	lib2.T1
}

type T43 struct {
	lib3.S3
}

type T44 struct {
	T35
	T33
	T43
}

func main() {
	show("T0", T0{Hold: lib2.Hold{}, Gen: ptr(lib2.Gen[int]{}), F: lib2.T1{Z: 5}})
	show("*T0", ptr(T0{Hold: lib2.Hold{}, Gen: ptr(lib2.Gen[int]{}), F: lib2.T1{Z: 5}}))
	show("T1", T1{P1: lib2.P1{}})
	show("*T1", ptr(T1{P1: lib2.P1{}}))
	show("T2", T2{M1: lib2.M1{}, S3: ptr(lib3.S3{})})
	show("*T2", ptr(T2{M1: lib2.M1{}, S3: ptr(lib3.S3{})}))
	show("T3", T3{Mid: ptr(lib3.Mid{}), MidP: ptr(lib3.MidP{P1: &lib2.P1{}}), T0: T0{Hold: lib2.Hold{}, Gen: ptr(lib2.Gen[int]{}), F: lib2.T1{Z: 5}}})
	show("*T3", ptr(T3{Mid: ptr(lib3.Mid{}), MidP: ptr(lib3.MidP{P1: &lib2.P1{}}), T0: T0{Hold: lib2.Hold{}, Gen: ptr(lib2.Gen[int]{}), F: lib2.T1{Z: 5}}}))
	show("T4", T4{T1: lib2.T1{}, M1: lib2.M1{}, BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}})
	show("*T4", ptr(T4{T1: lib2.T1{}, M1: lib2.M1{}, BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}}))
	show("T5", T5{T0: T0{Hold: lib2.Hold{}, Gen: ptr(lib2.Gen[int]{}), F: lib2.T1{Z: 5}}, B: lib2.M1{}})
	show("*T5", ptr(T5{T0: T0{Hold: lib2.Hold{}, Gen: ptr(lib2.Gen[int]{}), F: lib2.T1{Z: 5}}, B: lib2.M1{}}))
	show("T6", T6{BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}}), Hold: ptr(lib2.Hold{}), F: lib2.T1{Z: 5}})
	show("*T6", ptr(T6{BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}}), Hold: ptr(lib2.Hold{}), F: lib2.T1{Z: 5}}))
	show("T7", T7{Gen: lib2.Gen[int]{}})
	show("*T7", ptr(T7{Gen: lib2.Gen[int]{}}))
	show("T8", T8{T0: ptr(T0{Hold: lib2.Hold{}, Gen: ptr(lib2.Gen[int]{}), F: lib2.T1{Z: 5}}), P1: lib2.P1{}})
	show("*T8", ptr(T8{T0: ptr(T0{Hold: lib2.Hold{}, Gen: ptr(lib2.Gen[int]{}), F: lib2.T1{Z: 5}}), P1: lib2.P1{}}))
	show("T9", T9{BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}}), T8: T8{T0: ptr(T0{Hold: lib2.Hold{}, Gen: ptr(lib2.Gen[int]{}), F: lib2.T1{Z: 5}}), P1: lib2.P1{}}})
	show("*T9", ptr(T9{BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}}), T8: T8{T0: ptr(T0{Hold: lib2.Hold{}, Gen: ptr(lib2.Gen[int]{}), F: lib2.T1{Z: 5}}), P1: lib2.P1{}}}))
	show("T10", T10{T7: T7{Gen: lib2.Gen[int]{}}})
	show("*T10", ptr(T10{T7: T7{Gen: lib2.Gen[int]{}}}))
	show("T11", T11{T6: T6{BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}}), Hold: ptr(lib2.Hold{}), F: lib2.T1{Z: 5}}})
	show("*T11", ptr(T11{T6: T6{BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}}), Hold: ptr(lib2.Hold{}), F: lib2.T1{Z: 5}}}))
	show("T12", T12{T11: ptr(T11{T6: T6{BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}}), Hold: ptr(lib2.Hold{}), F: lib2.T1{Z: 5}}})})
	show("*T12", ptr(T12{T11: ptr(T11{T6: T6{BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}}), Hold: ptr(lib2.Hold{}), F: lib2.T1{Z: 5}}})}))
	show("T13", T13(T7{Gen: lib2.Gen[int]{}}))
	show("*T13", ptr(T13(T7{Gen: lib2.Gen[int]{}})))
	show("T14", T14{Wrap: lib3.Wrap{}})
	show("*T14", ptr(T14{Wrap: lib3.Wrap{}}))
	show("T15", T15{T7: T7{Gen: lib2.Gen[int]{}}, Mid: lib3.Mid{}})
	show("*T15", ptr(T15{T7: T7{Gen: lib2.Gen[int]{}}, Mid: lib3.Mid{}}))
	show("T16", T16{T10: T10{T7: T7{Gen: lib2.Gen[int]{}}}, T1: ptr(lib2.T1{})})
	show("*T16", ptr(T16{T10: T10{T7: T7{Gen: lib2.Gen[int]{}}}, T1: ptr(lib2.T1{})}))
	show("T17", T17{S3: lib3.S3{}, MidP: lib3.MidP{P1: &lib2.P1{}}})
	show("*T17", ptr(T17{S3: lib3.S3{}, MidP: lib3.MidP{P1: &lib2.P1{}}}))
	show("T18", T18{MidP: lib3.MidP{P1: &lib2.P1{}}})
	show("*T18", ptr(T18{MidP: lib3.MidP{P1: &lib2.P1{}}}))
	show("T19", T19{T12: T12{T11: ptr(T11{T6: T6{BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}}), Hold: ptr(lib2.Hold{}), F: lib2.T1{Z: 5}}})}, T1: lib2.T1{}})
	show("*T19", ptr(T19{T12: T12{T11: ptr(T11{T6: T6{BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}}), Hold: ptr(lib2.Hold{}), F: lib2.T1{Z: 5}}})}, T1: lib2.T1{}}))
	show("T20", T20{Wrap: ptr(lib3.Wrap{}), T8: T8{T0: ptr(T0{Hold: lib2.Hold{}, Gen: ptr(lib2.Gen[int]{}), F: lib2.T1{Z: 5}}), P1: lib2.P1{}}})
	show("*T20", ptr(T20{Wrap: ptr(lib3.Wrap{}), T8: T8{T0: ptr(T0{Hold: lib2.Hold{}, Gen: ptr(lib2.Gen[int]{}), F: lib2.T1{Z: 5}}), P1: lib2.P1{}}}))
	show("T21", T21{T16: T16{T10: T10{T7: T7{Gen: lib2.Gen[int]{}}}, T1: ptr(lib2.T1{})}, S3: lib3.S3{}})
	show("*T21", ptr(T21{T16: T16{T10: T10{T7: T7{Gen: lib2.Gen[int]{}}}, T1: ptr(lib2.T1{})}, S3: lib3.S3{}}))
	show("T22", T22{HoldP: ptr(lib2.HoldP{}), T17: T17{S3: lib3.S3{}, MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}})
	show("*T22", ptr(T22{HoldP: ptr(lib2.HoldP{}), T17: T17{S3: lib3.S3{}, MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}))
	show("T23", T23{T11: T11{T6: T6{BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}}), Hold: ptr(lib2.Hold{}), F: lib2.T1{Z: 5}}}})
	show("*T23", ptr(T23{T11: T11{T6: T6{BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}}), Hold: ptr(lib2.Hold{}), F: lib2.T1{Z: 5}}}}))
	show("T24", T24{M1: ptr(lib2.M1{})})
	show("*T24", ptr(T24{M1: ptr(lib2.M1{})}))
	show("T25", T25{T16: T16{T10: T10{T7: T7{Gen: lib2.Gen[int]{}}}, T1: ptr(lib2.T1{})}})
	show("*T25", ptr(T25{T16: T16{T10: T10{T7: T7{Gen: lib2.Gen[int]{}}}, T1: ptr(lib2.T1{})}}))
	show("T26", T26{T18: T18{MidP: lib3.MidP{P1: &lib2.P1{}}}})
	show("*T26", ptr(T26{T18: T18{MidP: lib3.MidP{P1: &lib2.P1{}}}}))
	show("T27", T27{T22: ptr(T22{HoldP: ptr(lib2.HoldP{}), T17: T17{S3: lib3.S3{}, MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}), M1: lib2.M1{}})
	show("*T27", ptr(T27{T22: ptr(T22{HoldP: ptr(lib2.HoldP{}), T17: T17{S3: lib3.S3{}, MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}), M1: lib2.M1{}}))
	show("T28", T28{T24: T24{M1: ptr(lib2.M1{})}})
	show("*T28", ptr(T28{T24: T24{M1: ptr(lib2.M1{})}}))
	show("T29", T29(T22{HoldP: ptr(lib2.HoldP{}), T17: T17{S3: lib3.S3{}, MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}))
	show("*T29", ptr(T29(T22{HoldP: ptr(lib2.HoldP{}), T17: T17{S3: lib3.S3{}, MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}})))
	show("T30", T30{BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}})
	show("*T30", ptr(T30{BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}}))
	show("T31", T31{Str: lib2.Str("q"), T21: T21{T16: T16{T10: T10{T7: T7{Gen: lib2.Gen[int]{}}}, T1: ptr(lib2.T1{})}, S3: lib3.S3{}}, B: lib2.M1{}})
	show("*T31", ptr(T31{Str: lib2.Str("q"), T21: T21{T16: T16{T10: T10{T7: T7{Gen: lib2.Gen[int]{}}}, T1: ptr(lib2.T1{})}, S3: lib3.S3{}}, B: lib2.M1{}}))
	show("T32", T32(T25{T16: T16{T10: T10{T7: T7{Gen: lib2.Gen[int]{}}}, T1: ptr(lib2.T1{})}}))
	show("*T32", ptr(T32(T25{T16: T16{T10: T10{T7: T7{Gen: lib2.Gen[int]{}}}, T1: ptr(lib2.T1{})}})))
	show("T33", T33{T27: T27{T22: ptr(T22{HoldP: ptr(lib2.HoldP{}), T17: T17{S3: lib3.S3{}, MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}), M1: lib2.M1{}}, T1: ptr(lib2.T1{}), Mid: ptr(lib3.Mid{})})
	show("*T33", ptr(T33{T27: T27{T22: ptr(T22{HoldP: ptr(lib2.HoldP{}), T17: T17{S3: lib3.S3{}, MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}), M1: lib2.M1{}}, T1: ptr(lib2.T1{}), Mid: ptr(lib3.Mid{})}))
	show("T34", T34{T31: ptr(T31{Str: lib2.Str("q"), T21: T21{T16: T16{T10: T10{T7: T7{Gen: lib2.Gen[int]{}}}, T1: ptr(lib2.T1{})}, S3: lib3.S3{}}, B: lib2.M1{}}), A: lib2.V1{N: "if"}})
	show("*T34", ptr(T34{T31: ptr(T31{Str: lib2.Str("q"), T21: T21{T16: T16{T10: T10{T7: T7{Gen: lib2.Gen[int]{}}}, T1: ptr(lib2.T1{})}, S3: lib3.S3{}}, B: lib2.M1{}}), A: lib2.V1{N: "if"}}))
	show("T35", T35{T23: T23{T11: T11{T6: T6{BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}}), Hold: ptr(lib2.Hold{}), F: lib2.T1{Z: 5}}}}, Gen: lib2.Gen[int]{}})
	show("*T35", ptr(T35{T23: T23{T11: T11{T6: T6{BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}}), Hold: ptr(lib2.Hold{}), F: lib2.T1{Z: 5}}}}, Gen: lib2.Gen[int]{}}))
	show("T36", T36{})
	show("*T36", ptr(T36{}))
	show("T37", T37(T17{S3: lib3.S3{}, MidP: lib3.MidP{P1: &lib2.P1{}}}))
	show("*T37", ptr(T37(T17{S3: lib3.S3{}, MidP: lib3.MidP{P1: &lib2.P1{}}})))
	show("T38", T38{Gen: lib2.Gen[int]{}, A: lib2.V1{N: "if"}})
	show("*T38", ptr(T38{Gen: lib2.Gen[int]{}, A: lib2.V1{N: "if"}}))
	show("T39", T39{Str: lib2.Str("q"), T34: ptr(T34{T31: ptr(T31{Str: lib2.Str("q"), T21: T21{T16: T16{T10: T10{T7: T7{Gen: lib2.Gen[int]{}}}, T1: ptr(lib2.T1{})}, S3: lib3.S3{}}, B: lib2.M1{}}), A: lib2.V1{N: "if"}})})
	show("*T39", ptr(T39{Str: lib2.Str("q"), T34: ptr(T34{T31: ptr(T31{Str: lib2.Str("q"), T21: T21{T16: T16{T10: T10{T7: T7{Gen: lib2.Gen[int]{}}}, T1: ptr(lib2.T1{})}, S3: lib3.S3{}}, B: lib2.M1{}}), A: lib2.V1{N: "if"}})}))
	show("T40", T40{T1: lib2.T1{}})
	show("*T40", ptr(T40{T1: lib2.T1{}}))
	show("T41", T41(T22{HoldP: ptr(lib2.HoldP{}), T17: T17{S3: lib3.S3{}, MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}))
	show("*T41", ptr(T41(T22{HoldP: ptr(lib2.HoldP{}), T17: T17{S3: lib3.S3{}, MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}})))
	show("T42", T42{T1: lib2.T1{}})
	show("*T42", ptr(T42{T1: lib2.T1{}}))
	show("T43", T43{S3: lib3.S3{}})
	show("*T43", ptr(T43{S3: lib3.S3{}}))
	show("T44", T44{T35: T35{T23: T23{T11: T11{T6: T6{BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}}), Hold: ptr(lib2.Hold{}), F: lib2.T1{Z: 5}}}}, Gen: lib2.Gen[int]{}}, T33: T33{T27: T27{T22: ptr(T22{HoldP: ptr(lib2.HoldP{}), T17: T17{S3: lib3.S3{}, MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}), M1: lib2.M1{}}, T1: ptr(lib2.T1{}), Mid: ptr(lib3.Mid{})}, T43: T43{S3: lib3.S3{}}})
	show("*T44", ptr(T44{T35: T35{T23: T23{T11: T11{T6: T6{BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}}), Hold: ptr(lib2.Hold{}), F: lib2.T1{Z: 5}}}}, Gen: lib2.Gen[int]{}}, T33: T33{T27: T27{T22: ptr(T22{HoldP: ptr(lib2.HoldP{}), T17: T17{S3: lib3.S3{}, MidP: lib3.MidP{P1: &lib2.P1{}}}, A: lib2.V1{N: "if"}}), M1: lib2.M1{}}, T1: ptr(lib2.T1{}), Mid: ptr(lib3.Mid{})}, T43: T43{S3: lib3.S3{}}}))
}
