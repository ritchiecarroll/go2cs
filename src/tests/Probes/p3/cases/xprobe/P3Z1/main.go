// Review probe: a witnessed type parameter handed to another package's generics, with pointers, nil pointers and interfaces.
package main

import (
	"fmt"

	"go2cs/P3Z1/lib"
	"go2cs/P3Z1/mid"
)

type own int16

func (o own) String() string { return fmt.Sprint("own", int(o)) }
func (o own) Extra() int     { return int(o) * 2 }

type ptr struct{ n int64 }

func (p *ptr) String() string {
	if p == nil {
		return "nilptr"
	}

	return fmt.Sprint("ptr", p.n)
}

type rec struct {
	a, b int32
}

func (r rec) String() string { return fmt.Sprint("rec", r.a, r.b) }

func main() {
	p, q := &ptr{2}, &ptr{2}
	var none *ptr
	var face fmt.Stringer = own(9)

	fmt.Println("01", mid.Report(own(1)), mid.Report(p), mid.Report(none), mid.Report(face), mid.Report(rec{1, 2}))
	fmt.Println("02", mid.Kind(own(1)), mid.Kind(p), mid.Kind(rec{3, 4}), mid.Kind(lib.Tag(5)))
	fmt.Println("03", mid.Kind(face), mid.Kind(none))
	fmt.Println("04", mid.Extra(own(4)), mid.Extra(p), mid.Extra(face), mid.Extra(rec{}))
	fmt.Println("05", mid.Echo(own(5))+1, mid.Echo(p) == p, mid.Echo(p).n, mid.Echo(none) == nil, mid.Echo(rec{5, 6}).b)
	fmt.Println("06", mid.Echo(face), mid.Echo(fmt.Stringer(nil)) == nil, mid.Echo(fmt.Stringer(none)) == nil)
	fmt.Println("07", mid.Twice(own(7)), mid.Twice(q), mid.Twice(none))
	fmt.Println("08", mid.Later(own(8))(), mid.Later(p)(), mid.Deferred(own(8)), mid.Deferred(none))
	fmt.Println("09", mid.Mix(own(9)), mid.Mix(p), mid.Mix(lib.Tag(1)))
	fmt.Println("10", lib.Each([]own{1, 2}, func(o own) string { return "f" }))
	fmt.Println("11", mid.Same(own(1), own(1)), mid.Same(own(1), own(2)), mid.Same(p, p), mid.Same(p, q), mid.Same(none, none))
	fmt.Println("12", mid.Same(rec{1, 2}, rec{1, 2}), mid.Same(rec{1, 2}, rec{1, 3}), mid.Same(lib.Tag(1), lib.Tag(1)))
	fmt.Println("13", mid.Hold(own(13)), mid.Hold(p), mid.Holder[own]{V: 3}.Show(), mid.Holder[*ptr]{V: p}.Show())
	fmt.Println("14", lib.Same(own(1), own(1)), lib.Kind(own(2)), lib.Kind(p), lib.Extra(own(3)))
}
