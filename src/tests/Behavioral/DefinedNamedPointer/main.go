// A defined type over a named pointer type: `type P2 P` with `type P *pair`. In Go P2's underlying type is
// *pair, so P2 is a pointer type exactly like `type P2 *pair`: it is nil-able, reaches the pointee's fields,
// converts to and from *pair and P, and carries no methods.
package main

import (
	"fmt"
	"reflect"
)

type pair struct {
	A int
	b string
}

type P *pair

// A defined type over the named pointer.
type P2 P

// Depth 2: a defined type over P2.
type P3 P2

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: panic: %v\n", name, r)
		}
	}()
	fmt.Printf("%s: %s\n", name, f())
}

func main() {
	p := pair{A: 3, b: "x"}
	pp := &p

	try("1 P2(nil) in any", func() string {
		var n2 P2
		var v any = n2
		q, ok := v.(P2)
		return fmt.Sprint(reflect.TypeOf(v), " ", ok, " ", q == nil)
	})
	try("2 P2 over a live pointer, field write", func() string {
		q := P2(pp)
		q.A = 4
		return fmt.Sprint(q != nil, " ", (*pair)(q) == pp, " ", p.A)
	})
	try("3 conversions between P and P2", func() string {
		var np P = pp
		q := P2(np)
		back := P(q)
		return fmt.Sprint(back == np, " ", (*pair)(back) == pp)
	})
	try("4 P3 (depth 2) over a live pointer", func() string {
		r := P3(P2(pp))
		r.A = 5
		var v any = r
		_, ok := v.(P3)
		return fmt.Sprint(reflect.TypeOf(v), " ", ok, " ", (*pair)(r) == pp, " ", p.A)
	})
	try("5 nil P2 and P3 compare nil", func() string {
		var n2 P2
		var n3 P3
		return fmt.Sprint(n2 == nil, " ", n3 == nil, " ", P(n2) == nil)
	})
	try("6 reflect kind and elem", func() string {
		t := reflect.TypeOf(P2(pp))
		return fmt.Sprint(t.Kind(), " ", t.Elem().Name(), " ", reflect.ValueOf(P2(pp)).Elem().Field(0).Int())
	})
}
