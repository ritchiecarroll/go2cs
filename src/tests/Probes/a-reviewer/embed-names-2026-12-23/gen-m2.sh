# usage: gen-m2.sh outdir -- module m2: names that reach the embed line without a dot and are another package's
O="$1"; mkdir -p "$O/lib" "$O/Holder/Gen/Iface/Alias/dotimp" "$O/A/B/C/alias" "$O/Own/own" "$O/slice/map/S/M/E/comp" "$O/inner/outer/loc"
printf 'module m2\n\ngo 1.24\n' > "$O/go.mod"
cat > "$O/lib/lib.go" <<'EOF'
package lib

type Holder struct{ N int }

func (h Holder) Twice() int { return 2 * h.N }
func (h *Holder) Bump()     { h.N++ }

type Gen[T any] struct{ V T }

func (g Gen[T]) Get() T { return g.V }

type Alias = Holder

type Iface interface{ Twice() int }
EOF
cat > "$O/Holder/Gen/Iface/Alias/dotimp/dotimp.go" <<'EOF'
package dotimp

import . "m2/lib"

type P struct{ *Holder }
type V struct{ Holder }
type G struct{ Gen[int] }
type PG struct{ *Gen[Holder] }
type I struct{ Iface }
type AL struct{ Alias }
type PAL struct{ *Alias }

func Run() (int, int, int, int, int, int, int) {
	p := P{&Holder{1}}
	p.Bump()
	v := V{Holder{3}}
	g := G{Gen[int]{5}}
	pg := PG{&Gen[Holder]{Holder{7}}}
	i := I{Holder{9}}
	al := AL{Alias{11}}
	pal := PAL{&Alias{13}}
	pal.Bump()
	return p.Twice(), v.Twice(), g.V, pg.V.N, i.Twice(), al.Alias.Twice(), pal.Alias.Twice()
}
EOF
cat > "$O/A/B/C/alias/alias.go" <<'EOF'
package alias

import "m2/lib"

type A = lib.Holder
type B = lib.Gen[lib.Holder]
type C = lib.Alias

type PA struct{ *A }
type VA struct{ A }
type VB struct{ B }
type PB struct{ *B }
type VC struct{ C }
type FA struct{ lib.Alias }
type PFA struct{ *lib.Alias }

func Run() (int, int, int, int, int, int, int) {
	pa := PA{&A{1}}
	pa.Bump()
	va := VA{A{3}}
	vb := VB{B{lib.Holder{5}}}
	pb := PB{&B{lib.Holder{7}}}
	vc := VC{C{9}}
	fa := FA{lib.Alias{11}}
	pfa := PFA{&lib.Alias{13}}
	pfa.Bump()
	return pa.Twice(), va.Twice(), vb.V.N, pb.V.N, vc.Twice(), fa.Twice(), pfa.Twice()
}
EOF
cat > "$O/Own/own/own.go" <<'EOF'
package own

import "m2/lib"

type Own[T any] struct{ V T }

func (o Own[T]) Get() T { return o.V }

type own struct{ k int }

type X struct{ Own[lib.Holder] }
type PX struct{ *Own[*lib.Holder] }
type W[T any] struct{ Own[T] }
type W2[T any] struct{ *lib.Gen[T] }
type W3[T lib.Iface] struct {
	Own[T]
	*own
}

func Run() (int, int, int, int, int, int) {
	x := X{Own[lib.Holder]{lib.Holder{1}}}
	px := PX{&Own[*lib.Holder]{&lib.Holder{3}}}
	w := W[int]{Own[int]{5}}
	w2 := W2[string]{&lib.Gen[string]{"seven"}}
	w3 := W3[lib.Holder]{Own[lib.Holder]{lib.Holder{9}}, &own{11}}
	return x.Get().N, px.Get().N, w.Get(), len(w2.V), w3.Get().Twice(), w3.k
}
EOF
cat > "$O/slice/map/S/M/E/comp/comp.go" <<'EOF'
package comp

import (
	"errors"

	"m2/lib"
)

type S = []lib.Holder
type M = map[string]*lib.Holder
type F = func(lib.Holder) int
type C = chan lib.Holder
type E = error
type Y = any

type T struct {
	S
	M
	F
	C
	E
	Y
}

func Run() (int, int, int, int, string, any) {
	c := make(C, 1)
	c <- lib.Holder{7}
	t := T{S{{1}, {2}}, M{"k": {3}}, func(h lib.Holder) int { return h.Twice() }, c, errors.New("e"), 9}
	return len(t.S), t.M["k"].N, t.F(lib.Holder{5}), (<-t.C).N, t.Error(), t.Y
}
EOF
cat > "$O/inner/outer/loc/loc.go" <<'EOF'
package loc

type inner struct{ N int }

type pk struct{ inner }

func Run() (int, int, string, int) {
	type inner struct{ S string }
	type outer struct{ *inner }
	type loc struct{ K int }
	type outer2 struct {
		loc
		inner
	}
	o := outer{&inner{"local"}}
	o2 := outer2{loc{4}, inner{"x"}}
	return o2.K, len(o2.S), o.S, pk{}.N
}
EOF
cat > "$O/main.go" <<'EOF'
package main

import (
	"fmt"

	"m2/A/B/C/alias"
	"m2/Holder/Gen/Iface/Alias/dotimp"
	"m2/Own/own"
	"m2/inner/outer/loc"
	"m2/slice/map/S/M/E/comp"
)

func main() {
	fmt.Println(dotimp.Run())
	fmt.Println(alias.Run())
	fmt.Println(own.Run())
	fmt.Println(comp.Run())
	fmt.Println(loc.Run())
}
EOF
