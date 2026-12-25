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

// Below, a method of an embedded struct wins, and a FIELD Who lies somewhere beside it. No ordinary interface field may
// answer, whatever its name: held is one, and so is Both.

type M struct{ lib.Namer }

func (M) Who() string { return "M" }

type D struct{ Who string }

type E struct{ D }

type Held struct {
	held lib.Both
	M
	E
}

type HeldPointer struct {
	Both lib.Both
	M
	*E
}

type HeldBeside struct {
	Both lib.Both
	M
	D *D
}

// HeldEmbedded has the method from its embedded interface.
type HeldEmbedded struct {
	held lib.Both
	lib.Namer
	E
}

// Deep and DeepAlias have the method from an interface embedded in a struct below them, the second through an alias. The
// ordinary field beside it has the interface's type, and promotes nothing: a call through a pointer needs its own form.

type Deep struct {
	mid
	held lib.Namer
}

type Alias = lib.Namer

type aliased struct{ Alias }

type DeepAlias struct {
	aliased
	Namer lib.Namer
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

	w, e := lib.Num{S: "wrong"}, E{D{"field"}}
	h, hp, hb, he := Held{w, M{}, e}, HeldPointer{w, M{}, &e}, HeldBeside{w, M{}, &D{"field"}}, HeldEmbedded{w, n, e}
	fmt.Println("an interface field beside:", who(h), who(hp), who(hb), who(he))
	fmt.Println("an interface field beside, pointer:", who(&h), who(&hp), who(&hb), who(&he))
	fmt.Println("its own:", h.held.Who(), hp.Both.Who(), hb.Both.Who(), he.held.Who(), h.held.Tag())
	var boxed any = h
	fmt.Println("asserted:", boxed.(lib.Namer).Who())

	x := Namer{mid{n}, Holder{lib.Num{S: "wrong"}}}
	fmt.Println("named as the interface:", x.Who(), who(x), who(&x), x.Namer.Who(), x.Holder.Namer.Who())

	dv, da := Deep{mid{n}, w}, DeepAlias{aliased{n}, w}
	dp, dap := &dv, &da
	fmt.Println("an interface field above:", dv.Who(), dp.Who(), who(dv), who(dp), dp.held.Who())
	fmt.Println("an interface field above, alias:", da.Who(), dap.Who(), who(da), who(dap), dap.Namer.Who())
}
