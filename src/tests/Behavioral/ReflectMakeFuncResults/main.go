package main

import (
	"errors"
	"fmt"
	"reflect"
)

// celsius is a named result type.
type celsius float64

// pair is a struct result, a value type in the C# emission.
type pair struct {
	A int
	B string
}

// mk sets *fptr to a function made by reflect.MakeFunc that returns results(args).
func mk(fptr any, results func(args []reflect.Value) []reflect.Value) {
	fn := reflect.ValueOf(fptr).Elem()
	fn.Set(reflect.MakeFunc(fn.Type(), results))
}

func main() {
	// One result.
	var double func(int) int
	mk(&double, func(a []reflect.Value) []reflect.Value {
		return []reflect.Value{reflect.ValueOf(int(a[0].Int() * 2))}
	})
	fmt.Println("1 one result:", double(21))

	// Two results of one value type (the shape i9 found).
	var intSwap func(int, int) (int, int)
	mk(&intSwap, func(a []reflect.Value) []reflect.Value { return []reflect.Value{a[1], a[0]} })
	x, y := intSwap(1, 2)
	fmt.Println("2 two results:", x, y)

	// Three results, value and reference types mixed, with an error.
	var split func(string) (string, int, error)
	mk(&split, func(a []reflect.Value) []reflect.Value {
		s := a[0].String()
		return []reflect.Value{reflect.ValueOf(s + "!"), reflect.ValueOf(len(s)), reflect.ValueOf(errors.New("e:" + s))}
	})
	s, n, err := split("go")
	fmt.Println("3 three mixed:", s, n, err)

	// A named result type and a struct result.
	var warm func(celsius) (celsius, pair, *pair)
	mk(&warm, func(a []reflect.Value) []reflect.Value {
		c := celsius(a[0].Float() + 1.5)
		p := pair{7, "seven"}
		return []reflect.Value{reflect.ValueOf(c), reflect.ValueOf(p), reflect.ValueOf(&p)}
	})
	c, p, pp := warm(20)
	fmt.Println("4 named and struct:", c, p, pp.B)

	// Nine results: past seven, the C# tuple nests.
	var nine func(int) (int, int, int, int, int, int, int, string, bool)
	mk(&nine, func(a []reflect.Value) []reflect.Value {
		b := int(a[0].Int())
		out := make([]reflect.Value, 0, 9)
		for i := 0; i < 7; i++ {
			out = append(out, reflect.ValueOf(b+i))
		}
		return append(out, reflect.ValueOf("eight"), reflect.ValueOf(true))
	})
	r1, r2, r3, r4, r5, r6, r7, r8, r9 := nine(10)
	fmt.Println("5 nine results:", r1, r2, r3, r4, r5, r6, r7, r8, r9)

	// Called through reflect as well: Value.Call unpacks the tuple.
	out := reflect.ValueOf(intSwap).Call([]reflect.Value{reflect.ValueOf(3), reflect.ValueOf(4)})
	fmt.Println("6 Call on a made func:", out[0].Int(), out[1].Int())

	// One struct result holding the values: the workaround the Known issues entry gives.
	var both func(string) pair
	mk(&both, func(a []reflect.Value) []reflect.Value {
		s := a[0].String()
		return []reflect.Value{reflect.ValueOf(pair{len(s), s})}
	})
	fmt.Println("7 one struct result:", both("seven"))
}
