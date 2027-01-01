package lib

import "fmt"

type L0 struct{ N int }

func (x L0) m() string { return fmt.Sprint("L0", x.N) }
func (x L0) M() string { return fmt.Sprint("L0", x.N) }

type L1 struct{ N int }

func (x *L1) m() string { return fmt.Sprint("L1", x.N) }
func (x *L1) M() string { return fmt.Sprint("L1", x.N) }

type L2 struct{ N int }

func (x L2) m() string { return fmt.Sprint("L2", x.N) }
func (x L2) M() string { return fmt.Sprint("L2", x.N) }

type L3 struct{ N int }

func (x *L3) m() string { return fmt.Sprint("L3", x.N) }
func (x *L3) M() string { return fmt.Sprint("L3", x.N) }

type L4 struct{ N int }

func (x L4) m() string { return fmt.Sprint("L4", x.N) }
func (x L4) M() string { return fmt.Sprint("L4", x.N) }

type L5 struct{ N int }

func (x *L5) m() string { return fmt.Sprint("L5", x.N) }
func (x *L5) M() string { return fmt.Sprint("L5", x.N) }

type L6 struct{ N int }
type L7 struct{ N int }
type E0 struct {
	L0
	L6
}
type E1 struct{ L3 }

func (E1) m() string { return "own E1" }
func (E1) M() string { return "own E1" }

type E2 struct {
	E0
	L3
}

func (E2) m() string { return "own E2" }
func (E2) M() string { return "own E2" }

type E3 struct {
	*L4
	*L0
}
type E4 struct{ *E0 }
type E5 struct{ L6 }
type E6 struct {
	E3
	L2
}
type E7 struct {
	L0
	E3
}

func (E7) m() string { return "own E7" }
func (E7) M() string { return "own E7" }

type Mer interface {
	m() string
	M() string
}
type hasm interface{ m() string }
type HasM interface{ M() string }
type I0 struct{ Mer }
type I1 struct {
	I0
	X int
}

func Small(v any) (r string) {
	defer func() {
		if e := recover(); e != nil {
			r = "panic"
		}
	}()
	if x, ok := v.(hasm); ok {
		return x.m()
	}
	return "no"
}
func Big(v any) (r string) {
	defer func() {
		if e := recover(); e != nil {
			r = "panic"
		}
	}()
	if x, ok := v.(HasM); ok {
		return x.M()
	}
	return "no"
}
func New() Mer { return L0{77} }

type F0 struct {
	m int
	M int
}
