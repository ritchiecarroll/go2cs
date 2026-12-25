package main

import (
	"fmt"
	"sb4/lib2"
	"sb4/lib3"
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
	lib2.Str
	lib2.F
}

func (r T0) seal() string { return "own0" }

type T1 struct {
	lib3.Wrap
	lib2.B
}

type T2 struct {
	lib2.HoldP
	lib2.B
}

type T3 struct {
	*lib3.S3
}

type T4 struct {
	lib2.M1
}

type T5 struct {
	lib3.Mid
	*T2
	x5 int
}

type T6 struct {
	*lib2.M1
	x6 int
}

type T7 struct {
	*lib2.HoldP
}

type T8 struct {
	T4
	*T3
	*lib3.MidP
	lib2.A
	x8 int
}

type T9 struct {
	lib3.Mid
	lib2.B
	x9 int
}

type T10 struct {
	lib2.V1
	x10 int
}

type T11 struct {
	*T0
}

func (r T11) Dec() string { return "ownd11" }

type T12 struct {
	lib2.Hold
	T11
	x12 int
}

type T13 struct {
	*lib2.P1
}

type T14 struct {
	lib2.Both
	*lib2.P1
}

type T15 struct {
	T3
	lib2.F
}

type T16 struct {
	*lib2.HoldP
	*lib2.BothP
}

type T17 struct {
	lib3.MidP
}

type T18 struct {
	*lib2.Gen[int]
}

type T19 struct {
	T18
	lib3.MidP
}

type T20 struct {
	*T9
	lib2.BothP
	x20 int
}

type T21 struct {
	T16
}

type T22 struct {
	lib2.HoldP
	x22 int
}

type T23 struct {
	lib2.Both
	*lib2.HoldP
}

type T24 struct {
	*lib2.V1
	T20
}

type T25 T2

type T26 struct {
	*lib2.M1
}

type T27 struct {
	*lib3.Wrap
	lib2.T1
}

type T28 struct {
	lib2.M1
	lib2.HoldP
}

func (r T28) seal() string { return "own28" }

type T29 struct {
	lib2.Hold
}

func (r T29) mark() {}

type T30 struct {
	T24
}

type T31 struct {
	lib2.Both
	lib3.Mid
}

type T32 struct {
	T23
}

type T33 struct {
	*lib3.Wrap
	T31
}

type T34 struct {
	*lib2.Hold
	*lib3.S3
}

type T35 struct {
	lib3.MidP
}

func (r T35) seal() string { return "own35" }

type T36 struct {
	T35
	x36 int
}

func (r *T36) Dec() string { return "ownd36" }

type T37 struct {
	T35
	x37 int
}

type T38 struct {
	lib3.Mid
	T34
	*T31
	x38 int
}

type T39 struct {
	T27
	lib3.Wrap
}

func main() {
	show("T0", T0{Str: lib2.Str("q"), F: lib2.T1{Z: 5}})
	show("*T0", ptr(T0{Str: lib2.Str("q"), F: lib2.T1{Z: 5}}))
	show("T1", T1{Wrap: lib3.Wrap{}, B: lib2.M1{}})
	show("*T1", ptr(T1{Wrap: lib3.Wrap{}, B: lib2.M1{}}))
	show("T2", T2{HoldP: lib2.HoldP{}, B: lib2.M1{}})
	show("*T2", ptr(T2{HoldP: lib2.HoldP{}, B: lib2.M1{}}))
	show("T3", T3{S3: ptr(lib3.S3{})})
	show("*T3", ptr(T3{S3: ptr(lib3.S3{})}))
	show("T4", T4{M1: lib2.M1{}})
	show("*T4", ptr(T4{M1: lib2.M1{}}))
	show("T5", T5{Mid: lib3.Mid{}, T2: ptr(T2{HoldP: lib2.HoldP{}, B: lib2.M1{}})})
	show("*T5", ptr(T5{Mid: lib3.Mid{}, T2: ptr(T2{HoldP: lib2.HoldP{}, B: lib2.M1{}})}))
	show("T6", T6{M1: ptr(lib2.M1{})})
	show("*T6", ptr(T6{M1: ptr(lib2.M1{})}))
	show("T7", T7{HoldP: ptr(lib2.HoldP{})})
	show("*T7", ptr(T7{HoldP: ptr(lib2.HoldP{})}))
	show("T8", T8{T4: T4{M1: lib2.M1{}}, T3: ptr(T3{S3: ptr(lib3.S3{})}), MidP: ptr(lib3.MidP{P1: &lib2.P1{}}), A: lib2.V1{N: "if"}})
	show("*T8", ptr(T8{T4: T4{M1: lib2.M1{}}, T3: ptr(T3{S3: ptr(lib3.S3{})}), MidP: ptr(lib3.MidP{P1: &lib2.P1{}}), A: lib2.V1{N: "if"}}))
	show("T9", T9{Mid: lib3.Mid{}, B: lib2.M1{}})
	show("*T9", ptr(T9{Mid: lib3.Mid{}, B: lib2.M1{}}))
	show("T10", T10{V1: lib2.V1{N: "v"}})
	show("*T10", ptr(T10{V1: lib2.V1{N: "v"}}))
	show("T11", T11{T0: ptr(T0{Str: lib2.Str("q"), F: lib2.T1{Z: 5}})})
	show("*T11", ptr(T11{T0: ptr(T0{Str: lib2.Str("q"), F: lib2.T1{Z: 5}})}))
	show("T12", T12{Hold: lib2.Hold{}, T11: T11{T0: ptr(T0{Str: lib2.Str("q"), F: lib2.T1{Z: 5}})}})
	show("*T12", ptr(T12{Hold: lib2.Hold{}, T11: T11{T0: ptr(T0{Str: lib2.Str("q"), F: lib2.T1{Z: 5}})}}))
	show("T13", T13{P1: ptr(lib2.P1{})})
	show("*T13", ptr(T13{P1: ptr(lib2.P1{})}))
	show("T14", T14{Both: lib2.Both{}, P1: ptr(lib2.P1{})})
	show("*T14", ptr(T14{Both: lib2.Both{}, P1: ptr(lib2.P1{})}))
	show("T15", T15{T3: T3{S3: ptr(lib3.S3{})}, F: lib2.T1{Z: 5}})
	show("*T15", ptr(T15{T3: T3{S3: ptr(lib3.S3{})}, F: lib2.T1{Z: 5}}))
	show("T16", T16{HoldP: ptr(lib2.HoldP{}), BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}})})
	show("*T16", ptr(T16{HoldP: ptr(lib2.HoldP{}), BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}})}))
	show("T17", T17{MidP: lib3.MidP{P1: &lib2.P1{}}})
	show("*T17", ptr(T17{MidP: lib3.MidP{P1: &lib2.P1{}}}))
	show("T18", T18{Gen: ptr(lib2.Gen[int]{})})
	show("*T18", ptr(T18{Gen: ptr(lib2.Gen[int]{})}))
	show("T19", T19{T18: T18{Gen: ptr(lib2.Gen[int]{})}, MidP: lib3.MidP{P1: &lib2.P1{}}})
	show("*T19", ptr(T19{T18: T18{Gen: ptr(lib2.Gen[int]{})}, MidP: lib3.MidP{P1: &lib2.P1{}}}))
	show("T20", T20{T9: ptr(T9{Mid: lib3.Mid{}, B: lib2.M1{}}), BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}})
	show("*T20", ptr(T20{T9: ptr(T9{Mid: lib3.Mid{}, B: lib2.M1{}}), BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}}))
	show("T21", T21{T16: T16{HoldP: ptr(lib2.HoldP{}), BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}})}})
	show("*T21", ptr(T21{T16: T16{HoldP: ptr(lib2.HoldP{}), BothP: ptr(lib2.BothP{V1: &lib2.V1{N: "i"}})}}))
	show("T22", T22{HoldP: lib2.HoldP{}})
	show("*T22", ptr(T22{HoldP: lib2.HoldP{}}))
	show("T23", T23{Both: lib2.Both{}, HoldP: ptr(lib2.HoldP{})})
	show("*T23", ptr(T23{Both: lib2.Both{}, HoldP: ptr(lib2.HoldP{})}))
	show("T24", T24{V1: ptr(lib2.V1{N: "v"}), T20: T20{T9: ptr(T9{Mid: lib3.Mid{}, B: lib2.M1{}}), BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}}})
	show("*T24", ptr(T24{V1: ptr(lib2.V1{N: "v"}), T20: T20{T9: ptr(T9{Mid: lib3.Mid{}, B: lib2.M1{}}), BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}}}))
	show("T25", T25(T2{HoldP: lib2.HoldP{}, B: lib2.M1{}}))
	show("*T25", ptr(T25(T2{HoldP: lib2.HoldP{}, B: lib2.M1{}})))
	show("T26", T26{M1: ptr(lib2.M1{})})
	show("*T26", ptr(T26{M1: ptr(lib2.M1{})}))
	show("T27", T27{Wrap: ptr(lib3.Wrap{}), T1: lib2.T1{}})
	show("*T27", ptr(T27{Wrap: ptr(lib3.Wrap{}), T1: lib2.T1{}}))
	show("T28", T28{M1: lib2.M1{}, HoldP: lib2.HoldP{}})
	show("*T28", ptr(T28{M1: lib2.M1{}, HoldP: lib2.HoldP{}}))
	show("T29", T29{Hold: lib2.Hold{}})
	show("*T29", ptr(T29{Hold: lib2.Hold{}}))
	show("T30", T30{T24: T24{V1: ptr(lib2.V1{N: "v"}), T20: T20{T9: ptr(T9{Mid: lib3.Mid{}, B: lib2.M1{}}), BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}}}})
	show("*T30", ptr(T30{T24: T24{V1: ptr(lib2.V1{N: "v"}), T20: T20{T9: ptr(T9{Mid: lib3.Mid{}, B: lib2.M1{}}), BothP: lib2.BothP{V1: &lib2.V1{N: "i"}}}}}))
	show("T31", T31{Both: lib2.Both{}, Mid: lib3.Mid{}})
	show("*T31", ptr(T31{Both: lib2.Both{}, Mid: lib3.Mid{}}))
	show("T32", T32{T23: T23{Both: lib2.Both{}, HoldP: ptr(lib2.HoldP{})}})
	show("*T32", ptr(T32{T23: T23{Both: lib2.Both{}, HoldP: ptr(lib2.HoldP{})}}))
	show("T33", T33{Wrap: ptr(lib3.Wrap{}), T31: T31{Both: lib2.Both{}, Mid: lib3.Mid{}}})
	show("*T33", ptr(T33{Wrap: ptr(lib3.Wrap{}), T31: T31{Both: lib2.Both{}, Mid: lib3.Mid{}}}))
	show("T34", T34{Hold: ptr(lib2.Hold{}), S3: ptr(lib3.S3{})})
	show("*T34", ptr(T34{Hold: ptr(lib2.Hold{}), S3: ptr(lib3.S3{})}))
	show("T35", T35{MidP: lib3.MidP{P1: &lib2.P1{}}})
	show("*T35", ptr(T35{MidP: lib3.MidP{P1: &lib2.P1{}}}))
	show("T36", T36{T35: T35{MidP: lib3.MidP{P1: &lib2.P1{}}}})
	show("*T36", ptr(T36{T35: T35{MidP: lib3.MidP{P1: &lib2.P1{}}}}))
	show("T37", T37{T35: T35{MidP: lib3.MidP{P1: &lib2.P1{}}}})
	show("*T37", ptr(T37{T35: T35{MidP: lib3.MidP{P1: &lib2.P1{}}}}))
	show("T38", T38{Mid: lib3.Mid{}, T34: T34{Hold: ptr(lib2.Hold{}), S3: ptr(lib3.S3{})}, T31: ptr(T31{Both: lib2.Both{}, Mid: lib3.Mid{}})})
	show("*T38", ptr(T38{Mid: lib3.Mid{}, T34: T34{Hold: ptr(lib2.Hold{}), S3: ptr(lib3.S3{})}, T31: ptr(T31{Both: lib2.Both{}, Mid: lib3.Mid{}})}))
	show("T39", T39{T27: T27{Wrap: ptr(lib3.Wrap{}), T1: lib2.T1{}}, Wrap: lib3.Wrap{}})
	show("*T39", ptr(T39{T27: T27{Wrap: ptr(lib3.Wrap{}), T1: lib2.T1{}}, Wrap: lib3.Wrap{}}))
}
