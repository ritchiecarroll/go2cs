// Package words: the same where both have a witness.
package words

import "fmt"

type Value interface{ Kind() string }

type Word interface {
	Value
	Bits() int
}

type wrap[T Value] interface {
	Value
	Wrap(n int) T
}

type W64 struct{ n int }

func (W64) Kind() string   { return "w64" }
func (w W64) Bits() int    { return w.n }
func (W64) Wrap(n int) W64 { return W64{n} }

type P64 struct{ n int }

func (*P64) Kind() string    { return "p64" }
func (w *P64) Bits() int     { return w.n * 2 }
func (*P64) Wrap(n int) *P64 { return &P64{n} }

func Arg[W wrap[T], T Word](n int) T {
	var x W
	return x.Wrap(n + x.Wrap(n).Bits())
}

func mix[T Word, W interface {
	wrap[T]
	Bits() int
}](w W, ts ...T) (n int) {
	for _, t := range append(ts, w.Wrap(1)) {
		n += t.Bits() + w.Bits()
	}
	return
}

// Run runs it.
func Run() {
	fmt.Println(Arg[W64](1), Arg[*P64](1).n, Arg[W64, W64](2).Kind())
	fmt.Println(mix(W64{1}, W64{2}), mix(&P64{1}, &P64{2}), mix[Value2](two{}))
}

type Value2 interface{ Word }
type two struct{}

func (two) Kind() string      { return "two" }
func (two) Bits() int         { return 5 }
func (two) Wrap(n int) Value2 { return W64{n} }
