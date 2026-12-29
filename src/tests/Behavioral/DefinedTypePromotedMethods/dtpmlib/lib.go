// Package dtpmlib declares a struct whose methods are promoted from an UNEXPORTED embed, and a defined type over it.
package dtpmlib

import (
	"errors"
	"fmt"
)

type inner struct{ n int }

func (in *inner) Bump(s string) {
	in.n++
	fmt.Println("Bump", s, in.n)
}

func (in inner) Count() int { return in.n }

func (in *inner) Name() string { return "inner.Name" }

// Outer promotes Bump, Count and Name from inner, and declares Own.
type Outer struct {
	inner
	Tag string
}

func (o *Outer) Own() string { return "Outer.Own" }

// D is a defined type over Outer. Go gives it Outer's promoted methods, not Outer's own Own, and D's own Name shadows the
// promoted one.
type D Outer

func (d *D) BumpTwice(s string) {
	d.Bump(s)
	d.Bump(s)
}

func (d *D) Name() string { return "D.Name" }

// hidden is an interface that no other package can name; Holder embeds it, Failure the predeclared error, Wrapped an
// unexported struct over it, and Shown an exported interface below an unexported struct.
type hidden interface{ Hid() string }

type secret string

func (s secret) Hid() string { return "hidden " + string(s) }

func (s secret) Label() string { return "label " + string(s) }

type Holder struct{ hidden }

func NewHolder(s string) Holder { return Holder{secret(s)} }

type Failure struct{ error }

func NewFailure(s string) Failure { return Failure{errors.New(s)} }

type middle struct{ hidden }

type Wrapped struct{ middle }

func NewWrapped(s string) Wrapped { return Wrapped{middle{secret(s)}} }

type Labeler interface{ Label() string }

type shown struct{ Labeler }

type Shown struct{ shown }

func NewShown(s string) Shown { return Shown{shown{secret(s)}} }

type plain struct{}

func (plain) Own() string { return "plain's" }

type cell[T any] struct{ val T }

func (cell[T]) Own() string { return "cell's" }

func (*cell[T]) Bump(string) {}

// Cell embeds a type that nobody else can name.
type Cell[T any] struct {
	plain
	val T
}

// OverCell, OverHidden and OverPointer embed a generic type themselves, OverDeep one level further down.
type OverCell struct{ Cell[int] }

type OverHidden struct{ cell[int] }

type OverPointer struct{ *cell[string] }

type hides struct{ cell[int] }

type OverDeep struct{ hides }

type getter[T any] interface{ Get() T }

type seven struct{}

func (seven) Get() int { return 7 }

// OverGetter embeds a generic interface itself.
type OverGetter struct{ getter[int] }

func NewOverGetter() OverGetter { return OverGetter{seven{}} }

// Dial declares its methods and Panel promotes them; PanelPointer, HiddenPanel and CellPanel do so from a pointer, an unexported
// struct and a generic one.
type Dial struct{ Turns int }

func (d Dial) Read(step int) int { return d.Turns * step }
func (d *Dial) Turn(by int) int  { d.Turns += by; return d.Turns }

type Panel struct{ Dial }

type PanelPointer struct{ *Dial }

type HiddenPanel struct{ inner }

type Knob[T any] struct{ Val T }

func (k Knob[T]) Held() T   { return k.Val }
func (k *Knob[T]) Hold(v T) { k.Val = v }

type CellPanel struct{ Knob[string] }

type GenericPanel[T any] struct{ Knob[T] }
