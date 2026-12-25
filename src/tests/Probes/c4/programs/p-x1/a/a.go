// Package a.
package a

import (
	"errors"
	"fmt"

	"x1/internal/deep"
)

var Log []string

func init() { Log = append(Log, "a.init1", fmt.Sprint(deep.N)) }
func init() { Log = append(Log, "a.init2") }

type Code uint8

const (
	OK Code = iota
	Bad
	Max uint16 = 9
	Name       = "a-name"
	Big        = 1 << 40
	F32 float32 = 0.1
)

func (c Code) String() string { return [...]string{"ok", "bad"}[c] }

type Hidden interface{ hidden() string }
type Mixed interface {
	Pub() string
	hidden() string
}
type H struct{ N int }

func (h H) hidden() string { return fmt.Sprint("a.hidden", h.N) }
func (h H) Pub() string    { return "a.Pub" }
func CallHidden(h Hidden) string { return h.hidden() }
func IsHidden(v any) bool  { _, ok := v.(Hidden); return ok }
func IsMixed(v any) bool   { _, ok := v.(Mixed); return ok }

type Pt struct{ x, Y int }

func MkPt(x, y int) Pt      { return Pt{x, y} }
func Anon() any             { return struct{ X int }{1} }
func AnonLow() any          { return struct{ x int }{1} }
func AnonT() struct{ X, Y int } { return struct{ X, Y int }{1, 2} }

type Box[T any] struct{ V T }

func (b Box[T]) Get() T        { return b.V }
func (b *Box[T]) Set(v T)      { b.V = v }
func MakeBox[T any](v T) Box[T] { return Box[T]{v} }

type Lister interface{ List() []Item }
type Item struct {
	Key string
	Val any
}
type Err struct{ Code Code }

func (e *Err) Error() string        { return "err " + e.Code.String() }
func (e *Err) Is(t error) bool      { return t == ErrBase }

var ErrBase = errors.New("base")

func Fail(c Code) error {
	if c == OK {
		return nil
	}
	return fmt.Errorf("wrap: %w", &Err{c})
}

type Visitor func(Item) bool

func (v Visitor) Visit(i Item) bool { return v(i) }

type Embed struct {
	H
	*Pt
	priv int
}

func NewEmbed() *Embed { return &Embed{H{1}, &Pt{1, 2}, 3} }
func (e Embed) Priv() int { return e.priv }

var Counter = next()
var seed = 41

func next() int { seed++; return seed }

type Opts struct {
	Fn  func(...string) string
	Cb  Visitor
	Map map[Code][]Item
}

type T1 = Box[string]
type Num interface{ ~int | ~uint8 }

func Sum[T Num](v ...T) (t T) {
	for _, x := range v {
		t += x
	}
	return
}
