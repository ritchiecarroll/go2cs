// The places where a pointer to a nil slice of arrays can enter an empty interface, other than a call argument.
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

var data = []byte("[[1,2],[3,4]]")

type rec struct {
	name string
	dst  any
}

type target interface{ fill() error }

type ptrT struct{ p any }

func (t ptrT) fill() error { return json.Unmarshal(data, t.p) }

func asAny(p *[][2]int) any { return p }

func ret(x *[][2]int) any { return x }

func pass[T any](v T) T { return v }

func boxed[T any](v T) any { return v }

func fillAll(dsts ...any) (errs []error) {
	for _, d := range dsts {
		errs = append(errs, json.Unmarshal(data, d))
	}
	return
}

var n int

func try(name string, f func() string) {
	n++
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%02d %s | PANIC %v\n", n, name, r)
		}
	}()
	fmt.Printf("%02d %s | %s\n", n, name, f())
}

func main() {
	try("slice literal of any", func() string {
		x, y := [][2]int(nil), [][2]int(nil)
		ds := []any{&x, &y}
		return fmt.Sprint(json.Unmarshal(data, ds[0]), json.Unmarshal(data, ds[1]), x, y)
	})
	try("map literal of any", func() string {
		x := [][2]int(nil)
		m := map[string]any{"x": &x}
		return fmt.Sprint(json.Unmarshal(data, m["x"]), x)
	})
	try("struct field of type any", func() string {
		x, y := [][2]int(nil), [][2]int(nil)
		r := rec{"x", &x}
		r2 := rec{}
		r2.dst = &y
		return fmt.Sprint(json.Unmarshal(data, r.dst), json.Unmarshal(data, r2.dst), x, y)
	})
	try("returned as any", func() string {
		x, y := [][2]int(nil), [][2]int(nil)
		f := func() any { return &y }
		return fmt.Sprint(json.Unmarshal(data, ret(&x)), json.Unmarshal(data, f()), x, y)
	})
	try("pointer parameter returned as any", func() string {
		x := [][2]int(nil)
		return fmt.Sprint(json.Unmarshal(data, asAny(&x)), x)
	})
	try("conversion to any", func() string {
		x := [][2]int(nil)
		a := any(&x)
		return fmt.Sprint(json.Unmarshal(data, a), x)
	})
	try("channel of any", func() string {
		x := [][2]int(nil)
		c := make(chan any, 1)
		c <- &x
		return fmt.Sprint(json.Unmarshal(data, <-c), x)
	})
	try("append to a slice of any", func() string {
		x := [][2]int(nil)
		var ds []any
		ds = append(ds, &x)
		return fmt.Sprint(json.Unmarshal(data, ds[0]), x)
	})
	try("variadic any", func() string {
		x, y := [][2]int(nil), [][2]int(nil)
		errs := fillAll(&x, &y)
		return fmt.Sprint(errs, x, y)
	})
	try("generic pass and box", func() string {
		x, y := [][2]int(nil), [][2]int(nil)
		return fmt.Sprint(json.Unmarshal(data, pass(&x)), json.Unmarshal(data, boxed(&y)), x, y)
	})
	try("through a func value", func() string {
		x, y := [][2]int(nil), [][2]int(nil)
		um := json.Unmarshal
		var um2 func([]byte, any) error = json.Unmarshal
		return fmt.Sprint(um(data, &x), um2(data, &y), x, y)
	})
	try("through a method value", func() string {
		x := [][2]int(nil)
		dec := json.NewDecoder(strings.NewReader("[[1,2]]")).Decode
		return fmt.Sprint(dec(&x), x)
	})
	try("an interface whose method fills", func() string {
		x := [][2]int(nil)
		var t target = ptrT{&x}
		return fmt.Sprint(t.fill(), x)
	})
	try("deferred and in a goroutine", func() string {
		x, y := [][2]int(nil), [][2]int(nil)
		func() {
			defer json.Unmarshal(data, &x)
		}()
		done := make(chan error)
		go func(d any) { done <- json.Unmarshal(data, d) }(&y)
		return fmt.Sprint(<-done, x, y)
	})
	try("assigned to an any variable, then reassigned", func() string {
		x, y := [][2]int(nil), [][2]int(nil)
		var a any
		a = &x
		e1 := json.Unmarshal(data, a)
		a, b := any(&y), 1
		return fmt.Sprint(e1, json.Unmarshal(data, a), b, x, y)
	})
	try("a pointer variable, and a pointer to a pointer", func() string {
		x, y := [][2]int(nil), [][2]int(nil)
		p := &x
		q := &y
		pq := &q
		return fmt.Sprint(json.Unmarshal(data, p), json.Unmarshal(data, pq), x, y)
	})
	try("empty but not nil", func() string {
		x := [][2]int{}
		y := make([][2]int, 0, 4)
		z := [][2]int{{9, 9}}[:0]
		return fmt.Sprint(json.Unmarshal(data, &x), json.Unmarshal(data, &y), json.Unmarshal(data, &z), x, y, z, cap(y))
	})
	try("Sscan and Sprint of the pointer's target", func() string {
		x := [][2]int(nil)
		var a any = &x
		p := a.(*[][2]int)
		*p = append(*p, [2]int{1, 2})
		return fmt.Sprint(x, len(*p), fmt.Sprintf("%v %T", *p, a))
	})
}
