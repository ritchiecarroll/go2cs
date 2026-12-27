package main

import (
	"fmt"

	"example.com/as1/lib"
)

type mine struct{ lib.V }
type S struct {
	lib.Far
	mine
}
type said string

func (s said) W() string      { return "said" }
func (s said) Decode() string { return "said" }

type T struct{ lib.K }
type TP struct{ *lib.K }
type U struct{ lib.J }
type wer interface{ W() string }
type decoder interface{ Decode() string }

func main() {
	s := S{Far: lib.Far{Near: lib.Near{Decoder: said("x")}}}
	_, a := any(s).(lib.Decoder)
	_, b := any(&s).(lib.Decoder)
	_, c := any(s).(decoder)
	fmt.Println("83", s.Decode(), a, b, c)
	t := T{lib.NewK(said("t"))}
	k := lib.NewK(said("t"))
	_, a = any(t).(lib.Wer)
	_, b = any(&t).(lib.Wer)
	_, c = any(TP{&k}).(lib.Wer)
	_, d := any(k).(lib.Wer)
	_, e := any(t).(wer)
	fmt.Println("87", t.W(), a, b, c, d, e)
	u := U{lib.J{Ptr: &lib.Ptr{}}}
	_, a = any(u).(lib.Wer)
	_, b = any(&u).(lib.Wer)
	_, c = any(u.J).(lib.Wer)
	fmt.Println("87 pointer", u.W(), a, b, c)
}
