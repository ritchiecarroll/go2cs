// Program TermMethodForeignType gives another package's type to generics whose constraint has a type term beside a
// method: in this package, in a library, from the library's own declarations, and through a type parameter.
package main

import (
	"fmt"
	"time"

	"TermMethodForeignType/kinds"
	"TermMethodForeignType/lib"
)

type wait int64

func (w wait) String() string { return fmt.Sprint("wait", int64(w)) }

type own int64

func (o own) Name() string { return fmt.Sprint("own", int64(o)) }

func (o own) Count() int { return int(o) + 2 }

func (o own) Next(p own) own { return o*10 - p }

type Stringish interface {
	~int64
	String() string
}

func hours[T Stringish](v T) string { return v.String() + fmt.Sprint(v+1, int64(v)) }

func inPlace[T interface {
	time.Duration | time.Month
	String() string
}](v T) string {
	return v.String() + fmt.Sprint(v+1, int64(v), v > 3)
}

type column[T interface {
	time.Duration | time.Month
	String() string
}] struct{ v []T }

func (c column[T]) text(i int) string { return inPlace(c.v[i]) }

func forward[T interface {
	~int64
	String() string
}](v T) string {
	return lib.Shown(v) + lib.Unused(v) + fmt.Sprint(v > 1, int64(v)/86400)
}

func run[T interface {
	~int | ~int64
	Name() string
	Count() int
	Next(T) T
}](a, b T) {
	p := lib.Pair[T]{A: a, B: b}
	fmt.Println(p.Sum(), p.Text())

	var t lib.Tally[T]
	t.Add(a)
	t.Add(b)
	fmt.Println(t.Total())

	r, n := lib.Best(a, b)
	fmt.Println(r, n, lib.BestOf(a, b, a))

	s := lib.Set[T, T]{}
	s.Put(a, b)
	fmt.Println(s.Text(a))
	fmt.Printf("%T %v\n", a, any(a) == any(b))
}

func main() {
	fmt.Println(hours(3*time.Second), hours(wait(5)))
	fmt.Println(inPlace(time.Second), column[time.Month]{[]time.Month{1, 5}}.text(1))

	a, b := lib.NewDate32(1, 2), lib.NewDate64(3, 4)
	fmt.Println(a.ValueStr(1), a.Sum(), a.Value(0), b.ValueStr(0), b.Sum())

	d := lib.NewDecimal128(kinds.NewDec128(4), kinds.NewDec128(5))
	e := lib.NewDecimal32(6, 7)
	fmt.Println(d, d.Total(), e, e.Total(), lib.Equal(d, d), lib.Equal(e, lib.NewDecimal32(6, 8)))

	builder := lib.NewDec128Builder()
	builder.Append(kinds.NewDec128(9))

	for _, b := range []lib.Builder{builder, *builder} {
		b.Retain()
		fmt.Println(b.Len(), b.Text())
	}

	fmt.Println(lib.Shown(3*time.Second), lib.Shown(wait(7200)), lib.Unused(time.Hour), lib.Unused(wait(1)))
	fmt.Println(forward(time.Minute), forward(wait(9)))
	fmt.Println(lib.Bytes(kinds.Tag("x")), lib.Items(kinds.List{4, 5}), lib.Keys(kinds.Set{"a": 1}, "a"), lib.Third(kinds.Vec{7, 8, 9}))

	run(kinds.K(3), kinds.K(4))
	run(own(5), own(4))

	f := lib.Best[kinds.K]
	fmt.Println(f(1, 2))
	fmt.Println(lib.BestOf(own(3), own(9)), lib.BestOf[kinds.K]())
}
