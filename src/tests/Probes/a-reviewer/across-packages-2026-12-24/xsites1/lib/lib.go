// The types, their methods and their constants.
package lib

import "fmt"

type Str string
type B bool
type Dur int64
type N int
type P struct{ X, Y int }

func (n N) String() string { return fmt.Sprint("N", int(n)) }

const Cs = "cs"
const Cst Str = "cst"
const C8 byte = 8
const Cb = true
const Ci = 12
const Cf = 1.5
const Cr = 'c'
const Sec Dur = 1000

type T struct {
	ID  int
	Log *[]string
	D   chan bool
}

type G[X any] struct {
	ID  int
	Log *[]string
	D   chan bool
}

type IM interface {
	Mb(v ...byte)
	Many(v ...any)
	Ms(v ...Str)
	Mfix(a0 byte, a1 Str, a2 B, a3 float64, a4 any)
}

func Sh(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case *int:
		if x == nil {
			return "*int:nil"
		}
		return fmt.Sprint("*int:", *x)
	case func() int:
		if x == nil {
			return "func:nil"
		}
		return fmt.Sprint("func:", x())
	case []int:
		return fmt.Sprintf("[]int:%v:%v", x, x == nil)
	case map[string]int:
		return fmt.Sprintf("map:%v:%v", x, x == nil)
	case error:
		return "error:" + x.Error()
	}
	return fmt.Sprintf("%T:%v", v, v)
}

func rec(log *[]string, d chan bool, name string, id int, s string) {
	*log = append(*log, fmt.Sprintf("%s#%d %s", name, id, s))
	if d != nil {
		d <- true
	}
}

func MkT(id int, log *[]string, d chan bool) T { return T{ID: id, Log: log, D: d} }
func Two() (int, int64)                        { return 21, 22 }
func Bytes3() (byte, byte, byte)               { return 1, 2, 3 }
func Mix3() (uint8, Str, B)                    { return 4, "m", true }

func (t T) M16v(a0 int8, a1 uint8, a2 int16, a3 uint16, a4 int32, a5 uint32, a6 int64, a7 uint64, a8 float32, a9 float64, a10 Str, a11 B, a12 rune, a13 byte, a14 Dur, v ...uint16) {
	s := Sh(a0) + " " + Sh(a1) + " " + Sh(a2) + " " + Sh(a3) + " " + Sh(a4) + " " + Sh(a5) + " " + Sh(a6) + " " + Sh(a7) + " " + Sh(a8) + " " + Sh(a9) + " " + Sh(a10) + " " + Sh(a11) + " " + Sh(a12) + " " + Sh(a13) + " " + Sh(a14)
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(t.Log, t.D, "M16v", t.ID, s)
}

func (t T) M17(a0 int8, a1 uint8, a2 int16, a3 uint16, a4 int32, a5 uint32, a6 int64, a7 uint64, a8 float32, a9 float64, a10 Str, a11 B, a12 rune, a13 byte, a14 Dur, a15 any, a16 *int) {
	s := Sh(a0) + " " + Sh(a1) + " " + Sh(a2) + " " + Sh(a3) + " " + Sh(a4) + " " + Sh(a5) + " " + Sh(a6) + " " + Sh(a7) + " " + Sh(a8) + " " + Sh(a9) + " " + Sh(a10) + " " + Sh(a11) + " " + Sh(a12) + " " + Sh(a13) + " " + Sh(a14) + " " + Sh(a15) + " " + Sh(a16)
	rec(t.Log, t.D, "M17", t.ID, s)
}

func (t T) Many(v ...any) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(t.Log, t.D, "Many", t.ID, s)
}

func (t T) Marr(v ...[2]byte) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(t.Log, t.D, "Marr", t.ID, s)
}

func (t T) Mb(v ...byte) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(t.Log, t.D, "Mb", t.ID, s)
}

func (t T) Mbool(a0 B, v ...B) {
	s := Sh(a0)
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(t.Log, t.D, "Mbool", t.ID, s)
}

func (t T) Mcx(v ...complex64) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(t.Log, t.D, "Mcx", t.ID, s)
}

func (t T) Mdur(a0 Dur, v ...Dur) {
	s := Sh(a0)
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(t.Log, t.D, "Mdur", t.ID, s)
}

func (t T) Merr(v ...error) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(t.Log, t.D, "Merr", t.ID, s)
}

func (t T) Mf(a0 float32, v ...float64) {
	s := Sh(a0)
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(t.Log, t.D, "Mf", t.ID, s)
}

func (t T) Mfix(a0 byte, a1 Str, a2 B, a3 float64, a4 any) {
	s := Sh(a0) + " " + Sh(a1) + " " + Sh(a2) + " " + Sh(a3) + " " + Sh(a4)
	rec(t.Log, t.D, "Mfix", t.ID, s)
}

func (t T) Mfn(v ...func() int) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(t.Log, t.D, "Mfn", t.ID, s)
}

func (t T) Mi(a0 int, v ...int64) {
	s := Sh(a0)
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(t.Log, t.D, "Mi", t.ID, s)
}

func (t T) Mif(v ...fmt.Stringer) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(t.Log, t.D, "Mif", t.ID, s)
}

func (t T) Mm(v ...map[string]int) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(t.Log, t.D, "Mm", t.ID, s)
}

func (t T) Mmix(a0 uint8, a1 Str, a2 B, a3 float32, a4 *int, a5 any, v ...uint16) {
	s := Sh(a0) + " " + Sh(a1) + " " + Sh(a2) + " " + Sh(a3) + " " + Sh(a4) + " " + Sh(a5)
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(t.Log, t.D, "Mmix", t.ID, s)
}

func (t T) Mmix3(a0 uint8, a1 Str, a2 B) {
	s := Sh(a0) + " " + Sh(a1) + " " + Sh(a2)
	rec(t.Log, t.D, "Mmix3", t.ID, s)
}

func (t T) Mp(v ...*int) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(t.Log, t.D, "Mp", t.ID, s)
}

func (t T) Mrune(a0 rune, v ...rune) {
	s := Sh(a0)
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(t.Log, t.D, "Mrune", t.ID, s)
}

func (t T) Ms(v ...Str) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(t.Log, t.D, "Ms", t.ID, s)
}

func (t T) Msl(v ...[]int) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(t.Log, t.D, "Msl", t.ID, s)
}

func (t T) Mst(v ...P) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(t.Log, t.D, "Mst", t.ID, s)
}

func (t T) Mstr(a0 Str, a1 string, v ...string) {
	s := Sh(a0) + " " + Sh(a1)
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(t.Log, t.D, "Mstr", t.ID, s)
}

func (g G[X]) M(a0 X, v ...X) {
	s := Sh(a0)
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(g.Log, g.D, "GM", g.ID, s)
}

func (r Str) Rec(log *[]string, d chan bool, v ...byte) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(log, d, "Rec:"+string(r), 0, s)
}

func (r Str) RecS(log *[]string, d chan bool, a0 Str, v ...Str) {
	s := Sh(a0)
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + Sh(e)
	}
	s += "]"
	rec(log, d, "RecS:"+string(r), 0, s)
}

type Rec struct {
	F8   byte
	FI   int
	F64  int64
	FF32 float32
	FF   float64
	FS   Str
	Fstr string
	FB   B
	FR   rune
	FU16 uint16
	FD   Dur
	FC   complex64
	FA   any
	FP   *int
	FSl  []int
	FM   map[string]int
	FFn  func() int
	FSt  fmt.Stringer
	FE   error
}

type P2 struct {
	A byte
	S Str
	D Dur
	X any
	F float32
}
