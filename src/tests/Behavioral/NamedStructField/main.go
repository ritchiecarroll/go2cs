package main

import (
	"fmt"

	"NamedStructField/lib"
)

// A field named as its struct type is an ordinary field: it promotes nothing. Q has a FIELD named as the method that
// the interface beside it promotes, so a Q taken for an embedded one hid the method.

type Q struct{ Who string }

type Value struct {
	lib.Namer
	Q Q
}

type Pointer struct {
	lib.Namer
	Q *Q
}

// Other has the same field under another name.
type Other struct {
	lib.Namer
	R Q
}

type Generic[T any] struct {
	lib.Namer
	Q Q
	V T
}

// Below and Above promote the method through one level more.
type Below struct {
	Value
	n int
}

type Above struct {
	*Pointer
	n int
}

// Foreign and ForeignPointer embed another package's structs of the same shape.
type Foreign struct {
	lib.Value
	n int
}

type ForeignPointer struct {
	*lib.Pointer
	n int
}

type In struct{ who string }

type P struct{ who string }

// Beside promotes the field who from In alone; P is an ordinary field.
type Beside struct {
	lib.Sealed
	In
	P P
}

type BesidePointer struct {
	lib.Sealed
	*In
	P *P
}

// Namer has the name of the interface that mid embeds. Its field Namer comes from mid; Holder is an ordinary field.
type mid struct{ lib.Namer }

type Holder struct{ Namer lib.Namer }

type Namer struct {
	mid
	Holder Holder
}

func who(n lib.Namer) string { return n.Who() }

func generic[T lib.Namer](v T) string { return v.Who() }

func main() {
	n, q := lib.Num{S: "n"}, Q{"field"}

	v := Value{n, q}
	p := Pointer{n, &q}
	o := Other{n, q}
	g := Generic[int]{n, q, 1}

	fmt.Println("called:", v.Who(), p.Who(), o.Who(), g.Who())
	fmt.Println("called by pointer:", (&v).Who(), (&p).Who(), (&o).Who(), (&g).Who())
	fmt.Println("held:", who(v), who(p), who(o), who(g))
	fmt.Println("held by pointer:", who(&v), who(&p), who(&o), who(&g))
	fmt.Println("type argument:", generic(v), generic(p), generic(o))
	fmt.Println("fields:", v.Q.Who, p.Q.Who, o.R.Who, g.Q.Who)

	fv, fp, fo := v.Who, p.Who, o.Who
	fmt.Println("method values:", fv(), fp(), fo())
	ev, ep := Value.Who, (*Pointer).Who
	fmt.Println("method expressions:", ev(v), ep(&p))

	b, a := Below{v, 1}, Above{&p, 1}
	fb := b.Who
	fmt.Println("one level more:", b.Who(), who(b), who(&b), fb(), b.Q.Who)
	fmt.Println("one level more, pointer:", a.Who(), who(a), who(&a), a.Q.Who)

	lv, lp := lib.Value{Namer: n, Q: lib.Q{Who: "field"}}, lib.Pointer{Namer: n, Q: &lib.Q{Who: "field"}}
	flv, flp := lv.Who, lp.Who
	fmt.Println("another package's:", lv.Who(), who(lv), who(&lv), flv(), lv.Q.Who)
	fmt.Println("another package's, pointer:", lp.Who(), who(lp), who(&lp), flp(), lp.Q.Who)

	f, fq := Foreign{lv, 1}, ForeignPointer{&lp, 1}
	fmt.Println("another package's embedded:", f.Who(), who(f), who(&f), f.Q.Who)
	fmt.Println("another package's pointer embedded:", fq.Who(), who(fq), who(&fq), fq.Q.Who)

	i := lib.Impl{S: "i"}
	s := Beside{i, In{"in"}, P{"p"}}
	sp := BesidePointer{i, &In{"in"}, &P{"p"}}
	fmt.Println("beside an embedded struct:", lib.Call(s), lib.Call(&s), s.who, s.P.who)
	fmt.Println("beside an embedded pointer:", lib.Call(sp), lib.Call(&sp), sp.who, sp.P.who)

	x := Namer{mid{n}, Holder{lib.Num{S: "wrong"}}}
	fmt.Println("named as the interface:", x.Who(), who(x), who(&x), x.Namer.Who(), x.Holder.Namer.Who())
}
