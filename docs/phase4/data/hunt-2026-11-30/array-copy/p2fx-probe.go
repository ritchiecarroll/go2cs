package main

import (
	"errors"
	"fmt"
	"os"
)

var g [2]int

type W struct{}

func (W) String() string { g[0] = 9; return "w" }

type E struct{}

func (E) Error() string { g[1] = 8; return "e" }

type S struct {
	arr [2]int
}

type hook struct{ f func() }

func (h hook) String() string { h.f(); return "h" }

type wr struct{}

func (wr) Write(p []byte) (int, error) { g[0] = 77; return os.Stdout.Write(p) }

type F interface{ M() }
type N [2]int

func (N) M() {}

func takeAny(x any) any { return x }
func takeF(f F) F        { return f }

func main() {
	// 1: another argument's String writes the array, before fmt reads it
	g = [2]int{1, 2}
	fmt.Println(W{}, g)

	// 2: an error value's Error writes it
	g = [2]int{1, 2}
	var err error = E{}
	fmt.Println(err, g)

	// 3: an any holding a Stringer
	g = [2]int{1, 2}
	var x any = W{}
	fmt.Printf("%v %v\n", x, g)

	// 4: reordered verbs, the array is listed first but read second
	g = [2]int{1, 2}
	fmt.Printf("%[2]v %[1]v\n", g, W{})

	// 5: a local array, written by a closure the other argument's String calls
	a := [2]int{1, 2}
	h := hook{func() { a[0] = 5 }}
	fmt.Println(h, a)

	// 6: a struct holding an array
	s := S{[2]int{1, 2}}
	h2 := hook{func() { s.arr[1] = 6 }}
	fmt.Println(h2, s)

	// 7: Sprintf and Errorf
	g = [2]int{1, 2}
	fmt.Println(fmt.Sprintf("%v %v", W{}, g))
	g = [2]int{1, 2}
	e2 := fmt.Errorf("%v %w %v", g, errors.New("x"), g)
	fmt.Println(e2)
	g = [2]int{1, 2}
	fmt.Println(fmt.Errorf("%w %v", E{}, g))

	// 8: the writer writes after the format: Go and C# agree
	g = [2]int{1, 2}
	fmt.Fprintln(wr{}, g)

	// 9: alone: exempt
	g = [2]int{1, 2}
	fmt.Println(g, a, s)

	// 10: explicit conversions
	n := N{1, 2}
	i1 := any(n)
	i2 := F(n)
	i3 := takeAny(any(n))
	i4 := takeF(F(n))
	var i5 any = any(a)
	n[0] = 50
	a[0] = 60
	fmt.Println(i1, i2, i3, i4, i5)
	pn := &n
	i6 := any(*pn)
	pn[1] = 70
	fmt.Println(i6)
}
