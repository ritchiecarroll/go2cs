// A function's own struct type beside the unnamed struct of the same fields: two types, wherever the package asserts
// the unnamed one (a pointer, a slice, a map, an array, a channel, a function) and in whatever order they are written.
package main

import "fmt"

var (
	amountPointer any = &struct{ Amount int }{1}
	gramsSlice    any = []struct{ Grams int }{{1}}
	unitsMap      any = map[string]struct{ Units int }{"a": {1}}
	kilosPointer  any = &struct{ Kilos int }{1}
	pairArray     any = [2]struct{ Left, Right int }{{1, 2}, {3, 4}}
	tonsChan      any = make(chan struct{ Tons int }, 1)
	feetFunc      any = func() struct{ Feet int } { return struct{ Feet int }{1} }
)

// Kilo is a package's own type with the fields of an unnamed struct the package asserts.
type Kilo struct{ Kilos int }

func kind(v any) string {
	switch v.(type) {
	case struct{ Amount int }:
		return "unnamed Amount"
	case *struct{ Amount int }:
		return "pointer to unnamed Amount"
	case []struct{ Grams int }:
		return "slice of unnamed Grams"
	case map[string]struct{ Units int }:
		return "map of unnamed Units"
	case *struct{ Kilos int }:
		return "pointer to unnamed Kilos"
	case struct{ Kilos int }:
		return "unnamed Kilos"
	case Kilo:
		return "Kilo"
	case *Kilo:
		return "pointer to Kilo"
	case [2]struct{ Left, Right int }:
		return "array of unnamed pairs"
	case chan struct{ Tons int }:
		return "channel of unnamed Tons"
	case func() struct{ Feet int }:
		return "function to unnamed Feet"
	case struct{ Grams int }:
		return "unnamed Grams"
	case struct{ Units int }:
		return "unnamed Units"
	}
	return fmt.Sprintf("other %T", v)
}

// The own types first, the unnamed structs in later functions.
func ownFirst() []any {
	type amount struct{ Amount int }
	type grams struct{ Grams int }
	type units struct{ Units int }
	type kilos struct{ Kilos int }
	type pair struct{ Left, Right int }
	type tons struct{ Tons int }
	type feet struct{ Feet int }
	return []any{amount{1}, &amount{1}, []grams{{1}}, map[string]units{"a": {1}}, &kilos{1}, [2]pair{{1, 2}, {3, 4}}, make(chan tons, 1), func() feet { return feet{1} }}
}

func ownSecond() []any {
	type amount struct{ Amount int }
	return []any{amount{1}, &amount{1}}
}

type scale struct{}

func (scale) own() any {
	type amount struct{ Amount int }
	return amount{1}
}

func generic[T any](v T) (any, any, any) {
	type amount struct{ Amount int }
	type holder struct{ V T }
	return amount{1}, struct{ Amount int }{1}, holder{v}
}

func literal() (any, any) {
	f := func() (any, any) {
		type amount struct{ Amount int }
		return amount{1}, struct{ Amount int }{1}
	}
	return f()
}

func shadow() []any {
	type amount struct{ Amount int }
	a := amount{1}
	var out []any
	{
		type amount struct {
			Amount int
			More   bool
		}
		out = append(out, amount{1, true})
	}
	{
		type amount = struct{ Amount int }
		out = append(out, amount{1})
	}
	return append(out, a)
}

func unnamed() []any {
	a := struct{ Amount int }{1}
	return []any{a, &a, []struct{ Grams int }{{1}}, map[string]struct{ Units int }{"a": {1}}, &struct{ Kilos int }{1}, [2]struct{ Left, Right int }{{1, 2}, {3, 4}}, make(chan struct{ Tons int }, 1), func() struct{ Feet int } { return struct{ Feet int }{1} }}
}

// An own type written after the unnamed struct of the same fields.
func ownLast() []any {
	type amount struct{ Amount int }
	type grams struct{ Grams int }
	var u struct{ Amount int } = amount{2}
	var back amount = u
	n := amount(struct{ Amount int }{3})
	return []any{u, back, n, struct{ Grams int }(grams{4}), grams(struct{ Grams int }{5})}
}

func show(label string, vs []any) {
	fmt.Print(label, " |")
	for _, v := range vs {
		fmt.Printf(" %T=%s;", v, kind(v))
	}
	fmt.Println()
}

func main() {
	show("01 the package's own values", []any{amountPointer, gramsSlice, unitsMap, kilosPointer, pairArray, tonsChan, feetFunc})
	first, second := ownFirst(), ownSecond()
	show("02 a function's own types", first)
	show("03 another function's own types", second)
	show("04 the unnamed structs, written later", unnamed())
	show("05 own types after them", ownLast())
	g1, g2, g3 := generic(1)
	g4, _, g6 := generic("s")
	show("06 in a generic function", []any{g1, g2, g3, g4, g6})
	l1, l2 := literal()
	show("07 in a function literal, in a method", []any{l1, l2, scale{}.own()})
	show("08 shadowed in blocks, and an alias", shadow())
	show("09 the package's own type of the same fields", []any{Kilo{1}, &Kilo{1}, struct{ Kilos int }{1}, Kilo(struct{ Kilos int }{2}), struct{ Kilos int }(Kilo{3})})
	u := unnamed()
	fmt.Println("10 equal as interfaces |", first[0] == second[0], first[0] == u[0], second[0] == u[0], g1 == first[0], g2 == u[0], l2 == u[0], l1 == first[0], scale{}.own() == second[0],
		any(Kilo{1}) == any(struct{ Kilos int }{1}), g3 == g6, *amountPointer.(*struct{ Amount int }) == u[0].(struct{ Amount int }))
	m := map[any]int{}
	for i, v := range []any{first[0], second[0], u[0], g1, g2, l1, l2, Kilo{1}, struct{ Kilos int }{1}} {
		m[v] += i + 1
	}
	fmt.Println("11 as map keys |", len(m), m[struct{ Amount int }{1}], m[Kilo{1}], m[struct{ Kilos int }{1}])
	_, a1 := first[1].(*struct{ Amount int })
	_, a2 := u[1].(*struct{ Amount int })
	_, a3 := first[2].([]struct{ Grams int })
	_, a4 := first[3].(map[string]struct{ Units int })
	_, a5 := first[5].([2]struct{ Left, Right int })
	_, a6 := first[6].(chan struct{ Tons int })
	_, a7 := first[7].(func() struct{ Feet int })
	_, a8 := u[7].(func() struct{ Feet int })
	_, a9 := kilosPointer.(*Kilo)
	fmt.Println("12 assertions |", a1, a2, a3, a4, a5, a6, a7, a8, a9, fmt.Sprintf("%v %+v", first[0], u[0]))
}
