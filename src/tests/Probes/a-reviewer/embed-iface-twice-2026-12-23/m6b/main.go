package main

import (
	"fmt"

	"m6/lib"
)

// the shape with one method of the interface declared by the struct itself: by pointer (helm) and by value, both orders
type S1 struct {
	*lib.TApp
	lib.Tri
}

func (s *S1) A() string { return "S1.A" }

type S1r struct {
	lib.Tri
	*lib.TApp
}

func (s *S1r) A() string { return "S1r.A" }

type S1v struct {
	lib.TApp
	lib.Tri
}

func (s *S1v) A() string { return "S1v.A" }

type S2 struct {
	*lib.TApp
	lib.Tri
}

func (s S2) A() string { return "S2.A" }

type S2r struct {
	lib.Tri
	*lib.TApp
}

func (s S2r) A() string { return "S2r.A" }

// one method ambiguous at the direct depth: Go removes it, the deep one does not come back
type S3 struct {
	*lib.TApp
	lib.Tri
	lib.AOnly
}
type S3r struct {
	lib.AOnly
	lib.Tri
	*lib.TApp
}

// a struct embed that declares the method, above the interface: only the deep path
type Mid struct{ *lib.TApp }

func (m Mid) A() string { return "Mid.A" }

type S5 struct{ Mid }
type S5d struct {
	Mid
	lib.Tri
}

// depth 1 and depth 2
type Q3 struct{ lib.Tri }
type Mid2 struct{ *lib.TApp }
type S6 struct {
	Q3
	Mid2
}

func (s *S6) A() string { return "S6.A" }

type S6r struct {
	Mid2
	Q3
}

func (s S6r) A() string { return "S6r.A" }

// deep only, one method declared by the struct
type S8 struct{ *lib.TApp }

func (s *S8) A() string { return "S8.A" }

type S8v struct{ lib.TApp }

func (s S8v) A() string { return "S8v.A" }

// depth 0 and depth 2; depth 2 only
type Mid3 struct{ lib.TApp }
type S9 struct {
	*Mid3
	lib.Tri
}

func (s *S9) A() string { return "S9.A" }

type S9d struct{ *Mid3 }

func (s *S9d) A() string { return "S9d.A" }

// an interface of another package with an unexported method
type S10 struct {
	*lib.HTApp
	lib.HTri
}

func (s *S10) Name() string { return "S10.Name" }

type S10d struct{ *lib.HTApp }

func (s *S10d) Name() string { return "S10d.Name" }

// generic
type G4[T any] struct {
	*lib.TApp
	lib.Tri
	v T
}

func (g *G4[T]) A() string { return "G4.A" }

// the direct embed through an alias of the interface
type TA = lib.Tri

type S11 struct {
	*lib.TApp
	TA
}

func (s *S11) A() string { return "S11.A" }

type S11r struct {
	TA
	*lib.TApp
}

func (s *S11r) A() string { return "S11r.A" }

func show(label string, v any) {
	out := label + ":"
	if t, ok := v.(lib.Tri); ok {
		out += " Tri=" + t.A() + "," + t.B() + "," + t.C()
	} else {
		out += " Tri=-"
	}
	if a, ok := v.(lib.AOnly); ok {
		out += " AOnly=" + a.A()
	} else {
		out += " AOnly=-"
	}
	if bc, ok := v.(lib.BC); ok {
		out += " BC=" + bc.B() + "," + bc.C()
	} else {
		out += " BC=-"
	}
	if h, ok := v.(lib.HTri); ok {
		out += fmt.Sprint(" HTri=", h.Name(), ",", h.Other(), ",", lib.UseHidden(h))
	} else {
		out += " HTri=-"
	}
	fmt.Println(out)
}

func deep() *lib.TApp { return &lib.TApp{Tri: lib.T3{S: "deep"}, Tag: "t"} }

func main() {
	direct := lib.T3{S: "direct"}

	s1 := S1{deep(), direct}
	s1r := S1r{direct, deep()}
	s1v := S1v{*deep(), direct}
	s2 := S2{deep(), direct}
	s2r := S2r{direct, deep()}
	show("S1", s1)
	show("&S1", &s1)
	show("S1r", s1r)
	show("&S1r", &s1r)
	show("S1v", s1v)
	show("&S1v", &s1v)
	show("S2", s2)
	show("&S2", &s2)
	show("S2r", s2r)
	fmt.Println(s1.A(), s1.B(), s1.C(), s1r.A(), s1r.B(), s1v.A(), s1v.C(), s2.A(), s2.B(), s2r.A(), s2r.C(), s1.TApp.A(), s1.Tri.A())

	s3 := S3{deep(), direct, lib.A1{S: "a1"}}
	s3r := S3r{lib.A1{S: "a1"}, direct, deep()}
	show("S3", s3)
	show("&S3", &s3)
	show("S3r", s3r)
	fmt.Println(s3.B(), s3.C(), s3r.B(), s3r.C(), s3.Tri.A(), s3.AOnly.A(), s3.TApp.A())

	s5 := S5{Mid{deep()}}
	s5d := S5d{Mid{deep()}, direct}
	show("S5", s5)
	show("&S5", &s5)
	show("S5d", s5d)
	fmt.Println(s5.A(), s5.B(), s5.C(), s5d.B(), s5d.C(), s5d.Mid.A(), s5d.Mid.B())

	s6 := S6{Q3{lib.T3{S: "d1"}}, Mid2{deep()}}
	s6r := S6r{Mid2{deep()}, Q3{lib.T3{S: "d1"}}}
	show("S6", s6)
	show("&S6", &s6)
	show("S6r", s6r)
	fmt.Println(s6.A(), s6.B(), s6.C(), s6r.A(), s6r.B(), s6r.C(), s6.Mid2.B())

	s8 := S8{deep()}
	s8v := S8v{*deep()}
	show("S8", s8)
	show("&S8", &s8)
	show("S8v", s8v)
	fmt.Println(s8.A(), s8.B(), s8.C(), s8v.A(), s8v.B(), s8v.C())

	s9 := S9{&Mid3{*deep()}, direct}
	s9d := S9d{&Mid3{*deep()}}
	show("S9", s9)
	show("&S9", &s9)
	show("S9d", s9d)
	show("&S9d", &s9d)
	fmt.Println(s9.A(), s9.B(), s9.C(), s9d.A(), s9d.B(), s9d.C(), s9.Mid3.B())

	s10 := S10{&lib.HTApp{HTri: lib.HT{S: "deep", V: 1}}, lib.HT{S: "direct", V: 2}}
	s10d := S10d{&lib.HTApp{HTri: lib.HT{S: "deep", V: 3}}}
	show("S10", s10)
	show("&S10", &s10)
	show("S10d", s10d)
	show("&S10d", &s10d)
	fmt.Println(s10.Name(), s10.Other(), lib.UseHidden(&s10), s10d.Name(), s10d.Other(), lib.UseHidden(&s10d))

	g4 := G4[int]{deep(), direct, 4}
	show("G4", g4)
	show("&G4", &g4)
	fmt.Println(g4.A(), g4.B(), g4.C(), g4.v)

	s11 := S11{deep(), direct}
	s11r := S11r{direct, deep()}
	show("S11", s11)
	show("&S11", &s11)
	show("&S11r", &s11r)
	fmt.Println(s11.A(), s11.B(), s11.C(), s11r.A(), s11r.B(), s11r.C())

	tris := []lib.Tri{&s1, &s1r, &s1v, s2, s2r, s5, &s6, s6r, &s8, s8v, &s9, &s9d, &g4, &s11, &s11r}
	for i, t := range tris {
		fmt.Print(i, "=", t.A(), "/", t.B(), "/", t.C(), " ")
	}
	fmt.Println()

	bcs := []lib.BC{s1, s1r, s1v, s2, s3, s3r, s5, s5d, s6, s8, s9, s9d, g4, s11, s11r}
	for i, bc := range bcs {
		fmt.Print(i, "=", bc.B(), "/", bc.C(), " ")
	}
	fmt.Println()
}
