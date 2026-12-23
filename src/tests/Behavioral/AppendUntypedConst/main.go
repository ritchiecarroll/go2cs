// Regression test: appending an *untyped constant* element to a typed slice (e.g. []uint16)
// must compile. The untyped const renders as a golib `Untyped*` wrapper, which made C# append
// overload resolution ambiguous (the `append<T>(ISlice, params T[])` overload infers T from the
// element while the `slice<T>` overloads infer T from the slice → CS0121). The converter now
// casts an untyped-const append element to the slice's element type, matching Go's implicit
// conversion. This is the unicode/utf16 `append(a, replacementChar)` pattern.
package main

import "fmt"

// untyped named constant (the utf16 replacementChar pattern)
const marker = 0xFFFD

// named slice type (exercises the ISlice append overload)
type words []uint16

func main() {
	var a []uint16
	a = append(a, marker) // untyped named const -> cast to uint16
	a = append(a, 7, 8)   // untyped literals -> cast to uint16
	var v uint16 = 9
	a = append(a, v) // typed var: NOT cast, must still compile
	fmt.Println(len(a), a[0], a[1], a[2], a[3])

	var w words
	w = append(w, marker, 1) // append untyped consts to a named slice type
	fmt.Println(w[0], w[1])

	// A unary numeric operator over an untyped constant (`-1`, `+2`, `^0`) is itself an untyped
	// numeric constant, but a UnaryExpr not a bare literal — regexp's `append(a, -1)` on []int (a
	// nint slice) left the two append overloads ambiguous until the converter recursed through the
	// unary operator to cast the element (CS0121).
	var ints []int
	ints = append(ints, -1)                // unary minus
	ints = append(ints, +2)                // unary plus
	ints = append(ints, ^0)                // bitwise complement (= -1 for a signed int)
	fmt.Println(ints[0], ints[1], ints[2]) // -1 2 -1

	// Appending a CONCRETE composite (a []byte) to an []any: both append overloads apply — the
	// ISlice overload infers T=[]byte, the slice<T> overload infers T=any — leaving them
	// AMBIGUOUS (CS0121; testing flushToParent's `append(args[:len(args):len(args)], c.output)`
	// with args []any and c.output []byte). The converter casts the differing element to `any`
	// (the empty-interface element type) so both overloads agree.
	var anys []any
	data := []byte{7, 8, 9}
	anys = append(anys[:len(anys):len(anys)], data)        // []byte element -> cast to any
	anys = append(anys, 5)                                 // int element -> cast to any
	fmt.Println(len(anys), len(anys[0].([]byte)), anys[1]) // 2 3 5

	appendStringConsts()
	appendOtherConsts()
	appendDefinedValues()
	appendAsValues()
	appendFuncLiterals("a", "b")
	appendIntegerArithmetic()
}

// A string constant appended to a DEFINED slice type. Only the ISlice overload binds there, so C# takes T from
// the element: the empty literal and a literal concat rendered as a u8 span or a System.String (CS9244), and
// for a defined element type every untyped constant rendered as something else than that type (CS0029).
type tags []string

type label string

type labels []label

const (
	blank    = ""
	fallback = "none"
)

var kept tags

func appendStringConsts() {
	var t tags
	x := "x"
	t = append(t, "")
	t = append(t, ``)
	t = append(t, (""))
	t = append(t, "a", "")
	t = append(t, "b"+"c")
	t = append(t, blank)
	t = append(t, x, "")
	t = append(t, x, "d"+"e")
	kept = append(kept, "")
	fmt.Printf("%d %q %d\n", len(t), t, len(kept))

	var l labels
	l = append(l, "")
	l = append(l, "x")
	l = append(l, "y", "z")
	l = append(l, fallback)
	l = append(l, "p"+"q")
	l = append(l, blank, label("r"))
	fmt.Printf("%d %q\n", len(l), l)
}

// The other constants whose C# type is not the element's: an expression of numbers is a C# int, a comparison a bool.
type count int

type counts []count

type nums []int

type wides []uint64

type small []int8

type flag bool

type flags []flag

type temps []float64

type list[T any] []T

const seven = 7

func appendOtherConsts() {
	var c counts
	c = append(c, 1+2)
	c = append(c, seven*2, 3+4)
	c = append(c, count(9), 1<<3)
	fmt.Printf("%T %v\n", c, c)

	var n nums
	n = append(n, 1<<3)
	n = append(n, n[0], seven+1)
	n = append(n, (5), 'a'+1)
	fmt.Printf("%T %v\n", n, n)

	var w wides
	w = append(w, 1+2, 1<<63)
	fmt.Printf("%T %v %v\n", w, w, append([]uint64{1}, 1+2))

	var s small
	s = append(s, 1+2, (5), -seven)
	fmt.Printf("%T %v\n", s, s)

	var f flags
	f = append(f, true)
	f = append(f, len(n) > 2, !f[0], seven < 3)
	fmt.Printf("%T %v\n", f, f)

	var t temps
	t = append(t, 1.5*2, seven/2.0, 1)
	fmt.Printf("%T %v\n", t, t)

	var g list[label]
	g = append(g, "g", "")
	h := append(list[int](nil), 1+2, seven)
	fmt.Printf("%T %q %T %v\n", g, g, h, h)
}

// A value of a type defined over the slice's unnamed element, and a func literal that returns a constant.
type row []string

type rows [][]string

type ages []map[string]int

type byName map[string]int

type points []struct{ X, Y int }

type point struct{ X, Y int }

type calls []func() int

func appendDefinedValues() {
	r := row{"a", ""}
	var rs rows
	rs = append(rs, r)
	rs = append(rs, row{"b"}, []string{"c"}, nil)
	rs[0][1] = "shared"
	fmt.Printf("%T %q %q\n", rs, rs, r)

	as := append(ages(nil), byName{"x": 1}, map[string]int{"y": 2})
	fmt.Printf("%T %v\n", as, as)

	ps := append(points(nil), point{1, 2}, struct{ X, Y int }{3, 4})
	fmt.Printf("%T %v\n", ps, ps)

	cs := append(calls(nil), func() int { return 1 }, func() int { return seven })
	fmt.Printf("%T %d %d\n", cs, cs[0](), cs[1]())
}

// The result as a value of its own, where no assignment held C# to the slice's type: the call built, and stopped the program
// with an InvalidCastException.
func appendAsValues() {
	for _, v := range []any{append(labels(nil), "a"), append(tags(nil), "a"), append(nums(nil), 1+2), append(flags(nil), true),
		append(rows(nil), row{"r"}), append([]string(nil), ""), append([]label(nil), "a", "")} {
		switch v := v.(type) {
		case labels:
			fmt.Println("labels", len(v))
		case tags:
			fmt.Println("tags", len(v))
		case nums:
			fmt.Println("nums", v[0])
		case flags:
			fmt.Println("flags", v[0])
		case rows:
			fmt.Println("rows", v[0])
		default:
			fmt.Printf("%T %q\n", v, v)
		}
	}
}

// A func literal whose C# type is not the element's: it returns nil, a constant, a concrete value as an interface, a pair with
// one of those, or nothing at all; and any literal where the element is a func type with a name of its own.
type step func(int) int

type chain []step

type cleanups []func() error

type lookups []func(string) (int, error)

type makers []func() fmt.Stringer

type verdict bool

type checks []func() verdict

type setups []func(string) (func() string, error)

type done struct{ name string }

func (d done) Error() string { return "done " + d.name }

func (d done) String() string { return d.name }

func appendFuncLiterals(names ...string) {
	var c chain
	c = append(c, func(x int) int { return x + 1 })
	c = append(c, func(int) int { return seven }, func(x int) int { return x * 10 })
	total := 1

	for _, s := range c {
		total = s(total)
	}

	fmt.Printf("%T %d\n", c, total)

	var cs cleanups

	for _, name := range names {
		cs = append(cs, func() error {
			fmt.Println("clean", name)
			return nil
		})
	}

	cs = append(cs, func() error { return done{"last"} }, func() error { panic("never called") })

	for _, clean := range cs[:len(cs)-1] {
		if err := clean(); err != nil {
			fmt.Println(err)
		}
	}

	ls := append(lookups(nil), func(k string) (int, error) { return len(k), nil })

	ls = append(ls, func(k string) (int, error) {
		if k == "" {
			return 0, done{"empty"}
		}

		return 1, nil
	})

	for _, look := range ls {
		n, err := look("")
		fmt.Println(n, err)
	}

	ms := append(makers{}, func() fmt.Stringer { return done{"made"} }, func() fmt.Stringer { return nil })
	fmt.Println(ms[0](), ms[1]() == nil)

	ks := append(checks(nil), func() verdict { return len(names) > 1 })
	ks = append(ks, func() verdict { return (total == 7) }, func() verdict { return true })
	fmt.Printf("%T %v %v %v\n", ks, ks[0](), ks[1](), ks[2]())

	var failed error
	ss := append(setups(nil), func(name string) (func() string, error) { return func() string { return "cleaned " + name }, failed })
	ss = append(ss, func(name string) (func() string, error) { return done{name}.String, failed })

	for _, setup := range ss {
		clean, err := setup("up")
		fmt.Println(clean(), err)
	}

	for _, v := range []any{append(chain{}, func(x int) int { return x }), append(cleanups{}, func() error { return nil })} {
		fmt.Printf("%T\n", v)
	}
}

// Integer arithmetic over a slice of floats: a quotient, a shift, a remainder and a difference of runes are C# ints.
type readings []float64

func appendIntegerArithmetic() {
	var r readings
	r = append(r, 3/2, 1<<3, 7%4)
	r = append(r, 'b'-'a', -(7 / 2), 3/2+0.5, 1+2)
	fmt.Printf("%T %v %v\n", r, r, append(readings{}, 1<<3))
}
