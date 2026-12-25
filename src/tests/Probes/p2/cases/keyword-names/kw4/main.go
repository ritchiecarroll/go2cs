package main

import "fmt"

type I interface {
	Name() string
	sealed(n int) string
	lock() *V
	is(ref string, out ...int) (int, error)
}
type J interface {
	Name() string
	sealed(n int) string
}
type K interface{ sealed(n int) string }

type V struct{ N string }

func (v V) Name() string                           { return "v" + v.N }
func (v V) sealed(n int) string                    { return fmt.Sprint(v.N, " sealed ", n) }
func (v V) lock() *V                               { return &V{v.N + "+"} }
func (v V) is(ref string, out ...int) (int, error) { return len(ref) + len(out), nil }

type P struct{ N int }

func (p *P) Name() string        { p.N++; return fmt.Sprint("p", p.N) }
func (p *P) sealed(n int) string { p.N += n; return fmt.Sprint("p sealed ", p.N) }
func (p *P) lock() *V            { p.N++; return &V{fmt.Sprint(p.N)} }
func (p *P) is(ref string, out ...int) (int, error) {
	p.N++
	return p.N, fmt.Errorf("p %s %v", ref, out)
}

type G[T any] struct{ X T }

func (g G[T]) Name() string                           { return "g" }
func (g G[T]) sealed(n int) string                    { return fmt.Sprint(g.X, " sealed ", n) }
func (g *G[T]) lock() *V                              { return &V{fmt.Sprint(g.X)} }
func (g G[T]) is(ref string, out ...int) (int, error) { return len(ref), nil }

type D V

func (d D) sealed(n int) string { return "d sealed" }

type hasK struct{ K }
type named struct{}

func (named) Name() string { return "named" }

type EI struct {
	I
}

type EJ struct {
	J
}

type EV struct {
	V
}

type EPV struct {
	*V
}

type EP struct {
	P
}

type EPP struct {
	*P
}

type DI struct {
	EI
}

type DPI struct {
	*EI
}

type DV struct {
	EV
}

type DP struct {
	EP
}

type DPP struct {
	*EPP
}

type DPV struct {
	*EV
}

type GI[T any] struct {
	I
	X T
}

type GV[T any] struct {
	V
	X T
}

type GP[T any] struct {
	*P
	X T
}

type EG struct {
	G[int]
}

type EPG struct {
	*G[string]
}

type GG[T any] struct {
	G[T]
}

type MK struct {
	K
	named
}

type MKD struct {
	hasK
	named
}

type MKP struct {
	*hasK
	*named
}

type GMK[T any] struct {
	K
	named
	X T
}

type DGI struct {
	GI[int]
}

type DPGI struct {
	*GI[int]
}

type OI struct {
	I
}

func (OI) sealed(n int) string { return "own" }

type OPI struct {
	I
}

func (*OPI) sealed(n int) string { return "own p" }

func show(name string, v any) {
	fmt.Print(name)
	if i, ok := v.(I); ok {
		n, err := i.is("ab", 1, 2, 3)
		fmt.Print(" I ", i.Name(), " ", i.sealed(1), " ", i.lock().N, " ", n, " ", err)
	}
	if j, ok := v.(J); ok {
		fmt.Print(" J ", j.Name(), " ", j.sealed(2))
	}
	if k, ok := v.(K); ok {
		f := k.sealed
		fmt.Print(" K ", f(3))
	}
	if k, ok := v.(interface{ sealed(int) string }); ok {
		fmt.Print(" L ", k.sealed(4))
	}
	fmt.Println()
}
func useJ(name string, js ...J) {
	fmt.Print(name)
	for _, j := range js {
		fmt.Print(" ", j.Name(), " ", j.sealed(5))
	}
	fmt.Println()
}

func main() {
	show("V", V{"0"})
	show("*V", &V{"0"})
	show("*P", &P{})
	show("*G", &G[int]{1})
	show("G", G[int]{1})
	show("D", D{"d"})
	show("*D", &D{"d"})
	show("EI", EI{V{"i"}})
	show("*EI", &EI{V{"i"}})
	useJ("EI", EI{V{"i"}}, &EI{V{"i"}})
	show("EJ", EJ{V{"j"}})
	show("*EJ", &EJ{V{"j"}})
	useJ("EJ", EJ{V{"j"}}, &EJ{V{"j"}})
	show("EV", EV{V{"e"}})
	show("*EV", &EV{V{"e"}})
	useJ("EV", EV{V{"e"}}, &EV{V{"e"}})
	show("EPV", EPV{&V{"pv"}})
	show("*EPV", &EPV{&V{"pv"}})
	useJ("EPV", EPV{&V{"pv"}}, &EPV{&V{"pv"}})
	show("EP", EP{P{1}})
	show("*EP", &EP{P{1}})
	useJ("EP", &EP{P{1}})
	show("EPP", EPP{&P{10}})
	show("*EPP", &EPP{&P{10}})
	useJ("EPP", EPP{&P{10}}, &EPP{&P{10}})
	show("DI", DI{EI{V{"di"}}})
	show("*DI", &DI{EI{V{"di"}}})
	useJ("DI", DI{EI{V{"di"}}}, &DI{EI{V{"di"}}})
	show("DPI", DPI{&EI{V{"dpi"}}})
	show("*DPI", &DPI{&EI{V{"dpi"}}})
	useJ("DPI", DPI{&EI{V{"dpi"}}}, &DPI{&EI{V{"dpi"}}})
	show("DV", DV{EV{V{"dv"}}})
	show("*DV", &DV{EV{V{"dv"}}})
	useJ("DV", DV{EV{V{"dv"}}}, &DV{EV{V{"dv"}}})
	show("DP", DP{EP{P{3}}})
	show("*DP", &DP{EP{P{3}}})
	useJ("DP", &DP{EP{P{3}}})
	show("DPP", DPP{&EPP{&P{20}}})
	show("*DPP", &DPP{&EPP{&P{20}}})
	useJ("DPP", DPP{&EPP{&P{20}}}, &DPP{&EPP{&P{20}}})
	show("DPV", DPV{&EV{V{"x"}}})
	show("*DPV", &DPV{&EV{V{"x"}}})
	useJ("DPV", DPV{&EV{V{"x"}}}, &DPV{&EV{V{"x"}}})
	show("GI[int]", GI[int]{V{"gi"}, 1})
	show("*GI[int]", &GI[int]{V{"gi"}, 1})
	useJ("GI[int]", GI[int]{V{"gi"}, 1}, &GI[int]{V{"gi"}, 1})
	show("GV[int]", GV[int]{V{"gv"}, 1})
	show("*GV[int]", &GV[int]{V{"gv"}, 1})
	useJ("GV[int]", GV[int]{V{"gv"}, 1}, &GV[int]{V{"gv"}, 1})
	show("GP[int]", GP[int]{&P{30}, 1})
	show("*GP[int]", &GP[int]{&P{30}, 1})
	useJ("GP[int]", GP[int]{&P{30}, 1}, &GP[int]{&P{30}, 1})
	show("EG", EG{G[int]{4}})
	show("*EG", &EG{G[int]{4}})
	useJ("EG", EG{G[int]{4}}, &EG{G[int]{4}})
	show("EPG", EPG{&G[string]{"s"}})
	show("*EPG", &EPG{&G[string]{"s"}})
	useJ("EPG", EPG{&G[string]{"s"}}, &EPG{&G[string]{"s"}})
	show("GG[int]", GG[int]{G[int]{5}})
	show("*GG[int]", &GG[int]{G[int]{5}})
	useJ("GG[int]", GG[int]{G[int]{5}}, &GG[int]{G[int]{5}})
	show("MK", MK{V{"mk"}, named{}})
	show("*MK", &MK{V{"mk"}, named{}})
	useJ("MK", MK{V{"mk"}, named{}}, &MK{V{"mk"}, named{}})
	show("MKD", MKD{hasK{V{"mkd"}}, named{}})
	show("*MKD", &MKD{hasK{V{"mkd"}}, named{}})
	useJ("MKD", MKD{hasK{V{"mkd"}}, named{}}, &MKD{hasK{V{"mkd"}}, named{}})
	show("MKP", MKP{&hasK{&P{40}}, &named{}})
	show("*MKP", &MKP{&hasK{&P{40}}, &named{}})
	useJ("MKP", MKP{&hasK{&P{40}}, &named{}}, &MKP{&hasK{&P{40}}, &named{}})
	show("GMK[int]", GMK[int]{V{"gmk"}, named{}, 1})
	show("*GMK[int]", &GMK[int]{V{"gmk"}, named{}, 1})
	useJ("GMK[int]", GMK[int]{V{"gmk"}, named{}, 1}, &GMK[int]{V{"gmk"}, named{}, 1})
	show("DGI", DGI{GI[int]{V{"dgi"}, 1}})
	show("*DGI", &DGI{GI[int]{V{"dgi"}, 1}})
	useJ("DGI", DGI{GI[int]{V{"dgi"}, 1}}, &DGI{GI[int]{V{"dgi"}, 1}})
	show("DPGI", DPGI{&GI[int]{&P{50}, 1}})
	show("*DPGI", &DPGI{&GI[int]{&P{50}, 1}})
	useJ("DPGI", DPGI{&GI[int]{&P{50}, 1}}, &DPGI{&GI[int]{&P{50}, 1}})
	show("OI", OI{V{"oi"}})
	show("*OI", &OI{V{"oi"}})
	useJ("OI", OI{V{"oi"}}, &OI{V{"oi"}})
	show("OPI", OPI{V{"opi"}})
	show("*OPI", &OPI{V{"opi"}})
	useJ("OPI", &OPI{V{"opi"}})
}
