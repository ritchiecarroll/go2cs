// Several instantiations of one generic type, each converted to an interface that the type's definition cannot
// implement in C#: every pair has an adapter class of its own.
package main

import (
	"fmt"

	"go2cs/ClosedAdapterInstantiations/boxlib"
)

// target is satisfied by a sliceFlag whose S is []E: SetValue takes S where the interface writes []E.
type target[E any] interface {
	Name() string
	SetValue(slice []E)
	Get() []E
}

type sliceFlag[T target[E], S ~[]E, E any] struct {
	inner T
	value S
}

func (f *sliceFlag[T, S, E]) Name() string     { return "flag of " + f.inner.Name() }
func (f *sliceFlag[T, S, E]) SetValue(slice S) { f.value = slice; f.inner.SetValue(slice) }
func (f *sliceFlag[T, S, E]) Get() S           { return f.value }

type intFlag struct{ value []int }

func (f *intFlag) Name() string         { return "int" }
func (f *intFlag) SetValue(slice []int) { f.value = append([]int(nil), slice...) }
func (f *intFlag) Get() []int           { return f.value }

type stringFlag struct{ value []string }

func (f *stringFlag) Name() string            { return "string" }
func (f *stringFlag) SetValue(slice []string) { f.value = append([]string(nil), slice...) }
func (f *stringFlag) Get() []string           { return f.value }

type floatFlag struct{ value []float64 }

func (f *floatFlag) Name() string             { return "float64" }
func (f *floatFlag) SetValue(slice []float64) { f.value = append([]float64(nil), slice...) }
func (f *floatFlag) Get() []float64           { return f.value }

type (
	multiInt    = sliceFlag[*intFlag, []int, int]
	multiString = sliceFlag[*stringFlag, []string, string]
	multiFloat  = sliceFlag[*floatFlag, []float64, float64]
)

var (
	_ target[int]    = (*multiInt)(nil)
	_ target[string] = (*multiString)(nil)
)

func use[E any](t target[E], values ...E) {
	t.SetValue(values)
	fmt.Println(t.Name(), t.Get(), len(t.Get()))
}

type point struct{ x, y int }

type valuer interface{ val() point }

// pair is a valuer where T is point, whatever U is.
type pair[T, U any] struct {
	a T
	b U
}

func (p pair[T, U]) val() T { return p.a }

type counter interface{ next() int }

type cell[T, U any] struct {
	v T
	u U
}

func (c *cell[T, U]) next() T { return c.v }

// ends is satisfied by a both whose two type arguments are the same type.
type ends[T any] interface {
	first() T
	second() T
}

type both[K, V any] struct {
	k K
	v V
}

func (b *both[K, V]) first() K  { return b.k }
func (b *both[K, V]) second() V { return b.v }

func showEnds[T any](e ends[T]) { fmt.Println(e.first(), e.second()) }

// lister takes the element type of what a boxlib.Getter hands out.
type lister[E any] interface{ Get() []E }

// label and tagFunc have no type parameters, and implement every instantiation of Tagged.
type label struct{ n int }

func (l *label) Tag() string { l.n++; return fmt.Sprint("label ", l.n) }

type tagFunc func() string

func (f tagFunc) Tag() string { return f() }

func describe(v valuer) string {
	switch v := v.(type) {
	case pair[point, int]:
		return fmt.Sprint("int ", v.b)
	case pair[point, string]:
		return fmt.Sprint("string ", v.b)
	case *pair[point, bool]:
		return fmt.Sprint("bool pointer ", v.b)
	}

	return "other"
}

func main() {
	ints := &multiInt{inner: &intFlag{}}
	strings := &multiString{inner: &stringFlag{}}
	use[int](ints, 1, 2, 3)
	use[string](strings, "a", "b")
	use[float64](&multiFloat{inner: &floatFlag{}}, 1.5)
	use[int](&intFlag{}, 9)
	fmt.Println(ints.value, ints.inner.value, strings.value, strings.inner.value)

	var held target[int] = ints
	back, ok := held.(*multiInt)
	fmt.Println(back == ints, ok, held == target[int](ints))

	values := []valuer{
		pair[point, int]{point{1, 2}, 10},
		pair[point, string]{point{3, 4}, "ten"},
		&pair[point, bool]{point{5, 6}, true},
		&pair[point, int]{point{7, 8}, 11},
	}

	for _, v := range values {
		fmt.Printf("%v %s %T\n", v.val(), describe(v), v)
	}

	fmt.Println(values[0] == valuer(pair[point, int]{point{1, 2}, 10}), values[0] == values[1])

	// The pointer aliases the variable it was taken from.
	c := cell[int, string]{v: 1}
	d := cell[int, bool]{v: 2}
	counters := []counter{&c, &d}
	c.v, d.v = 41, 42
	fmt.Println(counters[0].next(), counters[1].next())

	// The same, for another package's generic type.
	keys := []boxlib.Keyed{boxlib.Entry[string, int]{K: "one", V: 1}, boxlib.Entry[string, bool]{K: "two", V: true}}
	fmt.Println(keys[0].Key(), keys[1].Key())

	_, isInt := keys[0].(boxlib.Entry[string, int])
	_, isBool := keys[0].(boxlib.Entry[string, bool])
	fmt.Println(isInt, isBool)

	fi, fs := &boxlib.Fixed[int]{N: 1}, &boxlib.Fixed[string]{N: 10}
	var ci boxlib.Conv[int, int] = fi
	var cs boxlib.Conv[string, int] = fs
	fmt.Println(ci.Do(0), cs.Do(""), fi.N, fs.N)

	names := []boxlib.Named{
		boxlib.Wrap[int]{Inner: boxlib.Inner{S: "w1"}},
		boxlib.Wrap[string]{Inner: boxlib.Inner{S: "w2"}},
		&boxlib.Wrap[int]{Inner: boxlib.Inner{S: "w3"}},
		&boxlib.Wrap[string]{Inner: boxlib.Inner{S: "w4"}},
	}

	for _, n := range names {
		fmt.Println(n.Name())
	}

	showEnds[int](&both[int, int]{1, 2})
	showEnds[string](&both[string, string]{"k", "v"})

	// No method of Tagged names its type parameter.
	var ti boxlib.Tagged[int] = boxlib.Same[int, int]{S: "t1"}
	var tb boxlib.Tagged[bool] = boxlib.Same[string, bool]{S: "t2"}
	fmt.Println(ti.Tag(), tb.Tag())

	// An interface value, converted to another generic interface.
	var gi boxlib.Getter[[]int] = boxlib.Ints{V: []int{1, 2}}
	var gs boxlib.Getter[[]string] = &boxlib.Strings{V: []string{"x"}}
	var li lister[int] = gi
	var ls lister[string] = gs
	fmt.Println(li.Get(), ls.Get())

	_, sized := li.(boxlib.Getter[[]int])
	fmt.Println(sized)

	gs = nil
	ls = gs
	fmt.Println(ls == nil)

	// One type, converted to two instantiations of one generic interface.
	plain := boxlib.Plain{S: "plain"}
	var pi boxlib.Tagged[int] = plain
	var pb boxlib.Tagged[bool] = plain
	fmt.Println(pi.Tag(), pb.Tag(), pi == boxlib.Tagged[int](plain))

	counted := &boxlib.Counted{}
	var ni boxlib.Tagged[int] = counted
	var nb boxlib.Tagged[bool] = counted
	fmt.Println(ni.Tag(), nb.Tag(), counted.N, ni.(*boxlib.Counted) == counted, nb.(*boxlib.Counted) == counted)

	l := &label{}
	var bi boxlib.Tagged[int] = l
	var bb boxlib.Tagged[bool] = l
	fmt.Println(bi.Tag(), bb.Tag(), l.n, any(bi) == any(bb))

	f := tagFunc(func() string { return "func" })
	var fa boxlib.Tagged[int] = f
	var fb boxlib.Tagged[bool] = f
	fmt.Println(fa.Tag(), fb.Tag())
}
