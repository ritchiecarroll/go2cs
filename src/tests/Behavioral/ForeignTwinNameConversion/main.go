// A conversion to another package's type beside a type of the SAME NAME here: `uv.Key(k)` where this package has a Key
// too (charm.land/bubbletea). The generated operator took this package's Key for uv's: it converted Key to itself
// (CS0555), and a type defined over Key got the same conversion twice (CS0557). A type of uv defined over another of
// its types, uv.Wheel, is built through that type and not from its fields (CS1729).
package main

import (
	"fmt"

	"ForeignTwinNameConversion/other"
	"ForeignTwinNameConversion/uv"
)

type Key struct {
	Text string
	Code rune
}

func (k Key) String() string    { return "own " + k.Text }
func (k Key) Keystroke() string { return uv.Key(k).Keystroke() }

// Mouse is defined over a struct of another name.
type at struct{ X, Y int }
type Mouse at
type Wheel Mouse

type Mod uintptr
type Size float64
type Count int64

type Pair[T any] struct{ A, B T }

func take(k uv.Key) string { return k.Keystroke() }

func main() {
	k := Key{"a", 'x'}
	fmt.Println(k, k.Keystroke(), take(uv.Key(k)))
	fmt.Println(uv.Mouse(Mouse{1, 2}).Where(), uv.Wheel(Mouse{3, 4}).Where(), uv.Mouse(Wheel{5, 6}).Where(), uv.Wheel(at{7, 8}).Where())
	fmt.Println(Mouse(uv.Mouse{X: 1, Y: 2}), Wheel(uv.Mouse{X: 3, Y: 4}), Mouse(uv.Wheel{X: 5, Y: 6}), at(uv.Wheel{X: 7, Y: 8}))
	u := uv.Key{Text: "u", Code: 'z'}
	o := other.Key(u)
	fmt.Println(o.Name(), uv.Key(o).Keystroke(), Key(o), other.Key(k).Name())
	m, big := uv.Mod(-2.5), uv.Mod(10)
	fmt.Println(Size(m), Count(m), uv.Mod(Size(1.5)), uv.Mod(Mod(7)), Mod(big), float64(m))
	anon := struct {
		Text string
		Code rune
	}{"n", 'w'}
	fmt.Println(take(anon), Key(anon), take(uv.Key(anon)))
	p := (*uv.Key)(&k)
	p.Text = "through"
	fmt.Println(k, p.Keystroke(), (*Key)(p))
	fmt.Println(uv.Pair[int](Pair[int]{1, 2}).Sum(), Pair[string](uv.Pair[string]{A: "s", B: "t"}))
	var a any = uv.Key(k)
	_, own := a.(Key)
	_, their := a.(uv.Key)
	fmt.Println(own, their)
}
