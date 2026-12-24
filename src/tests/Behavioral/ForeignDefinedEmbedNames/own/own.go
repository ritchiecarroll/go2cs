package own

import "ForeignDefinedEmbedNames/lib3"

type B19 struct {
	*lib3.AD16
	ID int
}

func (v *B19) Kind() string { return "B19.Kind" }
func (v B19) Tag() string   { return "B19.Tag" }

func NewB19() *B19 { return &B19{lib3.New16("k"), 1} }

type b0 struct{ Kind string }
type b7 struct{ b0 }
type bd17 b7
type BD18 bd17

func (v *BD18) Kind() string { return "BD18.Kind" }

func NewBD18() *BD18 { return &BD18{b0{"deep"}} }

type BD19 BD18

func Method() string {
	v := NewBD18()
	f := v.Kind
	w := *v
	g := w.Kind
	x := BD19(w)
	x.Kind += "!"
	return f() + g() + v.b0.Kind + x.Kind
}

type B20 struct{ b20 }
type b20 struct{ b21 }
type b21 struct{ Tag string }

func (v b20) Tag() string { return "b20.Tag" }

func NewB20() B20 { return B20{b20{b21{"x"}}} }

type base struct{ ID, V int }
type mid struct{ base }
type Top struct{ mid }
type Def Top
type PT struct{ *mid }

func NewPT() PT { return PT{&mid{base{31, 32}}} }

// PE keeps its embed to itself: the field is reached through the pointer all the same.
type PE struct {
	*mid
	Note string
}

func NewPE() PE { return PE{&mid{base{41, 42}}, "n"} }

// The embed PubDef keeps to itself is a defined type.
type L struct{ ID, V int }
type hidBase struct{ L }
type hidDef hidBase
type PubDef struct{ hidDef }
type PtrDef struct{ *hidDef }

func NewPubDef() PubDef   { return PubDef{hidDef{L{2, 3}}} }
func NewPtrDef() PtrDef   { return PtrDef{&hidDef{L{2, 3}}} }
func (p PubDef) Get() int { return p.ID }

type hidMid struct{ L }
type hidDeep struct{ hidMid }
type hidDeepDef hidDeep
type PubDeep struct{ hidDeepDef }

func NewPubDeep() PubDeep { return PubDeep{hidDeepDef{hidMid{L{51, 52}}}} }
