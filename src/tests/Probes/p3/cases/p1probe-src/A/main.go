// P3 probe A: shapes next to the fold's two arms that are expected to convert.
package main

import "fmt"

type IntPtr *int
type StrPtr *string

type PC interface {
	~*int
	comparable
}

type Both interface {
	~*int | ~*string
	comparable
}

type Nest interface{ PC }

func named[T PC](p T) bool { return p == nil }

func cmpFirst[T interface {
	comparable
	~*int
}](p T) bool {
	return nil == p
}

func both[T Both](p T) bool { return p != nil }

func nest[T Nest](p T) bool { return p == nil }

func exact[T interface {
	*int | *string
	comparable
}](p T) bool {
	return p == nil
}

func paren2[T ~*int](p T) bool  { return p == (nil) }
func parenOp[T ~*int](p T) bool { return (p) == (nil) }
func parenNe[T ~*int](p T) bool { return (nil) != p }

func sw[T ~*int](p T) string {
	switch p {
	case (nil):
		return "nil"
	}

	return "set"
}

func two[T PC, U ~*string](p T, q U) bool { return p == nil && q != (nil) }

func inFunc[T PC](p T) bool {
	f := func() bool { return (nil) == p }
	defer func() { _ = p == (nil) }()

	return f()
}

type box[P PC] struct{ p P }

func (b box[P]) empty() bool { return b.p == (nil) }

func chanNil[C ~chan int](c C) bool      { return c == (nil) }
func sliceNil[S ~[]int](s S) bool        { return (nil) == s }
func mapNil[M ~map[string]int](m M) bool { return m != (nil) }
func plain(p *int) bool                  { return p == (nil) }
func iface(e error) bool                 { return (nil) != e }
func fn(f func()) bool                   { return f == (nil) }

func main() {
	x := 1
	s := "s"
	var ip IntPtr
	var sp StrPtr = &s

	fmt.Println(named(&x), named(ip), named[*int](nil), cmpFirst(&x), cmpFirst(ip))
	fmt.Println(both(&x), both(sp), both[*string](nil), both(ip), nest(&x), nest(ip))
	fmt.Println(exact(&x), exact(&s), exact[*int](nil), exact[*string](nil))
	fmt.Println(paren2(&x), paren2(ip), parenOp(&x), parenOp(ip), parenNe(&x), parenNe(ip))
	fmt.Println(sw(&x), sw(ip), sw[*int](nil), two(&x, sp), two(ip, sp), two(ip, StrPtr(nil)))
	fmt.Println(inFunc(&x), inFunc(ip), box[*int]{}.empty(), box[IntPtr]{p: &x}.empty())
	fmt.Println(chanNil(make(chan int)), chanNil[chan int](nil), sliceNil([]int{1}), sliceNil[[]int](nil))
	fmt.Println(mapNil(map[string]int{}), mapNil[map[string]int](nil), plain(&x), plain(nil), iface(nil), fn(nil))
}
